package config

import (
	"fmt"
	"strings"
)

// SanitizeForApply removes values mouse_m908 cannot write and normalizes macro keys.
func (c *Config) SanitizeForApply() []string {
	var notes []string
	for pi := range c.Profiles {
		p := &c.Profiles[pi]
		for id, val := range p.Buttons {
			if strings.Contains(val, "unknown") || strings.Contains(val, "please report") {
				delete(p.Buttons, id)
				notes = append(notes, fmt.Sprintf("profil %d %s: geçersiz atama kaldırıldı", pi+1, id))
			}
		}
	}
	var clean []Macro
	for _, m := range c.Macros {
		if len(m.Actions) == 0 {
			notes = append(notes, fmt.Sprintf("M%d: boş makro atlandı", m.Slot))
			continue
		}
		onlyRepeat := len(m.Actions) == 1 && m.Actions[0].Op == "repeat"
		if onlyRepeat {
			notes = append(notes, fmt.Sprintf("M%d: geçersiz makro atlandı", m.Slot))
			continue
		}
		for j := range m.Actions {
			m.Actions[j].Value = normalizeMacroKey(m.Actions[j].Value)
		}
		clean = append(clean, m)
	}
	c.Macros = clean
	return notes
}

func normalizeMacroKey(k string) string {
	switch strings.ToLower(k) {
	case "ctrl_l":
		return "Ctrl_l"
	case "ctrl_r":
		return "Ctrl_r"
	case "shift_l":
		return "Shift_l"
	case "shift_r":
		return "Shift_r"
	case "alt_l":
		return "Alt_l"
	case "alt_r":
		return "Alt_r"
	case "super_l":
		return "Super_l"
	case "super_r":
		return "Super_r"
	default:
		return k
	}
}
