package config

import "fmt"

type MacroTemplate struct {
	Name          string
	Desc          string
	SuggestSlot   int
	SuggestButton string
	Repeat        MacroRepeatMode
	Count         int
	Actions       []MacroAction
}

// BulletJump — Ctrl+Space (bullet jump) → Space (çift zıpla) → Shift Shift (iki roll).
var BulletJump = MacroTemplate{
	Name:          "Bullet jump",
	Desc:          "Ctrl+Space → Space → Shift Shift (parkour)",
	SuggestSlot:   4,
	SuggestButton: "button_10",
	Actions: []MacroAction{
		{Op: "down", Value: "ctrl_l"},
		{Op: "delay", Value: "4"},
		{Op: "down", Value: "Space"},
		{Op: "up", Value: "Space"},
		{Op: "delay", Value: "2"},
		{Op: "up", Value: "ctrl_l"},
		{Op: "delay", Value: "6"},
		{Op: "down", Value: "Space"},
		{Op: "up", Value: "Space"},
		{Op: "delay", Value: "6"},
		{Op: "down", Value: "shift_l"},
		{Op: "up", Value: "shift_l"},
		{Op: "delay", Value: "5"},
		{Op: "down", Value: "shift_l"},
		{Op: "up", Value: "shift_l"},
	},
}

// SlideMelee — slide attack: çömel + sol tık.
var SlideMelee = MacroTemplate{
	Name:          "Slide melee",
	Desc:          "Çömel + melee vuruş (slide attack)",
	SuggestSlot:   5,
	SuggestButton: "button_11",
	Actions: []MacroAction{
		{Op: "down", Value: "ctrl_l"},
		{Op: "down", Value: "mouse_left"},
		{Op: "up", Value: "mouse_left"},
		{Op: "up", Value: "ctrl_l"},
	},
}

// OctaviaRotation — Overframe: Metronome(3) → Mallet(1) → Amp(4).
var OctaviaRotation = MacroTemplate{
	Name:          "Octavia rotasyon",
	Desc:          "3 → 1 → 4 (Metronome, Mallet, Amp)",
	SuggestSlot:   6,
	SuggestButton: "button_12",
	Actions: []MacroAction{
		{Op: "down", Value: "3"}, {Op: "up", Value: "3"},
		{Op: "delay", Value: "12"},
		{Op: "down", Value: "1"}, {Op: "up", Value: "1"},
		{Op: "delay", Value: "8"},
		{Op: "down", Value: "4"}, {Op: "up", Value: "4"},
	},
}

// OctaviaNourishRotation — Nourish(2) → Metronome(3) → Mallet(1) → Amp(4).
var OctaviaNourishRotation = MacroTemplate{
	Name:          "Octavia + Nourish",
	Desc:          "2 → 3 → 1 → 4 (Helminth Nourish build)",
	SuggestSlot:   6,
	SuggestButton: "button_12",
	Actions: []MacroAction{
		{Op: "down", Value: "2"}, {Op: "up", Value: "2"},
		{Op: "delay", Value: "10"},
		{Op: "down", Value: "3"}, {Op: "up", Value: "3"},
		{Op: "delay", Value: "12"},
		{Op: "down", Value: "1"}, {Op: "up", Value: "1"},
		{Op: "delay", Value: "8"},
		{Op: "down", Value: "4"}, {Op: "up", Value: "4"},
	},
}

// KhoraWhipclaw — Whipclaw(1) + Strangledome(4).
var KhoraWhipclaw = MacroTemplate{
	Name:          "Khora 1+4",
	Desc:          "Whipclaw → Strangledome",
	SuggestSlot:   7,
	SuggestButton: "button_12",
	Actions: []MacroAction{
		{Op: "down", Value: "1"}, {Op: "up", Value: "1"},
		{Op: "delay", Value: "6"},
		{Op: "down", Value: "4"}, {Op: "up", Value: "4"},
	},
}

