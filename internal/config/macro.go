package config

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	MacroSlotCount   = 15
	MacroMaxActions  = 67
	MacroDelayUnitMs = 10
)

type MacroRepeatMode int

const (
	MacroRepeatOnce MacroRepeatMode = iota
	MacroRepeatWhile
	MacroRepeatUntil
	MacroRepeatCount
)

type MacroRef struct {
	Slot  int
	Mode  MacroRepeatMode
	Count int // valid when Mode == MacroRepeatCount (1-255)
}

func ParseMacroRef(s string) (MacroRef, bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(strings.ToLower(s), "macro") {
		return MacroRef{}, false
	}
	rest := strings.TrimPrefix(strings.ToLower(s), "macro")
	slot := 0
	if i := strings.IndexByte(rest, ':'); i >= 0 {
		if _, err := fmt.Sscanf(rest[:i], "%d", &slot); err != nil || slot < 1 || slot > MacroSlotCount {
			return MacroRef{}, false
		}
		mod := rest[i+1:]
		switch mod {
		case "while":
			return MacroRef{Slot: slot, Mode: MacroRepeatWhile}, true
		case "until":
			return MacroRef{Slot: slot, Mode: MacroRepeatUntil}, true
		default:
			n, err := strconv.Atoi(mod)
			if err != nil || n < 1 || n > 255 {
				return MacroRef{}, false
			}
			return MacroRef{Slot: slot, Mode: MacroRepeatCount, Count: n}, true
		}
	}
	if _, err := fmt.Sscanf(rest, "%d", &slot); err != nil || slot < 1 || slot > MacroSlotCount {
		return MacroRef{}, false
	}
	return MacroRef{Slot: slot, Mode: MacroRepeatOnce}, true
}

func (r MacroRef) String() string {
	switch r.Mode {
	case MacroRepeatWhile:
		return fmt.Sprintf("macro%d:while", r.Slot)
	case MacroRepeatUntil:
		return fmt.Sprintf("macro%d:until", r.Slot)
	case MacroRepeatCount:
		return fmt.Sprintf("macro%d:%d", r.Slot, r.Count)
	default:
		return fmt.Sprintf("macro%d", r.Slot)
	}
}

func RepeatModeLabel(mode MacroRepeatMode, count int) string {
	switch mode {
	case MacroRepeatWhile:
		return "basılı tut"
	case MacroRepeatUntil:
		return "aç/kapa"
	case MacroRepeatCount:
		return fmt.Sprintf("%d kez", count)
	default:
		return "bir kez"
	}
}

func (c *Config) MacroBySlot(slot int) *Macro {
	for i := range c.Macros {
		if c.Macros[i].Slot == slot {
			return &c.Macros[i]
		}
	}
	return nil
}

func (c *Config) EnsureMacro(slot int) *Macro {
	if m := c.MacroBySlot(slot); m != nil {
		return m
	}
	c.Macros = append(c.Macros, Macro{Slot: slot})
	return c.MacroBySlot(slot)
}

func (c *Config) NextFreeMacroSlot() int {
	used := map[int]bool{}
	for _, m := range c.Macros {
		used[m.Slot] = true
	}
	for slot := 1; slot <= MacroSlotCount; slot++ {
		if !used[slot] {
			return slot
		}
	}
	return 0
}

func (c *Config) ButtonsUsingSlot(profile int, slot int) []Button {
	if profile < 0 || profile >= ProfileCount {
		return nil
	}
	var out []Button
	for _, b := range ButtonOrder {
		val := c.Profiles[profile].Buttons[b.ID]
		ref, ok := ParseMacroRef(val)
		if ok && ref.Slot == slot {
			out = append(out, b)
		}
	}
	return out
}

func (c *Config) ButtonsUsingSlotAllProfiles(slot int) []Button {
	seen := map[string]bool{}
	var out []Button
	for p := 0; p < ProfileCount; p++ {
		for _, b := range c.ButtonsUsingSlot(p, slot) {
			if !seen[b.ID] {
				seen[b.ID] = true
				out = append(out, b)
			}
		}
	}
	return out
}

