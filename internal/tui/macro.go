package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BetaISyn5243/m908ctl/internal/config"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	assignSingle = iota
	assignMacro
	assignSpecial
)

type macroSubmode int

const (
	macroView macroSubmode = iota
	macroAddType
	macroAddValue
	macroEditValue
	macroRepeatPick
	macroRepeatCount
	macroTemplatePick
)

func (m Model) openAssignPicker() Model {
	cur := config.ButtonOrder[m.cursor]
	val := m.cfg.Button(m.profile, cur.ID)
	if ref, ok := config.ParseMacroRef(val); ok {
		m.mode = modeMacro
		m.macroSlot = ref.Slot
		m.macroRepeat = ref.Mode
		m.macroCount = ref.Count
		m.macroStep = 0
		m.macroSub = macroView
		return m
	}
	m.mode = modeAssign
	m.assignIx = assignSingle
	m.input.SetValue(val)
	return m
}

func (m Model) openMacroEditor(slot int) Model {
	return m.openMacroEditorLib(slot, false)
}

func (m Model) openMacroEditorLib(slot int, libMode bool) Model {
	m.mode = modeMacro
	m.macroLibMode = libMode
	m.macroSlot = slot
	if slot <= 0 {
		m.macroSlot = m.cfg.NextFreeMacroSlot()
		if m.macroSlot == 0 {
			m.macroSlot = 1
		}
	}
	if !libMode {
		val := m.cfg.Button(m.profile, config.ButtonOrder[m.cursor].ID)
		if ref, ok := config.ParseMacroRef(val); ok && ref.Slot == m.macroSlot {
			m.macroRepeat = ref.Mode
			m.macroCount = ref.Count
		} else {
			m.macroRepeat = config.MacroRepeatOnce
			m.macroCount = 1
		}
	} else {
		m.macroRepeat = config.MacroRepeatOnce
		m.macroCount = 1
	}
	m.macroStep = 0
	m.macroSub = macroView
	return m
}

func (m Model) updateAssign(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeList
		m.input.Blur()
		return m, nil
	case "up", "k":
		if m.assignIx > 0 {
			m.assignIx--
		}
	case "down", "j":
		if m.assignIx < assignSpecial {
			m.assignIx++
		}
	case "enter":
		switch m.assignIx {
		case assignSingle:
			m.mode = modeEdit
			cur := config.ButtonOrder[m.cursor]
			if m.input.Value() == "" {
				m.input.SetValue(m.cfg.Button(m.profile, cur.ID))
			}
			m.input.CursorEnd()
			m.input.Focus()
			return m, textinput.Blink
		case assignMacro:
			m = m.openMacroEditor(0)
			return m, nil
		case assignSpecial:
			m.mode = modeSpecial
			m.specialIx = 0
			return m, nil
		}
	}
	return m, nil
}

func (m Model) updateSpecial(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeAssign
	case "up", "k":
		if m.specialIx > 0 {
			m.specialIx--
		}
	case "down", "j":
		if m.specialIx < len(config.SpecialButtonValues)-1 {
			m.specialIx++
		}
	case "enter":
		cur := config.ButtonOrder[m.cursor]
		val := config.SpecialButtonValues[m.specialIx].Value
		m.cfg.SetButton(m.profile, cur.ID, val)
		m.dirty = true
		m.status = fmt.Sprintf("%s → %s", cur.Label, val)
		m.err = false
		m.mode = modeList
	}
	return m, nil
}

func (m Model) updateMacro(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.macroSub {
	case macroAddType, macroAddValue, macroEditValue, macroRepeatPick, macroRepeatCount, macroTemplatePick:
		return m.updateMacroInput(msg)
	default:
		return m.updateMacroView(msg)
	}
}

