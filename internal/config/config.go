package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const ProfileCount = 5

var ButtonOrder = []Button{
	{ID: "button_left", Label: "Sol tık", Group: "main"},
	{ID: "button_right", Label: "Sağ tık", Group: "main"},
	{ID: "button_middle", Label: "Orta tık", Group: "main"},
	{ID: "button_fire", Label: "Fire", Group: "main"},
	{ID: "button_dpi_up", Label: "DPI +", Group: "main"},
	{ID: "button_dpi_down", Label: "DPI -", Group: "main"},
	{ID: "scroll_up", Label: "Tekerlek yukarı", Group: "main"},
	{ID: "scroll_down", Label: "Tekerlek aşağı", Group: "main"},
	{ID: "button_1", Label: "Yan 1", Group: "side"},
	{ID: "button_2", Label: "Yan 2", Group: "side"},
	{ID: "button_3", Label: "Yan 3", Group: "side"},
	{ID: "button_4", Label: "Yan 4", Group: "side"},
	{ID: "button_5", Label: "Yan 5", Group: "side"},
	{ID: "button_6", Label: "Yan 6", Group: "side"},
	{ID: "button_7", Label: "Yan 7", Group: "side"},
	{ID: "button_8", Label: "Yan 8", Group: "side"},
	{ID: "button_9", Label: "Yan 9", Group: "side"},
	{ID: "button_10", Label: "Yan 10", Group: "side"},
	{ID: "button_11", Label: "Yan 11", Group: "side"},
	{ID: "button_12", Label: "Yan 12", Group: "side"},
}

type Button struct {
	ID    string
	Label string
	Group string
}

type Macro struct {
	Slot    int
	Actions []MacroAction
}

type MacroAction struct {
	Op    string
	Value string
}

type Profile struct {
	LightMode   string
	Color       string
	Brightness  string
	Speed       string
	ScrollSpeed string
	DPI         [5]string
	DPIEnable   [5]string
	ReportRate  string
	Buttons     map[string]string
	Extra       map[string]string
}

type Config struct {
	ActiveProfile int // 1-5, 0 = unknown
	Profiles      [ProfileCount]Profile
	Macros        []Macro
}

func New() *Config {
	c := &Config{}
	for i := range c.Profiles {
		c.Profiles[i].Buttons = map[string]string{}
		c.Profiles[i].Extra = map[string]string{}
	}
	return c
}

func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}

func (c *Config) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return c.Write(f)
}

func Parse(r io.Reader) (*Config, error) {
	c := New()
	sc := bufio.NewScanner(r)
	section := ""
	var curMacro *Macro

	flushMacro := func() {
		if curMacro != nil && curMacro.Slot > 0 {
			c.Macros = append(c.Macros, *curMacro)
		}
		curMacro = nil
	}

	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		trim := strings.TrimSpace(line)

		if strings.HasPrefix(trim, ";##") {
			flushMacro()
			name := strings.TrimSpace(strings.TrimPrefix(trim, ";##"))
			slot := 0
			if strings.HasPrefix(strings.ToLower(name), "macro") {
				fmt.Sscanf(name[5:], "%d", &slot)
			}
			curMacro = &Macro{Slot: slot}
			section = ""
			continue
		}
		if strings.HasPrefix(trim, ";#") && curMacro != nil {
			rest := strings.TrimSpace(strings.TrimPrefix(trim, ";#"))
			op, val, _ := strings.Cut(rest, "\t")
			if val == "" {
				parts := strings.Fields(rest)
				if len(parts) >= 2 {
					op, val = parts[0], parts[1]
				} else if len(parts) == 1 {
					op = parts[0]
				}
			}
			curMacro.Actions = append(curMacro.Actions, MacroAction{Op: op, Value: val})
			continue
		}
		if strings.HasPrefix(trim, "#") || trim == "" {
			parseMetaComment(c, section, trim)
			continue
		}
		if strings.HasPrefix(trim, "[") && strings.HasSuffix(trim, "]") {
			flushMacro()
			section = strings.ToLower(strings.Trim(trim, "[]"))
			continue
		}
		key, val, ok := strings.Cut(trim, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		idx := profileIndex(section)
		if idx < 0 {
			continue
		}
		applyKV(&c.Profiles[idx], key, val)
	}
	flushMacro()
	return c, sc.Err()
}

func parseMetaComment(c *Config, section, trim string) {
	if n := trailingInt(trim, "Currently active profile:"); n >= 1 && n <= ProfileCount {
		c.ActiveProfile = n
		return
	}
	if strings.Contains(trim, "Active dpi level") {
		if n := lastInt(trim); n >= 1 && n <= 5 {
			if idx := profileIndex(section); idx >= 0 {
				c.Profiles[idx].Extra["_active_dpi"] = strconv.Itoa(n)
			}
		}
	}
}

func trailingInt(line, prefix string) int {
	i := strings.Index(line, prefix)
	if i < 0 {
		return 0
	}
	return lastInt(line[i+len(prefix):])
}

func lastInt(s string) int {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r < '0' || r > '9'
	})
	if len(fields) == 0 {
		return 0
	}
	v, err := strconv.Atoi(fields[len(fields)-1])
	if err != nil {
		return 0
	}
	return v
}

func (c *Config) ProfileIndex() int {
	if c.ActiveProfile >= 1 && c.ActiveProfile <= ProfileCount {
		return c.ActiveProfile - 1
	}
	return 0
}

func profileIndex(section string) int {
	if !strings.HasPrefix(section, "profile") {
		return -1
	}
	n, err := strconv.Atoi(strings.TrimPrefix(section, "profile"))
	if err != nil || n < 1 || n > ProfileCount {
		return -1
	}
	return n - 1
}

