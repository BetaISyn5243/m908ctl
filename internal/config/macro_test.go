package config

import (
	"strings"
	"testing"
)

func TestParseMacroRef(t *testing.T) {
	cases := []struct {
		in   string
		slot int
		mode MacroRepeatMode
		cnt  int
		ok   bool
	}{
		{"macro1", 1, MacroRepeatOnce, 0, true},
		{"macro12", 12, MacroRepeatOnce, 0, true},
		{"macro1:while", 1, MacroRepeatWhile, 0, true},
		{"macro3:until", 3, MacroRepeatUntil, 0, true},
		{"macro2:25", 2, MacroRepeatCount, 25, true},
		{"dpi+", 0, 0, 0, false},
		{"macro16", 0, 0, 0, false},
	}
	for _, tc := range cases {
		ref, ok := ParseMacroRef(tc.in)
		if ok != tc.ok {
			t.Fatalf("%q ok=%v want %v", tc.in, ok, tc.ok)
		}
		if !ok {
			continue
		}
		if ref.Slot != tc.slot || ref.Mode != tc.mode || ref.Count != tc.cnt {
			t.Fatalf("%q got %+v want slot=%d mode=%d cnt=%d", tc.in, ref, tc.slot, tc.mode, tc.cnt)
		}
		if ref.String() != tc.in {
			t.Fatalf("%q roundtrip %q", tc.in, ref.String())
		}
	}
}

func TestMacroSummary(t *testing.T) {
	m := &Macro{Slot: 1, Actions: []MacroAction{
		{Op: "down", Value: "1"},
		{Op: "up", Value: "1"},
		{Op: "delay", Value: "5"},
		{Op: "down", Value: "e"},
		{Op: "up", Value: "e"},
	}}
	sum := MacroSummary(m, 4)
	if !strings.Contains(sum, "1") || !strings.Contains(sum, "e") {
		t.Fatalf("summary=%q", sum)
	}
}

func TestButtonsUsingSlot(t *testing.T) {
	cfg := Warframe()
	cfg.Profiles[0].Buttons["button_9"] = "macro1"
	cfg.Profiles[0].Buttons["button_12"] = "macro1"
	cfg.Macros = []Macro{{Slot: 1, Actions: []MacroAction{{Op: "down", Value: "e"}}}}
	users := cfg.ButtonsUsingSlot(0, 1)
	if len(users) != 2 {
		t.Fatalf("users=%d", len(users))
	}
}

func TestSetMacroActionsLimit(t *testing.T) {
	cfg := New()
	actions := make([]MacroAction, 68)
	for i := range actions {
		actions[i] = MacroAction{Op: "delay", Value: "1"}
	}
	err := cfg.SetMacroActions(1, actions)
	if err == nil {
		t.Fatal("expected limit error")
	}
	actions = actions[:67]
	if err := cfg.SetMacroActions(1, actions); err != nil {
		t.Fatal(err)
	}
	if len(cfg.MacroBySlot(1).Actions) != 67 {
		t.Fatalf("actions=%d", len(cfg.MacroBySlot(1).Actions))
	}
}

func TestFormatButtonValueSharedSlot(t *testing.T) {
	cfg := New()
	cfg.Profiles[0].Buttons["button_9"] = "macro1"
	cfg.Profiles[0].Buttons["button_12"] = "macro1"
	cfg.Macros = []Macro{{Slot: 1, Actions: []MacroAction{
		{Op: "down", Value: "1"},
		{Op: "up", Value: "1"},
	}}}
	s := FormatButtonValue(cfg, 0, "macro1")
	if !strings.Contains(s, "M1") {
		t.Fatalf("missing M1: %q", s)
	}
	if !strings.Contains(s, "Yan 9") || !strings.Contains(s, "Yan 12") {
		t.Fatalf("missing shared buttons: %q", s)
	}
}

func TestSequenceMacroRef(t *testing.T) {
	cfg := New()
	cfg.SetButton(0, "button_3", "1,e")
	if !strings.HasPrefix(cfg.Button(0, "button_3"), "macro") {
		t.Fatalf("got %q", cfg.Button(0, "button_3"))
	}
	ref, ok := ParseMacroRef(cfg.Button(0, "button_3"))
	if !ok || ref.Slot < 1 {
		t.Fatalf("ref %+v", ref)
	}
	m := cfg.MacroBySlot(ref.Slot)
	if m == nil || len(m.Actions) < 4 {
		t.Fatalf("actions=%v", m)
	}
}
