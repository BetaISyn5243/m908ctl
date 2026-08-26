package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BetaISyn5243/m908ctl/internal/backend"
	"github.com/BetaISyn5243/m908ctl/internal/config"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type mode int

const (
	modeList mode = iota
	modeAssign
	modeEdit
	modeMacro
	modeSpecial
	modePreset
	modeSettings
	modeMacroLib
)

type doneMsg struct {
	text string
	err  error
}

type loadedMsg struct {
	cfg    *config.Config
	err    error
	source string
}

type Model struct {
	cfg            *config.Config
	path           string
	profile        int
	cursor         int
	mode           mode
	input          textinput.Model
	macroInput     textinput.Model
	presetIx       int
	setField       int
	assignIx       int
	specialIx      int
	macroSlot      int
	macroStep      int
	macroSub       macroSubmode
	macroAddTypeIx int
	macroRepeatIx  int
	macroRepeat    config.MacroRepeatMode
	macroCount     int
	macroLibMode   bool
	macroLibSlotIx int
	macroTplIx     int
	status         string
	err            bool
	dirty          bool
	width          int
	height         int
	busy           bool
	busyKind       string
}

var presets = []struct {
	Name string
	Make func() *config.Config
}{
	{"Warframe (1-4 yetenek, E kullan, G gear, F melee)", config.Warframe},
	{"Sayılar 1-0 - =", config.Numbers},
	{"Varsayılan (geri/ileri, DPI, profil)", config.DefaultMouse},
}

func New(cfg *config.Config, path string) Model {
	ti := textinput.New()
	ti.Placeholder = "1  e  f  ctrl_l+c  dpi+  1,2,3"
	ti.CharLimit = 64
	ti.Width = 40
	mti := textinput.New()
	mti.CharLimit = 64
	mti.Width = 36
	m := Model{
		cfg:        cfg,
		path:       path,
		profile:    cfg.ProfileIndex(),
		status:     "Fare belleği okunuyor… (~10 sn)",
		busy:       true,
		busyKind:   "read",
		input:      ti,
		macroInput: mti,
		macroSlot:  1,
		macroCount: 1,
	}
	return m
}

func Run(cfg *config.Config, path string) error {
	p := tea.NewProgram(New(cfg, path), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func (m Model) Init() tea.Cmd {
	return m.readMouse()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case doneMsg:
		m.busy = false
		if msg.err != nil {
			m.status = msg.err.Error()
			m.err = true
		} else {
			m.status = msg.text
			m.err = false
			m.dirty = false
		}
		return m, nil
	case loadedMsg:
		m.busy = false
		if msg.err != nil {
			m.status = "Fare okunamadı: " + msg.err.Error()
			m.err = true
			return m, nil
		}
		m.cfg = msg.cfg
		m.profile = msg.cfg.ProfileIndex()
		m.dirty = false
		m.status = fmt.Sprintf("Farenin güncel değerleri yüklendi (aktif profil %d).", msg.cfg.ActiveProfile)
		if msg.cfg.ActiveProfile == 0 {
			m.status = "Farenin güncel değerleri yüklendi."
		}
		m.err = false
		if m.path != "" {
			_ = os.MkdirAll(filepath.Dir(m.path), 0o755)
			_ = m.cfg.Save(m.path)
		}
		return m, nil
	case tea.KeyMsg:
		if m.busy {
			return m, nil
		}
		switch m.mode {
		case modeAssign:
			return m.updateAssign(msg)
		case modeEdit:
			return m.updateEdit(msg)
		case modeMacro:
			return m.updateMacro(msg)
		case modeMacroLib:
			return m.updateMacroLib(msg)
		case modeSpecial:
			return m.updateSpecial(msg)
		case modePreset:
			return m.updatePreset(msg)
		case modeSettings:
			return m.updateSettings(msg)
		default:
			return m.updateList(msg)
		}
	}
	return m, nil
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(config.ButtonOrder)-1 {
			m.cursor++
		}
	case "left", "h":
		if m.profile > 0 {
			m.profile--
		}
	case "right", "l":
		if m.profile < config.ProfileCount-1 {
			m.profile++
		}
	case "enter":
		m = m.openAssignPicker()
		if m.mode == modeEdit {
			m.input.CursorEnd()
			m.input.Focus()
			return m, textinput.Blink
		}
		return m, nil
	case "m":
		m.mode = modeMacroLib
		m.macroLibSlotIx = 0
		m.status = "Makro kütüphanesi — tuşa bağlamadan slot düzenle"
		m.err = false
	case "p":
		m.mode = modePreset
		m.presetIx = 0
	case "s":
		m.mode = modeSettings
		m.setField = 0
	case "a":
		m.busy = true
		m.busyKind = "write"
		m.status = "Fareye yazılıyor…"
		m.err = false
		return m, m.apply()
	case "o":
		m.busy = true
		m.busyKind = "read"
		m.status = "Fare okunuyor…"
		m.err = false
		return m, m.readMouse()
	case "w":
		if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err == nil {
			if err := m.cfg.Save(m.path); err != nil {
				m.status, m.err = err.Error(), true
			} else {
				m.status, m.err = "Dosyaya kaydedildi ("+m.path+") — fareye yazmak için a", false
				m.dirty = false
			}
		}
	}
	return m, nil
}