func (m Model) updateMacroView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	macro := m.cfg.EnsureMacro(m.macroSlot)
	switch msg.String() {
	case "esc":
		if m.macroLibMode {
			m.mode = modeMacroLib
			m.macroSub = macroView
			m.status = "Makro kütüphanesi — tuşa bağlanmadı"
			m.err = false
			return m, nil
		}
		m.mode = modeList
		return m, nil
	case "up", "k":
		if m.macroStep > 0 {
			m.macroStep--
		}
	case "down", "j":
		if m.macroStep < len(macro.Actions) {
			m.macroStep++
		}
	case "[", "left", "h":
		if m.macroSlot > 1 {
			if !m.macroLibMode {
				m.syncMacroRepeatFromButton()
			}
			m.macroSlot--
			m.macroStep = 0
		}
	case "]", "right", "l":
		if m.macroSlot < config.MacroSlotCount {
			if !m.macroLibMode {
				m.syncMacroRepeatFromButton()
			}
			m.macroSlot++
			m.macroStep = 0
		}
	case "n":
		if len(macro.Actions) >= config.MacroMaxActions {
			m.status = fmt.Sprintf("En fazla %d adım", config.MacroMaxActions)
			m.err = true
			return m, nil
		}
		m.macroSub = macroAddType
		m.macroAddTypeIx = 0
		return m, nil
	case "d":
		if m.macroStep >= 0 && m.macroStep < len(macro.Actions) {
			macro.Actions = append(macro.Actions[:m.macroStep], macro.Actions[m.macroStep+1:]...)
			if m.macroStep >= len(macro.Actions) && m.macroStep > 0 {
				m.macroStep--
			}
			m.dirty = true
		}
	case "r":
		m.macroSub = macroRepeatPick
		m.macroRepeatIx = int(m.macroRepeat)
		return m, nil
	case "enter":
		if m.macroStep >= len(macro.Actions) {
			if len(macro.Actions) >= config.MacroMaxActions {
				return m, nil
			}
			m.macroSub = macroAddType
			m.macroAddTypeIx = 0
			return m, nil
		}
		m.macroSub = macroEditValue
		a := macro.Actions[m.macroStep]
		m.macroInput.SetValue(a.Value)
		m.macroInput.CursorEnd()
		m.macroInput.Focus()
		return m, textinput.Blink
	case "t":
		m.macroSub = macroTemplatePick
		m.macroTplIx = 0
		return m, nil
	case "b":
		m.saveMacroBinding()
		cur := config.ButtonOrder[m.cursor]
		m.dirty = true
		m.status = fmt.Sprintf("M%d → %s bağlandı (a ile fareye yaz)", m.macroSlot, cur.Label)
		m.err = false
		if m.macroLibMode {
			m.mode = modeMacroLib
		} else {
			m.mode = modeList
		}
		return m, nil
	case "s":
		m.dirty = true
		m.status = fmt.Sprintf("M%d kaydedildi — b ile tuşa bağla, a ile fareye yaz", m.macroSlot)
		m.err = false
		return m, nil
	}
	return m, nil
}

func (m *Model) syncMacroRepeatFromButton() {
	val := m.cfg.Button(m.profile, config.ButtonOrder[m.cursor].ID)
	if ref, ok := config.ParseMacroRef(val); ok && ref.Slot == m.macroSlot {
		m.macroRepeat = ref.Mode
		m.macroCount = ref.Count
	}
}

func (m *Model) saveMacroBinding() {
	cur := config.ButtonOrder[m.cursor]
	m.cfg.AssignMacroButton(m.profile, cur.ID, m.macroSlot, m.macroRepeat, m.macroCount)
	m.dirty = true
}