func applyKV(p *Profile, key, val string) {
	switch {
	case key == "lightmode":
		p.LightMode = val
	case key == "color":
		p.Color = val
	case key == "brightness":
		p.Brightness = val
	case key == "speed":
		p.Speed = val
	case key == "scrollspeed":
		p.ScrollSpeed = val
	case key == "report_rate":
		p.ReportRate = val
	case strings.HasPrefix(key, "dpi") && strings.HasSuffix(key, "_enable"):
		n, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(key, "dpi"), "_enable"))
		if n >= 1 && n <= 5 {
			p.DPIEnable[n-1] = val
		}
	case strings.HasPrefix(key, "dpi"):
		n, _ := strconv.Atoi(strings.TrimPrefix(key, "dpi"))
		if n >= 1 && n <= 5 {
			p.DPI[n-1] = val
		}
	case strings.HasPrefix(key, "button_") || strings.HasPrefix(key, "scroll_"):
		p.Buttons[key] = val
	default:
		p.Extra[key] = val
	}
}

func (c *Config) Write(w io.Writer) error {
	if c.ActiveProfile >= 1 {
		if _, err := fmt.Fprintf(w, "# Currently active profile: %d\n\n", c.ActiveProfile); err != nil {
			return err
		}
	}
	for i, p := range c.Profiles {
		if _, err := fmt.Fprintf(w, "[profile%d]\n", i+1); err != nil {
			return err
		}
		writeKV := func(k, v string) error {
			if v == "" {
				return nil
			}
			_, err := fmt.Fprintf(w, "%s=%s\n", k, v)
			return err
		}
		if err := writeKV("lightmode", p.LightMode); err != nil {
			return err
		}
		if err := writeKV("color", p.Color); err != nil {
			return err
		}
		if err := writeKV("brightness", p.Brightness); err != nil {
			return err
		}
		if err := writeKV("speed", p.Speed); err != nil {
			return err
		}
		if err := writeKV("scrollspeed", p.ScrollSpeed); err != nil {
			return err
		}
		for n := 1; n <= 5; n++ {
			if err := writeKV(fmt.Sprintf("dpi%d_enable", n), p.DPIEnable[n-1]); err != nil {
				return err
			}
			if err := writeKV(fmt.Sprintf("dpi%d", n), p.DPI[n-1]); err != nil {
				return err
			}
		}
		if err := writeKV("report_rate", p.ReportRate); err != nil {
			return err
		}
		for _, b := range ButtonOrder {
			if err := writeKV(b.ID, p.Buttons[b.ID]); err != nil {
				return err
			}
		}
		for k, v := range p.Extra {
			if strings.HasPrefix(k, "_") {
				continue
			}
			if err := writeKV(k, v); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	if len(c.Macros) == 0 {
		return nil
	}
	if _, err := io.WriteString(w, "# Macro definitions (applied with mouse_m908 -m)\n"); err != nil {
		return err
	}
	for _, m := range c.Macros {
		if _, err := fmt.Fprintf(w, ";## macro%d\n", m.Slot); err != nil {
			return err
		}
		for _, a := range m.Actions {
			if a.Value == "" {
				if _, err := fmt.Fprintf(w, ";# %s\n", a.Op); err != nil {
					return err
				}
				continue
			}
			if _, err := fmt.Fprintf(w, ";# %s\t%s\n", a.Op, a.Value); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	return nil
}

func (c *Config) Button(profile int, id string) string {
	if profile < 0 || profile >= ProfileCount {
		return ""
	}
	return c.Profiles[profile].Buttons[id]
}

func (c *Config) SetButton(profile int, id, value string) {
	if profile < 0 || profile >= ProfileCount {
		return
	}
	value = strings.TrimSpace(value)
	if value == "" {
		delete(c.Profiles[profile].Buttons, id)
		return
	}
	if strings.Contains(value, ",") && !strings.HasPrefix(value, "fire:") {
		slot := c.ensureSequenceMacro(value)
		c.Profiles[profile].Buttons[id] = fmt.Sprintf("macro%d", slot)
		return
	}
	c.Profiles[profile].Buttons[id] = value
}

func (c *Config) ensureSequenceMacro(seq string) int {
	actions := sequenceToActions(seq)
	sig := macroSignature(actions)
	for _, m := range c.Macros {
		if macroSignature(m.Actions) == sig {
			return m.Slot
		}
	}
	used := map[int]bool{}
	for _, m := range c.Macros {
		used[m.Slot] = true
	}
	slot := 1
	for used[slot] && slot <= 15 {
		slot++
	}
	c.Macros = append(c.Macros, Macro{Slot: slot, Actions: actions})
	return slot
}

func sequenceToActions(seq string) []MacroAction {
	var out []MacroAction
	parts := strings.Split(seq, ",")
	for i, p := range parts {
		key := strings.TrimSpace(p)
		if key == "" {
			continue
		}
		if i > 0 {
			out = append(out, MacroAction{Op: "delay", Value: "5"})
		}
		out = append(out,
			MacroAction{Op: "down", Value: key},
			MacroAction{Op: "up", Value: key},
		)
	}
	return out
}

func macroSignature(actions []MacroAction) string {
	var b strings.Builder
	for _, a := range actions {
		b.WriteString(a.Op)
		b.WriteByte(':')
		b.WriteString(a.Value)
		b.WriteByte(';')
	}
	return b.String()
}

func ButtonLabel(id string) string {
	for _, b := range ButtonOrder {
		if b.ID == id {
			return b.Label
		}
	}
	return id
}