func (m Model) updateEdit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeAssign
		m.input.Blur()
		return m, nil
	case "enter":
		cur := config.ButtonOrder[m.cursor]
		val := strings.TrimSpace(m.input.Value())
		if strings.Contains(val, ",") && !strings.HasPrefix(val, "fire:") {
			slot := m.cfg.NextFreeMacroSlot()
			if slot == 0 {
				slot = 1
			}
			actions := sequenceToActionsExport(val)
			_ = m.cfg.SetMacroActions(slot, actions)
			m.cfg.AssignMacroButton(m.profile, cur.ID, slot, config.MacroRepeatOnce, 1)
			m = m.openMacroEditor(slot)
			m.dirty = true
			m.status = fmt.Sprintf("%s → M%d (sıra makro)", cur.Label, slot)
			m.err = false
			return m, nil
		}
		m.cfg.SetButton(m.profile, cur.ID, val)
		m.dirty = true
		m.status = fmt.Sprintf("%s → %s", cur.Label, config.FormatButtonValue(m.cfg, m.profile, m.cfg.Button(m.profile, cur.ID)))
		m.err = false
		m.mode = modeList
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) updatePreset(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "p":
		m.mode = modeList
	case "up", "k":
		if m.presetIx > 0 {
			m.presetIx--
		}
	case "down", "j":
		if m.presetIx < len(presets)-1 {
			m.presetIx++
		}
	case "enter":
		src := presets[m.presetIx].Make()
		config.CopyProfile(&m.cfg.Profiles[m.profile], &src.Profiles[0])
		if len(src.Macros) > 0 {
			m.cfg.Macros = src.Macros
		}
		m.dirty = true
		m.status = "Preset yüklendi: " + presets[m.presetIx].Name + " — a ile fareye yaz"
		m.err = false
		m.mode = modeList
	}
	return m, nil
}

func (m Model) updateSettings(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := &m.cfg.Profiles[m.profile]
	switch msg.String() {
	case "esc", "s":
		m.mode = modeList
	case "up", "k":
		if m.setField > 0 {
			m.setField--
		}
	case "down", "j":
		if m.setField < 6 {
			m.setField++
		}
	case "+", "=", "right", "l":
		m.nudgeSetting(1)
		m.dirty = true
	case "-", "left", "h":
		m.nudgeSetting(-1)
		m.dirty = true
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		if m.setField >= 1 && m.setField <= 5 {
			p.DPI[m.setField-1] = msg.String() + "000"
			if p.DPI[m.setField-1] == "9000" {
				p.DPI[m.setField-1] = "9000"
			}
			m.dirty = true
		}
	}
	_ = p
	return m, nil
}

func (m *Model) nudgeSetting(dir int) {
	p := &m.cfg.Profiles[m.profile]
	switch m.setField {
	case 0:
		rates := []string{"125", "250", "500", "1000"}
		p.ReportRate = stepChoice(p.ReportRate, rates, dir, "1000")
	case 1, 2, 3, 4, 5:
		idx := m.setField - 1
		v := atoi(p.DPI[idx], 1600)
		v += dir * 100
		if v < 200 {
			v = 200
		}
		if v > 12400 {
			v = 12400
		}
		p.DPI[idx] = fmt.Sprintf("%d", v)
		p.DPIEnable[idx] = "1"
	case 6:
		modes := []string{"off", "static", "breathing", "rainbow", "wave", "reactive", "flashing"}
		p.LightMode = stepChoice(p.LightMode, modes, dir, "static")
	}
}

