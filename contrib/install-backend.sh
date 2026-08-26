#!/usr/bin/env bash
set -euo pipefail

# mouse_m908 backend: HID protokolünü fare belleğine yazar.
# udev kuralı normal kullanıcıya USB erişimi verir; tak-çıkar gerekir.

PKG_CACHE="${HOME}/.cache/yay/mouse_m908/mouse_m908-3.5-1-x86_64.pkg.tar.zst"
RULE_SRC="$(cd "$(dirname "$0")" && pwd)/mouse_m908.rules"

if [[ "${EUID}" -eq 0 ]]; then
  echo "root olarak değil, kendi kullanıcınla çalıştır (sudo içeride sorulur)."
  exit 1
fi

if command -v mouse_m908 >/dev/null 2>&1; then
  echo "mouse_m908 zaten kurulu: $(command -v mouse_m908)"
else
  if [[ -f "${PKG_CACHE}" ]]; then
    echo "Önceden derlenmiş paketi kuruyorum…"
    sudo pacman -U --noconfirm "${PKG_CACHE}"
  elif command -v yay >/dev/null 2>&1; then
    yay -S mouse_m908 --noconfirm
  else
    echo "AUR paketi yok. https://github.com/dokutan/mouse_m908"
    exit 1
  fi
fi

if [[ -f "${RULE_SRC}" ]]; then
  sudo install -m 644 "${RULE_SRC}" /etc/udev/rules.d/mouse_m908.rules
  sudo udevadm control --reload-rules || true
  sudo udevadm trigger || true
fi

echo
echo "Tamam. Fareyi USB'den çıkarıp takın, sonra:"
echo "  m908ctl doctor"
echo "  m908ctl"
echo
echo "input-remapper açıksa oyunda tuş yutabilir:"
echo "  systemctl --user stop input-remapper.service"
echo "  systemctl --user mask input-remapper.service"
