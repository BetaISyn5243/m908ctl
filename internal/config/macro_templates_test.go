package config

import (
	"strings"
	"testing"
)

func TestLoadWarframeGameplayPack(t *testing.T) {
	cfg := New()
	cfg.Profiles[0].Buttons["button_7"] = "surf_macro"
	cfg.Profiles[0].Buttons["button_8"] = "forward"
	loaded, err := cfg.LoadWarframeGameplayPack()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) < 3 {
		t.Fatalf("loaded=%v", loaded)
	}
	p := cfg.Profiles[0]
	if p.Buttons["button_1"] != "1" || p.Buttons["button_2"] != "2" || p.Buttons["button_3"] != "3" {
		t.Fatalf("abilities: %v %v %v", p.Buttons["button_1"], p.Buttons["button_2"], p.Buttons["button_3"])
	}
	if p.Buttons["button_10"] != "macro4" {
		t.Fatalf("yan10=%q", p.Buttons["button_10"])
	}
	if p.Buttons["button_11"] != "macro5" {
		t.Fatalf("yan11=%q", p.Buttons["button_11"])
	}
	if p.Buttons["button_12"] != "macro6" {
		t.Fatalf("yan12=%q", p.Buttons["button_12"])
	}
	if p.Buttons["button_7"] != "surf_macro" || p.Buttons["button_8"] != "forward" {
		t.Fatalf("7/8 changed: %q %q", p.Buttons["button_7"], p.Buttons["button_8"])
	}
	bj := cfg.MacroBySlot(4)
	if bj == nil {
		t.Fatal("bullet jump slot empty")
	}
	var space, shift int
	for _, a := range bj.Actions {
		if a.Op == "down" && a.Value == "Space" {
			space++
		}
		if a.Op == "down" && a.Value == "shift_l" {
			shift++
		}
	}
	if space < 2 || shift < 2 {
		t.Fatalf("bullet jump incomplete: space=%d shift=%d actions=%+v", space, shift, bj.Actions)
	}
	melee := cfg.MacroBySlot(5)
	if melee == nil || len(melee.Actions) < 4 {
		t.Fatalf("melee actions=%d", len(melee.Actions))
	}
	oct := cfg.MacroBySlot(6)
	sum := MacroSummary(oct, 6)
	if !strings.Contains(sum, "3") || !strings.Contains(sum, "4") {
		t.Fatalf("octavia sum=%q", sum)
	}
}

func TestApplyMacroTemplate(t *testing.T) {
	cfg := New()
	if err := cfg.ApplyMacroTemplate(5, KhoraWhipclaw); err != nil {
		t.Fatal(err)
	}
	if cfg.MacroBySlot(5) == nil {
		t.Fatal("slot 5 empty")
	}
}