func (m Model) apply() tea.Cmd {
	path := m.path
	cfg := m.cfg
	return func() tea.Msg {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return doneMsg{err: err}
		}
		if err := cfg.Save(path); err != nil {
			return doneMsg{err: err}
		}
		if err := backend.Apply(path); err != nil {
			return doneMsg{err: err}
		}
		return doneMsg{text: "Fare belleğine yazıldı. Warframe'i açıp yan tuşları deneyin."}
	}
}

func (m Model) readMouse() tea.Cmd {
	return func() tea.Msg {
		cfg, _, err := backend.ReadLive()
		if err != nil {
			return loadedMsg{err: err}
		}
		return loadedMsg{cfg: cfg, source: "mouse"}
	}
}

func (m Model) View() string {
	title := titleStyle.Render("m908ctl") + "  " + muted.Render("Pusat V8 / Redragon M908  ·  onboard")
	if m.dirty {
		title += "  " + warn.Render("kayıtsız")
	}
	if m.busy {
		if m.busyKind == "write" {
			title += "  " + warn.Render("yazılıyor…")
		} else {
			title += "  " + warn.Render("fare okunuyor…")
		}
	}

	prof := ""
	for i := 0; i < config.ProfileCount; i++ {
		label := fmt.Sprintf(" %d ", i+1)
		if m.cfg != nil && m.cfg.ActiveProfile == i+1 {
			label = fmt.Sprintf(" %d•", i+1)
		}
		if i == m.profile {
			prof += profileOn.Render(label)
		} else {
			prof += profileOff.Render(label)
		}
	}

	live := ""
	if m.cfg != nil {
		p := m.cfg.Profiles[m.profile]
		dpi := strings.TrimSpace(strings.Join(nonEmpty(p.DPI[:]), "/"))
		bits := []string{}
		if p.LightMode != "" {
			bits = append(bits, p.LightMode)
		}
		if p.Color != "" {
			bits = append(bits, "#"+p.Color)
		}
		if p.ReportRate != "" {
			bits = append(bits, p.ReportRate+" Hz")
		}
		if dpi != "" {
			bits = append(bits, "DPI "+dpi)
		}
		if len(bits) > 0 {
			live = muted.Render("  " + strings.Join(bits, "  ·  "))
		}
	}

	head := lipgloss.JoinVertical(lipgloss.Left,
		title,
		muted.Render("profil ")+prof+muted.Render("  • = fareda aktif  ← →")+live,
	)

	grid := m.sideGrid()
	list := m.buttonList()
	body := lipgloss.JoinHorizontal(lipgloss.Top, list, "  ", grid)

	var overlay string
	switch m.mode {
	case modeAssign:
		overlay = m.assignView()
	case modeEdit:
		cur := config.ButtonOrder[m.cursor]
		overlay = box.Render(fmt.Sprintf("%s — tek tuş\n\n%s\n\n%s",
			accent.Render(cur.Label),
			m.input.View(),
			muted.Render("Enter kaydet · Esc iptal · virgül ile sıra: 1,e,r")))
	case modeMacro:
		overlay = m.macroViewPanel()
		if sub := m.macroSubOverlay(); sub != "" {
			overlay = lipgloss.JoinVertical(lipgloss.Left, overlay, "", sub)
		}
	case modeMacroLib:
		overlay = m.macroLibView()
	case modeSpecial:
		overlay = m.specialView()
	case modePreset:
		var b strings.Builder
		b.WriteString(accent.Render("Preset") + "\n\n")
		for i, p := range presets {
			prefix := "  "
			if i == m.presetIx {
				prefix = "▸ "
			}
			b.WriteString(prefix + p.Name + "\n")
		}
		b.WriteString("\n" + muted.Render("Enter uygula · Esc kapat"))
		overlay = box.Render(b.String())
	case modeSettings:
		overlay = box.Render(m.settingsView())
	}

	help := muted.Render("j/k seç  enter düzenle  m makro kütüphanesi  p preset  s DPI  w dosya  a FAREYE YAZ  o oku  q çık")
	if m.mode == modeMacro {
		if m.macroLibMode {
			help = muted.Render("n adım  t şablon  d sil  r tekrar  [ ] slot  b tuşa bağla  Esc çık (bağlamaz)  ·  a fareye yaz")
		} else {
			help = muted.Render("n adım  t şablon  d sil  r tekrar  [ ] slot  b tuşa bağla  Esc çık  ·  a fareye yaz")
		}
	}
	if m.mode == modeMacroLib {
		help = muted.Render("j/k slot  enter düzenle  g Warframe paketi (M1-M3)  Esc ana ekran")
	}
	st := m.status
	if m.err {
		st = errStyle.Render(st)
	} else {
		st = okStyle.Render(st)
	}

	if overlay != "" {
		return lipgloss.JoinVertical(lipgloss.Left, head, "", overlay, "", body, "", help, st)
	}
	return lipgloss.JoinVertical(lipgloss.Left, head, "", body, "", help, st)
}