func (m Model) updateMacroInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.macroSub {
	case macroAddType:
		switch msg.String() {
		case "esc":
			m.macroSub = macroView
		case "up", "k":
			if m.macroAddTypeIx > 0 {
				m.macroAddTypeIx--
			}
		case "down", "j":
			if m.macroAddTypeIx < 2 {
				m.macroAddTypeIx++
			}
		case "enter":
			m.macroSub = macroAddValue
			m.macroInput.SetValue("")
			switch m.macroAddTypeIx {
			case 0:
				m.macroInput.Placeholder = "tuş: 1  e  ctrl_l+c"
			case 1:
				m.macroInput.Placeholder = "ms (50 = 5 birim)"
			case 2:
				m.macroInput.Placeholder = "sol/sağ/yukarı/aşağı + piksel"
			}
			m.macroInput.CursorEnd()
			m.macroInput.Focus()
			return m, textinput.Blink
		}
	case macroAddValue, macroEditValue:
		switch msg.String() {
		case "esc":
			m.macroSub = macroView
			m.macroInput.Blur()
			return m, nil
		case "enter":
			macro := m.cfg.EnsureMacro(m.macroSlot)
			val := strings.TrimSpace(m.macroInput.Value())
			if val == "" {
				return m, nil
			}
			if m.macroSub == macroEditValue {
				if m.macroStep < len(macro.Actions) {
					macro.Actions[m.macroStep].Value = val
					m.dirty = true
				}
				m.macroSub = macroView
				m.macroInput.Blur()
				return m, nil
			}
			actions := m.parseMacroInput(val)
			if len(actions) == 0 {
				return m, nil
			}
			if len(macro.Actions)+len(actions) > config.MacroMaxActions {
				m.status = fmt.Sprintf("En fazla %d adım", config.MacroMaxActions)
				m.err = true
				return m, nil
			}
			macro.Actions = append(macro.Actions, actions...)
			m.macroStep = len(macro.Actions) - 1
			m.dirty = true
			m.macroSub = macroView
			m.macroInput.Blur()
			return m, nil
		}
		var cmd tea.Cmd
		m.macroInput, cmd = m.macroInput.Update(msg)
		return m, cmd
	case macroRepeatPick:
		switch msg.String() {
		case "esc":
			m.macroSub = macroView
		case "up", "k":
			if m.macroRepeatIx > 0 {
				m.macroRepeatIx--
			}
		case "down", "j":
			if m.macroRepeatIx < 3 {
				m.macroRepeatIx++
			}
		case "enter":
			switch m.macroRepeatIx {
			case 0:
				m.macroRepeat = config.MacroRepeatOnce
				m.macroSub = macroView
				m.dirty = true
			case 1:
				m.macroRepeat = config.MacroRepeatWhile
				m.macroSub = macroView
				m.dirty = true
			case 2:
				m.macroRepeat = config.MacroRepeatUntil
				m.macroSub = macroView
				m.dirty = true
			case 3:
				m.macroSub = macroRepeatCount
				m.macroInput.SetValue(strconv.Itoa(m.macroCount))
				m.macroInput.Placeholder = "1-255 tekrar"
				m.macroInput.Focus()
				return m, textinput.Blink
			}
		}
	case macroRepeatCount:
		switch msg.String() {
		case "esc":
			m.macroSub = macroRepeatPick
			m.macroInput.Blur()
		case "enter":
			n, err := strconv.Atoi(strings.TrimSpace(m.macroInput.Value()))
			if err != nil || n < 1 || n > 255 {
				m.status = "Tekrar 1-255 arası olmalı"
				m.err = true
				return m, nil
			}
			m.macroRepeat = config.MacroRepeatCount
			m.macroCount = n
			m.macroSub = macroView
			m.macroInput.Blur()
			m.dirty = true
			return m, nil
		}
		var cmd tea.Cmd
		m.macroInput, cmd = m.macroInput.Update(msg)
		return m, cmd
	case macroTemplatePick:
		switch msg.String() {
		case "esc":
			m.macroSub = macroView
		case "up", "k":
			if m.macroTplIx > 0 {
				m.macroTplIx--
			}
		case "down", "j":
			if m.macroTplIx < len(config.WarframeMacroTemplates)-1 {
				m.macroTplIx++
			}
		case "enter":
			tpl := config.WarframeMacroTemplates[m.macroTplIx]
			slot := m.macroSlot
			if tpl.SuggestSlot > 0 && m.macroLibMode {
				slot = tpl.SuggestSlot
				m.macroSlot = slot
			}
			if err := m.cfg.ApplyMacroTemplate(slot, tpl); err != nil {
				m.status = err.Error()
				m.err = true
				return m, nil
			}
			m.macroRepeat = tpl.Repeat
			m.macroCount = tpl.Count
			if tpl.Count == 0 {
				m.macroCount = 1
			}
			m.dirty = true
			m.macroSub = macroView
			m.status = fmt.Sprintf("M%d ← %s", slot, tpl.Name)
			m.err = false
			return m, nil
		}
	}
	return m, nil
}

func (m Model) parseMacroInput(val string) []config.MacroAction {
	switch m.macroAddTypeIx {
	case 0:
		if strings.Contains(val, ",") {
			return sequenceToActionsExport(val)
		}
		key := val
		return []config.MacroAction{
			{Op: "down", Value: key},
			{Op: "up", Value: key},
		}
	case 1:
		ms, err := strconv.Atoi(val)
		if err != nil {
			return nil
		}
		units := ms / config.MacroDelayUnitMs
		if units < 1 {
			units = 1
		}
		if units > 255 {
			units = 255
		}
		return []config.MacroAction{{Op: "delay", Value: strconv.Itoa(units)}}
	case 2:
		parts := strings.Fields(val)
		if len(parts) < 2 {
			dir := strings.ToLower(val)
			switch dir {
			case "sol", "left":
				return []config.MacroAction{{Op: "move_left", Value: "10"}}
			case "sağ", "sag", "right":
				return []config.MacroAction{{Op: "move_right", Value: "10"}}
			case "yukarı", "yukari", "up":
				return []config.MacroAction{{Op: "move_up", Value: "10"}}
			case "aşağı", "asagi", "down":
				return []config.MacroAction{{Op: "move_down", Value: "10"}}
			}
			return nil
		}
		dir := strings.ToLower(parts[0])
		px := parts[1]
		op := "move_left"
		switch dir {
		case "sol", "left":
			op = "move_left"
		case "sağ", "sag", "right":
			op = "move_right"
		case "yukarı", "yukari", "up":
			op = "move_up"
		case "aşağı", "asagi", "down":
			op = "move_down"
		default:
			return nil
		}
		return []config.MacroAction{{Op: op, Value: px}}
	}
	return nil
}

