# m908ctl

[![CI](https://github.com/BetaISyn5243/m908ctl/actions/workflows/ci.yml/badge.svg)](https://github.com/BetaISyn5243/m908ctl/actions/workflows/ci.yml)

Linux terminal panel for the **Pusat V8 / Redragon M908 Impact** (`04d9:fc4d`).

Button maps, DPI, and macros are written to **onboard mouse memory** through [mouse_m908](https://github.com/dokutan/mouse_m908). Games such as Warframe receive real HID keyboard events — no Input Remapper, no Piper, no uinput overlay.

| Layer | Result |
|-------|--------|
| Vendor Windows `.rar` / `setup.exe` | Windows-only HID software; Wine does not see the device cleanly |
| Piper | Cannot talk to this Holtek chip |
| Input Remapper | Userspace remap; Proton and many games grab the physical device and ignore the virtual one |
| **m908ctl** | Firmware-level bindings that survive across games and sessions |

Turkish notes: [README.tr.md](README.tr.md)

---

## Quick start (Arch / CachyOS)

```bash
git clone https://github.com/BetaISyn5243/m908ctl.git
cd m908ctl
./contrib/install-backend.sh   # mouse_m908 + udev (sudo)
# unplug and replug the mouse
go build -o m908ctl .
./m908ctl doctor
./m908ctl                      # TUI
```

In the panel: select a side button, press Enter, type a key (`1`, `e`, `f`, `ctrl_l+c`), then **a** to write to the mouse.

Warframe preset in one command:

```bash
./m908ctl preset warframe
```

| Side | Warframe preset |
|------|-----------------|
| 1–4  | Abilities 1–4 |
| 5    | Gear / 5 |
| 6    | E (use) |
| 7    | G (gear wheel) |
| 8    | F (melee) |
| 9    | X |
| 10   | C |
| 11   | Q |
| 12   | R (reload) |

Sequence macros: assign `1,e` (press 1, then E). That becomes an onboard macro slot.

---

## CLI

```
m908ctl                 TUI
m908ctl doctor          USB / backend / remapper check
m908ctl apply [ini]     write ~/.config/m908ctl/config.ini to the mouse
m908ctl read  [file]    dump current onboard config
m908ctl profile 1-5
m908ctl preset warframe|numbers|default
m908ctl gameplay        load gameplay pack and write to the mouse
```

Valid key names: [mouse_m908 keymap](https://github.com/dokutan/mouse_m908/blob/master/keymap.md).

---

## Requirements

- Go 1.24+
- [mouse_m908](https://github.com/dokutan/mouse_m908) USB backend (GPL-3; installed separately)
- Pusat V8 / Redragon M908 Impact on Linux

```bash
make build    # go build -o m908ctl .
make doctor   # build + ./m908ctl doctor
make test
```

---

## License

MIT for m908ctl. The USB backend is GPL-3 (`mouse_m908`); install it separately.

---

## Author

**Batuhan TURGUT** · [GitHub](https://github.com/BetaISyn5243)

Systems and product software with [Crafteon-Software](https://github.com/Crafteon-Software).
