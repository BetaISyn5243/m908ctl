package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/BetaISyn5243/m908ctl/internal/backend"
	"github.com/BetaISyn5243/m908ctl/internal/config"
	"github.com/BetaISyn5243/m908ctl/internal/tui"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	path := tui.DefaultConfigPath()
	if len(args) == 0 {
		return tui.Run(tui.LoadOrPreset(path), path)
	}
	switch args[0] {
	case "tui", "ui":
		return tui.Run(tui.LoadOrPreset(path), path)
	case "doctor", "status":
		return doctor()
	case "apply":
		cfgPath := path
		if len(args) > 1 {
			cfgPath = args[1]
		}
		return backend.Apply(cfgPath)
	case "read":
		dest := "-"
		if len(args) > 1 {
			dest = args[1]
		}
		return backend.Read(dest)
	case "profile":
		if len(args) < 2 {
			return fmt.Errorf("kullanım: m908ctl profile 1-5")
		}
		n, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		return backend.SetProfile(n)
	case "gameplay":
		return gameplay(path)
	case "preset":
		if len(args) < 2 {
			return fmt.Errorf("kullanım: m908ctl preset warframe|numbers|default")
		}
		var cfg *config.Config
		switch args[1] {
		case "warframe":
			cfg = config.Warframe()
		case "numbers":
			cfg = config.Numbers()
		case "default":
			cfg = config.DefaultMouse()
		default:
			return fmt.Errorf("bilinmeyen preset: %s", args[1])
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := cfg.Save(path); err != nil {
			return err
		}
		fmt.Println("yazıldı:", path)
		return backend.Apply(path)
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("bilinmeyen komut: %s\n\n%s", args[0], usage)
	}
}

func gameplay(path string) error {
	cfg, err := config.Load(path)
	if err != nil {
		cfg = config.New()
	}
	if _, err := cfg.LoadWarframeGameplayPack(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := cfg.Save(path); err != nil {
		return err
	}
	fmt.Println("config:", path)
	fmt.Println("Yan1-3=1,2,3  Yan10=bullet jump  Yan11=slide melee  Yan12=Octavia  Yan7-8 korundu")
	fmt.Println("Fareye yazılıyor…")
	if err := backend.Apply(path); err != nil {
		return err
	}
	fmt.Println("Tamam — fare belleğine yazıldı.")
	return nil
}

func doctor() error {
	s := backend.Doctor()
	fmt.Println("m908ctl doctor")
	fmt.Println("  fare (04d9:fc4d):", yn(s.MousePresent))
	if s.Binary != "" {
		fmt.Println("  mouse_m908:     ", s.Binary)
	} else {
		fmt.Println("  mouse_m908:      yok")
	}
	if s.Remapper != "" {
		fmt.Println("  input-remapper: ", s.Remapper)
	} else {
		fmt.Println("  input-remapper:  kapalı")
	}
	fmt.Println("  ", s.Hint)
	return nil
}

func yn(v bool) string {
	if v {
		return "var"
	}
	return "yok"
}

const usage = `m908ctl — Pusat V8 / Redragon M908 tuş paneli (Linux)

Atamalar fare belleğine yazılır. Input Remapper/Piper gibi
yazılım katmanı yoktur; Warframe tuşu gerçek klavyeden gelmiş gibi görür.

  m908ctl                 terminal paneli
  m908ctl doctor          fare / backend / remapper kontrolü
  m908ctl gameplay        oyun paketini yükle ve fareye yaz
  m908ctl apply [ini]     config.ini'yi fareye yaz
  m908ctl read  [ini]     faredeki ayarı oku
  m908ctl profile 1-5     aktif profil
  m908ctl preset warframe Warframe tuşlarını yaz ve uygula

Tuş örnekleri: 1  e  f  ctrl_l+c  dpi+  backward  1,e
Ayrıntı: https://github.com/dokutan/mouse_m908/blob/master/keymap.md
`
