# m908ctl (Türkçe)

Linux terminal paneli: **Pusat V8 / Redragon M908 Impact** (`04d9:fc4d`).

Tuş atamaları, DPI ve makrolar [mouse_m908](https://github.com/dokutan/mouse_m908) ile **fare belleğine** yazılır. Warframe gibi oyunlar gerçek HID klavye olaylarını görür — Input Remapper, Piper veya uinput katmanı yok.

İngilizce dokümantasyon: [README.md](README.md)

---

## Oyun paketi

`m` → kütüphane → **`g`**

| Tuş | Atama | Not |
|-----|--------|-----|
| Yan 1–3 | `1` `2` `3` | Yetenek — klavye yerine |
| Yan 7–8 | **dokunulmaz** | Surf vb. mevcut ayar korunur |
| Yan 10 | **Bullet jump** (M4) | Ctrl+Space → Space → Shift Shift |
| Yan 11 | **Slide melee** (M5) | Çömel + sol tık |
| Yan 12 | **Octavia 3→1→4** (M6) | Metronome → Mallet → Amp |

Sonra **`a`** ile fareye yazın.

Tek komut:

```bash
./m908ctl gameplay
```

## Şablon değiştir (tuşa bağlamadan)

Makro editöründe **`t`**:

- Bullet jump
- Slide melee / Melee F+vuruş
- Octavia rotasyon / Octavia+Nourish (2→3→1→4)
- Khora 1+4
- Titania 4+1

Yan 12’ye Khora veya Titania koymak için: M6 slotunu açın → `t` → istediğiniz frame.

## Çömel tuşu Ctrl değilse

Oyun içi ayarlardan çömel tuşuna bakın. Varsayılan `ctrl_l`. Farklıysa editörde M4 adımlarını değiştirin (`n` ile).

## Kurulum (Arch / CachyOS)

```bash
git clone https://github.com/BetaISyn5243/m908ctl.git
cd m908ctl
./contrib/install-backend.sh   # mouse_m908 + udev (sudo)
# fareyi çıkarıp takın
go build -o m908ctl .
./m908ctl doctor
./m908ctl
```

## Yazar

**Batuhan TURGUT** · [GitHub](https://github.com/BetaISyn5243)

[Crafteon-Software](https://github.com/Crafteon-Software) ile sistem ve ürün yazılımı.