// TitaniaCast — Razorwing(4) → Spellbind(1).
var TitaniaCast = MacroTemplate{
	Name:          "Titania 4+1",
	Desc:          "Razorwing → Spellbind",
	SuggestSlot:   7,
	SuggestButton: "button_12",
	Actions: []MacroAction{
		{Op: "down", Value: "4"}, {Op: "up", Value: "4"},
		{Op: "delay", Value: "10"},
		{Op: "down", Value: "1"}, {Op: "up", Value: "1"},
	},
}

// MeleeHeavy — F equip + sol tık (hızlı melee).
var MeleeHeavy = MacroTemplate{
	Name:          "Melee F + vuruş",
	Desc:          "F → melee → sol tık",
	SuggestSlot:   5,
	SuggestButton: "button_11",
	Actions: []MacroAction{
		{Op: "down", Value: "f"},
		{Op: "up", Value: "f"},
		{Op: "delay", Value: "5"},
		{Op: "down", Value: "mouse_left"},
		{Op: "up", Value: "mouse_left"},
	},
}

// WarframeMacroTemplates — şablon menüsü (t).
var WarframeMacroTemplates = []MacroTemplate{
	BulletJump,
	SlideMelee,
	MeleeHeavy,
	OctaviaRotation,
	OctaviaNourishRotation,
	KhoraWhipclaw,
	TitaniaCast,
	{Name: "Yetenek 1", Desc: "Tek tuş 1", Actions: []MacroAction{{Op: "down", Value: "1"}, {Op: "up", Value: "1"}}},
	{Name: "Yetenek 2", Desc: "Tek tuş 2", Actions: []MacroAction{{Op: "down", Value: "2"}, {Op: "up", Value: "2"}}},
	{Name: "Yetenek 3", Desc: "Tek tuş 3", Actions: []MacroAction{{Op: "down", Value: "3"}, {Op: "up", Value: "3"}}},
}

func (c *Config) ApplyMacroTemplate(slot int, tpl MacroTemplate) error {
	return c.SetMacroActions(slot, tpl.Actions)
}

// LoadWarframeGameplayPack — Yan 1-3 yetenek, 10 BJ, 11 melee, 12 Octavia. Yan 7-8 dokunulmaz.
func (c *Config) LoadWarframeGameplayPack() (loaded []string, err error) {
	idx := c.ProfileIndex()
	p := &c.Profiles[idx]
	keep7 := p.Buttons["button_7"]
	keep8 := p.Buttons["button_8"]

	p.Buttons["button_1"] = "1"
	p.Buttons["button_2"] = "2"
	p.Buttons["button_3"] = "3"

	macros := []struct {
		slot int
		tpl  MacroTemplate
		btn  string
	}{
		{4, BulletJump, "button_10"},
		{5, SlideMelee, "button_11"},
		{6, OctaviaRotation, "button_12"},
	}
	for _, m := range macros {
		if e := c.ApplyMacroTemplate(m.slot, m.tpl); e != nil {
			return loaded, e
		}
		p.Buttons[m.btn] = fmt.Sprintf("macro%d", m.slot)
		loaded = append(loaded, fmt.Sprintf("M%d=%s → %s", m.slot, m.tpl.Name, buttonLabelShort(m.btn)))
	}
	loaded = append(loaded, "Yan1=1  Yan2=2  Yan3=3  (klavye yerine)")
	if keep7 != "" {
		p.Buttons["button_7"] = keep7
		loaded = append(loaded, "Yan7 korundu: "+keep7)
	}
	if keep8 != "" {
		p.Buttons["button_8"] = keep8
		loaded = append(loaded, "Yan8 korundu: "+keep8)
	}
	return loaded, nil
}

// LoadWarframeSidePack — geriye uyumluluk; gameplay paketine yönlendirir.
func (c *Config) LoadWarframeSidePack() ([]string, error) {
	return c.LoadWarframeGameplayPack()
}

func buttonLabelShort(id string) string {
	switch id {
	case "button_10":
		return "Yan 10"
	case "button_11":
		return "Yan 11"
	case "button_12":
		return "Yan 12"
	default:
		return id
	}
}

func SlotSummary(c *Config, slot int) string {
	m := c.MacroBySlot(slot)
	sum := MacroSummary(m, 3)
	if sum == "" {
		return "boş"
	}
	return sum
}