func (m Model) buttonList() string {
	var b strings.Builder
	for i, btn := range config.ButtonOrder {
		raw := m.cfg.Button(m.profile, btn.ID)
		val := config.FormatButtonValue(m.cfg, m.profile, raw)
		line := fmt.Sprintf("%-16s %s", btn.Label, val)
		if i == m.cursor {
			b.WriteString(selected.Render("▸ "+line) + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
	}
	return panel.Render(b.String())
}

func (m Model) sideGrid() string {
	cell := func(n int) string {
		id := fmt.Sprintf("button_%d", n)
		raw := m.cfg.Button(m.profile, id)
		val := config.FormatButtonValueShort(m.cfg, raw)
		if len(val) > 10 {
			val = val[:10]
		}
		txt := fmt.Sprintf("%2d:%-10s", n, val)
		if config.ButtonOrder[m.cursor].ID == id {
			return cellOn.Render(txt)
		}
		return cellOff.Render(txt)
	}
	row := func(from, to int) string {
		var parts []string
		for n := from; n <= to; n++ {
			parts = append(parts, cell(n))
		}
		return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	}
	legend := muted.Render("Yan tuşlar (başparmak ızgarası)")
	hint := muted.Render("Numaralar resmi yazılımdaki\nbutton_1 … button_12 ile aynı.")
	art := lipgloss.JoinVertical(lipgloss.Left,
		legend,
		row(1, 6),
		row(7, 12),
		"",
		hint,
		"",
		muted.Render("Warframe: 1-4 yetenek, 5 gear,"),
		muted.Render("E kullan, G tekerlek, F melee"),
	)
	return panel.Render(art)
}

func (m Model) settingsView() string {
	p := m.cfg.Profiles[m.profile]
	row := func(i int, label, val string) string {
		line := fmt.Sprintf("%-14s %s", label, val)
		if i == m.setField {
			return "▸ " + line
		}
		return "  " + line
	}
	dpi := func(i int) string {
		en := p.DPIEnable[i]
		v := p.DPI[i]
		if v == "" {
			v = "—"
		}
		if en == "0" {
			return v + " (kapalı)"
		}
		return v
	}
	return strings.Join([]string{
		accent.Render("DPI / LED / poll"),
		"",
		row(0, "Poll Hz", or(p.ReportRate, "1000")),
		row(1, "DPI 1", dpi(0)),
		row(2, "DPI 2", dpi(1)),
		row(3, "DPI 3", dpi(2)),
		row(4, "DPI 4", dpi(3)),
		row(5, "DPI 5", dpi(4)),
		row(6, "LED", or(p.LightMode, "static")+"  "+or(p.Color, "—")),
		"",
		muted.Render("± / ← → değer  Esc kapat"),
	}, "\n")
}

var (
	accent     = lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true)
	muted      = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	warn       = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("33")).Padding(0, 1)
	selected   = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("33"))
	profileOn  = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("33")).Bold(true)
	profileOff = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Background(lipgloss.Color("236"))
	panel      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("33")).Padding(0, 1)
	box        = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("51")).Padding(1, 2)
	cellOn     = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("33")).Padding(0, 1)
	cellOff    = lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Background(lipgloss.Color("236")).Padding(0, 1)
)

func or(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func atoi(s string, d int) int {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return d
		}
		n = n*10 + int(ch-'0')
	}
	if n == 0 {
		return d
	}
	return n
}

func stepChoice(cur string, opts []string, dir int, fallback string) string {
	ix := -1
	for i, o := range opts {
		if o == cur {
			ix = i
			break
		}
	}
	if ix < 0 {
		cur = fallback
		for i, o := range opts {
			if o == cur {
				ix = i
				break
			}
		}
	}
	ix += dir
	if ix < 0 {
		ix = 0
	}
	if ix >= len(opts) {
		ix = len(opts) - 1
	}
	return opts[ix]
}

func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "m908.ini"
	}
	return filepath.Join(home, ".config", "m908ctl", "config.ini")
}

func LoadOrPreset(path string) *config.Config {
	if cfg, err := config.Load(path); err == nil {
		return cfg
	}
	return config.New()
}

func nonEmpty(vals []string) []string {
	var out []string
	for _, v := range vals {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