func sequenceToActionsExport(seq string) []config.MacroAction {
	var out []config.MacroAction
	parts := strings.Split(seq, ",")
	for i, p := range parts {
		key := strings.TrimSpace(p)
		if key == "" {
			continue
		}
		if i > 0 {
			out = append(out, config.MacroAction{Op: "delay", Value: "5"})
		}
		out = append(out,
			config.MacroAction{Op: "down", Value: key},
			config.MacroAction{Op: "up", Value: key},
		)
	}
	return out
}

func (m Model) assignView() string {
	cur := config.ButtonOrder[m.cursor]
	opts := []string{
		"Tek tuş veya sıra (1  e  1,e,r)",
		"Makro düzenleyici (adım adım)",
		"Özel fonksiyon (DPI, geri/ileri, none…)",
	}
	var b strings.Builder
	b.WriteString(accent.Render(cur.Label+" — atama türü") + "\n\n")
	for i, o := range opts {
		prefix := "  "
		if i == m.assignIx {
			prefix = "▸ "
		}
		b.WriteString(prefix + o + "\n")
	}
	b.WriteString("\n" + muted.Render("Enter seç · Esc iptal"))
	return box.Render(b.String())
}

func (m Model) specialView() string {
	var b strings.Builder
	b.WriteString(accent.Render("Özel fonksiyon") + "\n\n")
	for i, s := range config.SpecialButtonValues {
		prefix := "  "
		if i == m.specialIx {
			prefix = "▸ "
		}
		b.WriteString(fmt.Sprintf("%s%-18s %s\n", prefix, s.Label, muted.Render(s.Value)))
	}
	b.WriteString("\n" + muted.Render("Enter ata · Esc geri"))
	return box.Render(b.String())
}

func (m Model) macroViewPanel() string {
	macro := m.cfg.MacroBySlot(m.macroSlot)
	cur := config.ButtonOrder[m.cursor]
	actions := []config.MacroAction{}
	if macro != nil {
		actions = macro.Actions
	}

	var left strings.Builder
	left.WriteString(accent.Render(fmt.Sprintf("Makro M%d", m.macroSlot)) + "\n")
	left.WriteString(muted.Render(config.RepeatModeLabel(m.macroRepeat, m.macroCount)) + "\n\n")
	if len(actions) == 0 {
		left.WriteString(muted.Render("  (adım yok — n ile ekle)\n"))
	} else {
		for i, a := range actions {
			line := fmt.Sprintf("%2d. %s", i+1, config.ActionLabel(a))
			if i == m.macroStep {
				left.WriteString(selected.Render("▸ "+line) + "\n")
			} else {
				left.WriteString("  " + line + "\n")
			}
		}
	}
	if m.macroStep == len(actions) && len(actions) < config.MacroMaxActions {
		left.WriteString(selected.Render("▸ + yeni adım") + "\n")
	}
	left.WriteString("\n" + muted.Render(fmt.Sprintf("%d/%d adım", len(actions), config.MacroMaxActions)))

	var right strings.Builder
	right.WriteString(accent.Render("Bağlı tuşlar") + "\n\n")
	users := m.cfg.ButtonsUsingSlotAllProfiles(m.macroSlot)
	if len(users) == 0 {
		right.WriteString(muted.Render("  (henüz yok)\n"))
	} else {
		for _, u := range users {
			mark := ""
			if u.ID == cur.ID {
				mark = " ← seçili"
			}
			right.WriteString("  " + u.Label + mark + "\n")
		}
	}
	sum := config.MacroSummary(macro, 6)
	if sum != "" {
		right.WriteString("\n" + muted.Render("Özet: "+sum))
	}
	right.WriteString("\n\n" + muted.Render("[ ] slot  n adım  t şablon  b tuşa bağla  Esc çık"))
	if m.macroLibMode {
		right.WriteString("\n" + muted.Render("Kütüphane modu — Esc bağlamaz"))
	}

	body := lipgloss.JoinHorizontal(lipgloss.Top, panel.Render(left.String()), "  ", panel.Render(right.String()))
	return box.Render(body)
}

