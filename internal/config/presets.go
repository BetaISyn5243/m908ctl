package config

func Warframe() *Config {
	c := New()
	p := &c.Profiles[0]
	p.LightMode = "static"
	p.Color = "00c8ff"
	p.Brightness = "2"
	p.Speed = "1"
	p.ScrollSpeed = "1"
	p.ReportRate = "1000"
	p.DPI = [5]string{"800", "1600", "2400", "3200", "6400"}
	p.DPIEnable = [5]string{"1", "1", "1", "1", "0"}
	p.Buttons = map[string]string{
		"button_left":     "left",
		"button_right":    "right",
		"button_middle":   "middle",
		"button_fire":     "left",
		"button_dpi_up":   "dpi+",
		"button_dpi_down": "dpi-",
		"scroll_up":       "scroll_up",
		"scroll_down":     "scroll_down",
		"button_1":        "1",
		"button_2":        "2",
		"button_3":        "3",
		"button_4":        "4",
		"button_5":        "5",
		"button_6":        "e",
		// button_7, button_8 — surfing; dokunma
		"button_9":  "x",
		"button_10": "macro4",
		"button_11": "macro5",
		"button_12": "macro6",
	}
	_ = c.ApplyMacroTemplate(4, BulletJump)
	_ = c.ApplyMacroTemplate(5, SlideMelee)
	_ = c.ApplyMacroTemplate(6, OctaviaRotation)
	return c
}

func Numbers() *Config {
	c := Warframe()
	p := &c.Profiles[0]
	p.Buttons["button_1"] = "1"
	p.Buttons["button_2"] = "2"
	p.Buttons["button_3"] = "3"
	p.Buttons["button_4"] = "4"
	p.Buttons["button_5"] = "5"
	p.Buttons["button_6"] = "6"
	p.Buttons["button_7"] = "7"
	p.Buttons["button_8"] = "8"
	p.Buttons["button_9"] = "9"
	p.Buttons["button_10"] = "0"
	p.Buttons["button_11"] = "Minus"
	p.Buttons["button_12"] = "Equals"
	return c
}

func DefaultMouse() *Config {
	c := Warframe()
	p := &c.Profiles[0]
	p.Buttons["button_1"] = "backward"
	p.Buttons["button_2"] = "forward"
	p.Buttons["button_3"] = "dpi-cycle"
	p.Buttons["button_4"] = "profile_switch"
	p.Buttons["button_5"] = "none"
	p.Buttons["button_6"] = "none"
	p.Buttons["button_7"] = "none"
	p.Buttons["button_8"] = "none"
	p.Buttons["button_9"] = "none"
	p.Buttons["button_10"] = "none"
	p.Buttons["button_11"] = "none"
	p.Buttons["button_12"] = "none"
	return c
}

func CopyProfile(dst, src *Profile) {
	*dst = *src
	dst.Buttons = map[string]string{}
	for k, v := range src.Buttons {
		dst.Buttons[k] = v
	}
	dst.Extra = map[string]string{}
	for k, v := range src.Extra {
		dst.Extra[k] = v
	}
}