func MacroSummary(m *Macro, maxParts int) string {
	if m == nil || len(m.Actions) == 0 {
		return ""
	}
	if maxParts <= 0 {
		maxParts = 4
	}
	var parts []string
	for _, a := range m.Actions {
		switch a.Op {
		case "down":
			parts = append(parts, a.Value)
		case "delay":
			ms := atoiMacro(a.Value, 5) * MacroDelayUnitMs
			parts = append(parts, fmt.Sprintf("⏱%dms", ms))
		case "move_left", "move_right", "move_up", "move_down":
			dir := strings.TrimPrefix(a.Op, "move_")
			parts = append(parts, "↕"+dir[:1]+a.Value)
		}
		if len(parts) >= maxParts {
			break
		}
	}
	if len(parts) == 0 {
		return ""
	}
	s := strings.Join(parts, " → ")
	if len(m.Actions) > maxParts {
		s += " …"
	}
	return s
}

func FormatButtonValue(c *Config, profile int, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "—"
	}
	ref, ok := ParseMacroRef(raw)
	if !ok {
		return raw
	}
	label := fmt.Sprintf("M%d", ref.Slot)
	sum := MacroSummary(c.MacroBySlot(ref.Slot), 3)
	if sum != "" {
		label += "  " + sum
	} else {
		label += "  (adım yok)"
	}
	mode := ref.Mode
	if mode != MacroRepeatOnce {
		label += " [" + RepeatModeLabel(mode, ref.Count) + "]"
	}
	users := c.ButtonsUsingSlot(profile, ref.Slot)
	if len(users) > 1 {
		names := make([]string, 0, len(users))
		for _, u := range users {
			names = append(names, u.Label)
		}
		label += " (" + strings.Join(names, ", ") + ")"
	}
	return label
}

func FormatButtonValueShort(c *Config, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "·"
	}
	ref, ok := ParseMacroRef(raw)
	if !ok {
		if len(raw) > 6 {
			return raw[:6]
		}
		return raw
	}
	sum := MacroSummary(c.MacroBySlot(ref.Slot), 2)
	if sum == "" {
		return fmt.Sprintf("M%d", ref.Slot)
	}
	short := fmt.Sprintf("M%d", ref.Slot)
	if len(sum) > 8 {
		sum = sum[:8]
	}
	return short + ":" + sum
}

func ActionLabel(a MacroAction) string {
	switch a.Op {
	case "down":
		return "bas " + a.Value
	case "up":
		return "çek " + a.Value
	case "delay":
		ms := atoiMacro(a.Value, 5) * MacroDelayUnitMs
		return fmt.Sprintf("bekle %d ms", ms)
	case "move_left":
		return "fare sol " + a.Value
	case "move_right":
		return "fare sağ " + a.Value
	case "move_up":
		return "fare yukarı " + a.Value
	case "move_down":
		return "fare aşağı " + a.Value
	case "repeat":
		return "tekrar " + a.Value
	default:
		if a.Value == "" {
			return a.Op
		}
		return a.Op + " " + a.Value
	}
}

func (c *Config) SetMacroActions(slot int, actions []MacroAction) error {
	if slot < 1 || slot > MacroSlotCount {
		return fmt.Errorf("makro slotu 1-%d olmalı", MacroSlotCount)
	}
	if len(actions) > MacroMaxActions {
		return fmt.Errorf("en fazla %d adım", MacroMaxActions)
	}
	m := c.EnsureMacro(slot)
	m.Actions = append([]MacroAction(nil), actions...)
	return nil
}

func (c *Config) AssignMacroButton(profile int, buttonID string, slot int, mode MacroRepeatMode, count int) {
	ref := MacroRef{Slot: slot, Mode: mode, Count: count}
	c.Profiles[profile].Buttons[buttonID] = ref.String()
}

func atoiMacro(s string, d int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return d
	}
	return n
}

var SpecialButtonValues = []struct {
	Label string
	Value string
}{
	{"Sol tık", "left"},
	{"Sağ tık", "right"},
	{"Orta tık", "middle"},
	{"Geri", "backward"},
	{"İleri", "forward"},
	{"DPI +", "dpi+"},
	{"DPI -", "dpi-"},
	{"DPI döngü", "dpi-cycle"},
	{"Profil değiştir", "profile_switch"},
	{"Profil +", "profile+"},
	{"Profil -", "profile-"},
	{"Poll +", "report_rate+"},
	{"Poll -", "report_rate-"},
	{"Tekerlek yukarı", "scroll_up"},
	{"Tekerlek aşağı", "scroll_down"},
	{"LED mod", "led_mode_switch"},
	{"Yok", "none"},
}