func (m Model) macroSubOverlay() string {
	switch m.macroSub {
	case macroAddType:
		types := []string{"Tuş bas+çek", "Bekle (ms)", "Fare hareketi"}
		var b strings.Builder
		b.WriteString(accent.Render("Adım türü") + "\n\n")
		for i, t := range types {
			prefix := "  "
			if i == m.macroAddTypeIx {
				prefix = "▸ "
			}
			b.WriteString(prefix + t + "\n")
		}
		return box.Render(b.String())
	case macroAddValue, macroEditValue:
		title := "Adım değeri"
		if m.macroSub == macroEditValue {
			title = "Adımı düzenle"
		}
		return box.Render(accent.Render(title) + "\n\n" + m.macroInput.View() + "\n\n" + muted.Render("Enter kaydet · Esc iptal"))
	case macroRepeatPick:
		opts := []string{"Bir kez", "Basılı tut (:while)", "Aç/kapa (:until)", "N kez tekrar"}
		var b strings.Builder
		b.WriteString(accent.Render("Tekrar modu") + "\n\n")
		for i, o := range opts {
			prefix := "  "
			if i == m.macroRepeatIx {
				prefix = "▸ "
			}
			b.WriteString(prefix + o + "\n")
		}
		return box.Render(b.String())
	case macroRepeatCount:
		return box.Render(accent.Render("Tekrar sayısı") + "\n\n" + m.macroInput.View() + "\n\n" + muted.Render("Enter kaydet · Esc iptal"))
	case macroTemplatePick:
		var b strings.Builder
		b.WriteString(accent.Render("Warframe şablonu") + "\n\n")
		for i, t := range config.WarframeMacroTemplates {
			prefix := "  "
			if i == m.macroTplIx {
				prefix = "▸ "
			}
			hint := ""
			if t.SuggestButton != "" {
				hint = " → " + config.ButtonLabel(t.SuggestButton)
			}
			b.WriteString(fmt.Sprintf("%s%s%s\n", prefix, t.Name, muted.Render(" — "+t.Desc+hint)))
		}
		b.WriteString("\n" + muted.Render("Enter uygula · Esc iptal · tuşa bağlamaz"))
		return box.Render(b.String())
	}
	return ""
}

func (m Model) updateMacroLib(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "m":
		m.mode = modeList
		return m, nil
	case "up", "k":
		if m.macroLibSlotIx > 0 {
			m.macroLibSlotIx--
		}
	case "down", "j":
		if m.macroLibSlotIx < config.MacroSlotCount-1 {
			m.macroLibSlotIx++
		}
	case "enter":
		m = m.openMacroEditorLib(m.macroLibSlotIx+1, true)
		return m, nil
	case "g":
		loaded, err := m.cfg.LoadWarframeGameplayPack()
		if err != nil {
			m.status = err.Error()
			m.err = true
			return m, nil
		}
		m.dirty = true
		m.status = "Oyun paketi: Yan1-3=1,2,3 · Yan10=BJ · Yan11=slide melee · Yan12=Octavia 3→1→4 · Yan7-8 korundu"
		m.err = false
		_ = loaded
		return m, nil
	}
	return m, nil
}

func (m Model) macroLibView() string {
	var b strings.Builder
	b.WriteString(accent.Render("Makro kütüphanesi") + "\n")
	b.WriteString(muted.Render("Tuşa bağlamadan slot düzenle · g = oyun paketi (BJ/melee/Octavia)\n\n"))
	for i := 0; i < config.MacroSlotCount; i++ {
		slot := i + 1
		sum := config.SlotSummary(m.cfg, slot)
		users := m.cfg.ButtonsUsingSlotAllProfiles(slot)
		userHint := ""
		if len(users) > 0 {
			names := make([]string, len(users))
			for j, u := range users {
				names[j] = u.Label
			}
			userHint = "  " + muted.Render("← "+strings.Join(names, ", "))
		}
		line := fmt.Sprintf("M%-2d  %-28s%s", slot, sum, userHint)
		if i == m.macroLibSlotIx {
			b.WriteString(selected.Render("▸ "+line) + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
	}
	b.WriteString("\n" + muted.Render("g: Yan1-3=1,2,3  Yan10=bullet jump  Yan11=slide melee  Yan12=Octavia  (7-8 korunur)"))
	b.WriteString("\n" + muted.Render("Enter düzenle · g paket yükle · Esc ana ekran"))
	return box.Render(b.String())
}
