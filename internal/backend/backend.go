package backend

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/BetaISyn5243/m908ctl/internal/config"
)

const (
	VendorID  = "04d9"
	ProductID = "fc4d"
	Model     = "908"
)

type Status struct {
	Binary       string
	MousePresent bool
	USBPermOK    bool
	Remapper     string
	Hint         string
}

func FindBinary() (string, error) {
	if env := os.Getenv("MOUSE_M908"); env != "" {
		if st, err := os.Stat(env); err == nil && !st.IsDir() {
			return env, nil
		}
	}
	if p, err := exec.LookPath("mouse_m908"); err == nil {
		return p, nil
	}
	candidates := []string{
		"/usr/bin/mouse_m908",
		"/usr/local/bin/mouse_m908",
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "mouse_m908"),
			filepath.Join(dir, "bin", "mouse_m908"),
		)
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates,
			filepath.Join(cwd, "mouse_m908"),
			filepath.Join(cwd, "bin", "mouse_m908"),
		)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, nil
		}
	}
	return "", errors.New("mouse_m908 bulunamadı; contrib/install-backend.sh çalıştırın veya AUR'dan mouse_m908 kurun")
}

func MousePresent() bool {
	out, err := exec.Command("lsusb").Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), VendorID+":"+ProductID)
}

func Doctor() Status {
	s := Status{MousePresent: MousePresent()}
	if bin, err := FindBinary(); err == nil {
		s.Binary = bin
	}
	if out, err := exec.Command("pgrep", "-a", "input-remapper").Output(); err == nil && len(bytes.TrimSpace(out)) > 0 {
		s.Remapper = strings.TrimSpace(string(out))
	}
	switch {
	case !s.MousePresent:
		s.Hint = "Pusat V8 görünmüyor (04d9:fc4d). USB kabloyu kontrol edin."
	case s.Binary == "":
		s.Hint = "Backend yok. Terminalde: contrib/install-backend.sh"
	case s.Remapper != "":
		s.Hint = "input-remapper çalışıyor; oyunda tuşları yutabilir. Durdurun: systemctl --user stop input-remapper"
	default:
		s.USBPermOK = true
		s.Hint = "Fare bağlı, backend hazır."
	}
	return s
}

func Read(dest string) error {
	cfg, raw, err := ReadLive()
	if err != nil {
		return err
	}
	if dest == "-" || dest == "" {
		_, err = os.Stdout.Write(raw)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dest, raw, 0o644); err != nil {
		return err
	}
	_ = cfg
	return nil
}

func ReadLive() (*config.Config, []byte, error) {
	bin, err := FindBinary()
	if err != nil {
		return nil, nil, err
	}
	raw, err := runOut(bin, "-R", "-", "-M", Model)
	if err != nil {
		raw, err = runOut(bin, "-R", "-", "-M", Model, "-k")
	}
	if err != nil {
		return nil, nil, fmt.Errorf("fare okunamadı: %w", err)
	}
	cfg, err := config.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, raw, fmt.Errorf("fare çıktısı ayrıştırılamadı: %w", err)
	}
	if cfg.Button(cfg.ProfileIndex(), "button_left") == "" && cfg.Profiles[0].LightMode == "" {
		return nil, raw, fmt.Errorf("fare boş cevap verdi; USB iznini kontrol edin")
	}
	return cfg, raw, nil
}

func Apply(configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("config okunamadı: %w", err)
	}
	notes := cfg.SanitizeForApply()
	if err := cfg.Save(configPath); err != nil {
		return fmt.Errorf("config kaydedilemedi: %w", err)
	}
	bin, err := FindBinary()
	if err != nil {
		return err
	}
	if err := run(bin, "-c", configPath, "-M", Model); err != nil {
		return fmt.Errorf("ayar yazılamadı: %w", err)
	}
	if len(cfg.Macros) > 0 {
		if err := run(bin, "-m", configPath, "-M", Model); err != nil {
			return fmt.Errorf("makrolar yazılamadı: %w", err)
		}
	}
	_ = notes
	return nil
}

func SetProfile(n int) error {
	if n < 1 || n > 5 {
		return fmt.Errorf("profil 1-5 olmalı, gelen: %d", n)
	}
	bin, err := FindBinary()
	if err != nil {
		return err
	}
	return run(bin, "-p", fmt.Sprintf("%d", n), "-M", Model)
}

func run(bin string, args ...string) error {
	_, err := runOut(bin, args...)
	return err
}

func runOut(bin string, args ...string) ([]byte, error) {
	out, err := execOnce(bin, args)
	if err == nil {
		return out, nil
	}
	msg := strings.TrimSpace(string(out) + " " + err.Error())
	if !isPerm(err, msg) {
		if len(bytes.TrimSpace(out)) > 0 && looksLikeINI(out) {
			return out, nil
		}
		return out, fmt.Errorf("%s", firstLine(strings.TrimSpace(string(out)), err))
	}
	abs, _ := filepath.Abs(bin)
	out2, err2 := execOnce("pkexec", append([]string{abs}, args...))
	if err2 == nil {
		return out2, nil
	}
	return out2, fmt.Errorf("%s\npkexec: %s", firstLine(strings.TrimSpace(string(out)), err), firstLine(strings.TrimSpace(string(out2)), err2))
}

func execOnce(name string, args []string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	out := stdout.Bytes()
	if err != nil {
		if looksLikeINI(out) {
			return out, nil
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return []byte(msg), err
	}
	return out, nil
}

func looksLikeINI(b []byte) bool {
	s := string(b)
	return strings.Contains(s, "[profile1]") || strings.Contains(s, "button_left=")
}

func isPerm(err error, msg string) bool {
	low := strings.ToLower(msg + err.Error())
	return strings.Contains(low, "permission") ||
		strings.Contains(low, "access denied") ||
		strings.Contains(low, "could not open") ||
		strings.Contains(low, "unable to open") ||
		strings.Contains(low, "operation not permitted")
}

func firstLine(msg string, err error) string {
	if msg != "" {
		if i := strings.IndexByte(msg, '\n'); i > 0 {
			return msg[:i]
		}
		return msg
	}
	return err.Error()
}
