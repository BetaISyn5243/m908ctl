package config

import (
	"bytes"
	"strings"
	"testing"
)

func TestWarframeRoundTrip(t *testing.T) {
	orig := New()
	orig.SetButton(0, "button_3", "1,e")
	var buf bytes.Buffer
	if err := orig.Write(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Parse(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got.Button(0, "button_3"), "macro") {
		t.Fatalf("sequence should become macro, got %q", got.Button(0, "button_3"))
	}
	if len(got.Macros) != 1 {
		t.Fatalf("macros=%d", len(got.Macros))
	}
	if got.Macros[0].Actions[0].Op != "down" || got.Macros[0].Actions[0].Value != "1" {
		t.Fatalf("macro actions: %+v", got.Macros[0].Actions)
	}
}

func TestParseMouseM908Dump(t *testing.T) {
	raw := `# Model: 908
# Currently active profile: 1

[profile1]
color=ff0000
brightness=2
speed=0
lightmode=wave
report_rate=1000
# Active dpi level for this profile: 3
dpi1=400
dpi2=800
dpi3=1600
button_left=left
button_1=1
button_4=Num_Minus
button_7=backward
button_9=macro1

[profile2]
lightmode=breathing
button_1=1
`
	got, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got.ActiveProfile != 1 {
		t.Fatalf("active=%d", got.ActiveProfile)
	}
	if got.Profiles[0].LightMode != "wave" {
		t.Fatalf("lightmode=%q", got.Profiles[0].LightMode)
	}
	if got.Profiles[0].Color != "ff0000" {
		t.Fatalf("color=%q", got.Profiles[0].Color)
	}
	if got.Button(0, "button_4") != "Num_Minus" {
		t.Fatalf("button_4=%q", got.Button(0, "button_4"))
	}
	if got.Button(0, "button_9") != "macro1" {
		t.Fatalf("button_9=%q", got.Button(0, "button_9"))
	}
	if got.Profiles[0].Extra["_active_dpi"] != "3" {
		t.Fatalf("active dpi extra=%q", got.Profiles[0].Extra["_active_dpi"])
	}
	if got.Profiles[0].DPI[2] != "1600" {
		t.Fatalf("dpi3=%q", got.Profiles[0].DPI[2])
	}
}

func TestParseExample(t *testing.T) {
	raw := "[profile1]\nbutton_1=e\nlightmode=static\n\n;## macro1\n;# down\ta\n;# up\ta\n"
	got, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got.Button(0, "button_1") != "e" {
		t.Fatalf("got %q", got.Button(0, "button_1"))
	}
	if got.Profiles[0].LightMode != "static" {
		t.Fatalf("lightmode %q", got.Profiles[0].LightMode)
	}
	if len(got.Macros) != 1 || got.Macros[0].Slot != 1 {
		t.Fatalf("macros %+v", got.Macros)
	}
}
