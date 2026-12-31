#!/usr/bin/env bash
# Universal one-command Linux installer & updater for xogram (no sudo, no FUSE2 required).
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/rendonett/xogram/main/scripts/install.sh | bash
# Options:
#   --version <tag>     Install a specific GitHub Release tag (e.g. v7.5.3)
#   --local <AppImage>  Install from a local .AppImage file instead of downloading
#   --repo <owner/repo> Override GitHub repository (default: rendonett/xogram)
#   --uninstall         Remove xogram binaries, desktop entry and icons (keeps user chats/tdata)
set -euo pipefail

REPO="${XOGRAM_REPO:-rendonett/xogram}"
VERSION=""
LOCAL_FILE=""
UNINSTALL=0

INSTALL_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/xogram-app"
BIN_DIR="$HOME/.local/bin"
APPS_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
DBUS_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/dbus-1/services"
ICONS_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor"
METAINFO_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/metainfo"

say()  { printf '\033[1;36m==>\033[0m %s\n' "$*"; }
ok()   { printf '\033[1;32m✓\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m!\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31m✗\033[0m %s\n' "$*" >&2; exit 1; }

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)   VERSION="${2:-}"; shift 2 ;;
    --local)     LOCAL_FILE="${2:-}"; shift 2 ;;
    --repo)      REPO="${2:-}"; shift 2 ;;
    --uninstall) UNINSTALL=1; shift ;;
    -h|--help)
      sed -n '2,10p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *) die "Неизвестный флаг: $1 (используй --help)" ;;
  esac
done

if [[ "$UNINSTALL" -eq 1 ]]; then
  say "Удаляю xogram (переписки и настройки в ~/.local/share/xogram не трогаю)..."
  rm -rf "$INSTALL_DIR"
  rm -f "$BIN_DIR/xogram" \
        "$APPS_DIR/org.xogram.desktop.desktop" \
        "$DBUS_DIR/org.xogram.desktop.service" \
        "$METAINFO_DIR/org.xogram.desktop.metainfo.xml"
  find "$ICONS_DIR" \( -name 'org.xogram.desktop*.png' -o -name 'org.xogram.desktop*.svg' \) -delete 2>/dev/null || true
  command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APPS_DIR" >/dev/null 2>&1 || true
  command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f -t "$ICONS_DIR" >/dev/null 2>&1 || true
  ok "xogram удалён. Данные аккаунтов остались нетронутыми."
  exit 0
fi

ARCH="$(uname -m)"
[[ "$ARCH" == "x86_64" ]] || die "Поддерживается только x86_64 (обнаружено: $ARCH)"

download() {
  local url="$1" dst="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fL --progress-bar --retry 3 --retry-delay 2 -o "$dst" "$url"
  elif command -v wget >/dev/null 2>&1; then
    wget -q --show-progress -O "$dst" "$url"
  else
    die "Нужен curl или wget для скачивания."
  fi
}

fetch_text() {
  local url="$1"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL -H "Accept: application/vnd.github+json" "$url"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO- --header="Accept: application/vnd.github+json" "$url"
  else
    die "Нужен curl или wget."
  fi
}

TMPDIR="$(mktemp -d "${TMPDIR:-/tmp}/xogram-install.XXXXXX")"
trap 'rm -rf "$TMPDIR"' EXIT

APPIMAGE="$TMPDIR/xogram.AppImage"
TAG_LABEL="local"

if [[ -n "$LOCAL_FILE" ]]; then
  [[ -f "$LOCAL_FILE" ]] || die "Файл не найден: $LOCAL_FILE"
  say "Устанавливаю из локального AppImage: $LOCAL_FILE"
  cp "$LOCAL_FILE" "$APPIMAGE"
else
  if [[ -n "$VERSION" ]]; then
    API_URL="https://api.github.com/repos/${REPO}/releases/tags/${VERSION}"
  else
    API_URL="https://api.github.com/repos/${REPO}/releases/latest"
  fi
  say "Ищу свежий релиз в github.com/${REPO}..."
  RELEASE_JSON="$(fetch_text "$API_URL")" || die "Не удалось получить релиз с ${API_URL}. Проверь интернет или доступность репозитория."

  TAG_LABEL="$(printf '%s' "$RELEASE_JSON" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
  ASSET_URL="$(printf '%s' "$RELEASE_JSON" | grep -oE 'https://[^"]+linux-x86_64\.AppImage' | head -n 1 || true)"
  SUMS_URL="$(printf '%s' "$RELEASE_JSON" | grep -oE 'https://[^"]+SHA256SUMS\.txt' | head -n 1 || true)"

  [[ -n "$ASSET_URL" ]] || die "В релизе ${TAG_LABEL:-latest} не найден файл *linux-x86_64.AppImage."
  ASSET_NAME="$(basename "$ASSET_URL")"

  say "Скачиваю xogram ${TAG_LABEL} (${ASSET_NAME})..."
  download "$ASSET_URL" "$APPIMAGE"

  if [[ -n "$SUMS_URL" ]] && command -v sha256sum >/dev/null 2>&1; then
    if download "$SUMS_URL" "$TMPDIR/SHA256SUMS.txt" 2>/dev/null; then
      EXPECTED="$(awk -v f="$ASSET_NAME" '$2 == f || $2 == "*"f {print $1; exit}' "$TMPDIR/SHA256SUMS.txt")"
      if [[ -n "$EXPECTED" ]]; then
        ACTUAL="$(sha256sum "$APPIMAGE" | awk '{print $1}')"
        [[ "$ACTUAL" == "$EXPECTED" ]] || die "Не совпала SHA256-сумма! Ожидалось $EXPECTED, получено $ACTUAL."
        ok "SHA256 проверен ($ACTUAL)"
      fi
    fi
  fi
fi

chmod +x "$APPIMAGE"

say "Распаковываю в ${INSTALL_DIR} (FUSE2 не нужен)..."
(cd "$TMPDIR" && "$APPIMAGE" --appimage-extract >/dev/null)
[[ -x "$TMPDIR/squashfs-root/AppRun" ]] || die "Внутри AppImage не найден AppRun."

mkdir -p "$(dirname "$INSTALL_DIR")" "$BIN_DIR" "$APPS_DIR" "$DBUS_DIR" "$ICONS_DIR" "$METAINFO_DIR"
rm -rf "${INSTALL_DIR}.new"
mv "$TMPDIR/squashfs-root" "${INSTALL_DIR}.new"
rm -rf "${INSTALL_DIR}.old"
[[ -d "$INSTALL_DIR" ]] && mv "$INSTALL_DIR" "${INSTALL_DIR}.old"
mv "${INSTALL_DIR}.new" "$INSTALL_DIR"
rm -rf "${INSTALL_DIR}.old"

cat > "$BIN_DIR/xogram" << EOF
#!/usr/bin/env bash
exec "${INSTALL_DIR}/AppRun" "\$@"
EOF
chmod 755 "$BIN_DIR/xogram"

say "Устанавливаю ярлык .desktop, иконки и D-Bus сервис..."
if [[ -f "$INSTALL_DIR/usr/share/applications/org.xogram.desktop.desktop" ]]; then
  cp "$INSTALL_DIR/usr/share/applications/org.xogram.desktop.desktop" "$APPS_DIR/org.xogram.desktop.desktop"
elif [[ -f "$INSTALL_DIR/org.xogram.desktop.desktop" ]]; then
  cp "$INSTALL_DIR/org.xogram.desktop.desktop" "$APPS_DIR/org.xogram.desktop.desktop"
fi

if [[ -f "$APPS_DIR/org.xogram.desktop.desktop" ]]; then
  sed -i -E "s|^Exec=.*xogram|Exec=${BIN_DIR}/xogram|g" "$APPS_DIR/org.xogram.desktop.desktop"
  sed -i -E "s|^TryExec=.*|TryExec=${BIN_DIR}/xogram|g" "$APPS_DIR/org.xogram.desktop.desktop"
fi

if [[ -f "$INSTALL_DIR/usr/share/dbus-1/services/org.xogram.desktop.service" ]]; then
  cp "$INSTALL_DIR/usr/share/dbus-1/services/org.xogram.desktop.service" "$DBUS_DIR/org.xogram.desktop.service"
  sed -i -E "s|^Exec=.*|Exec=${BIN_DIR}/xogram|g" "$DBUS_DIR/org.xogram.desktop.service"
fi

if [[ -f "$INSTALL_DIR/usr/share/metainfo/org.xogram.desktop.metainfo.xml" ]]; then
  cp "$INSTALL_DIR/usr/share/metainfo/org.xogram.desktop.metainfo.xml" "$METAINFO_DIR/org.xogram.desktop.metainfo.xml"
fi

if [[ -d "$INSTALL_DIR/usr/share/icons/hicolor" ]]; then
  cp -a "$INSTALL_DIR/usr/share/icons/hicolor/." "$ICONS_DIR/"
fi

command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APPS_DIR" >/dev/null 2>&1 || true
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f -t "$ICONS_DIR" >/dev/null 2>&1 || true
command -v xdg-mime >/dev/null 2>&1 && xdg-mime default org.xogram.desktop.desktop x-scheme-handler/tg >/dev/null 2>&1 || true

printf '\n'
ok "xogram (${TAG_LABEL}) успешно установлен!"
echo "  Запуск из меню приложений: xogram"
echo "  Запуск из терминала:       ${BIN_DIR}/xogram"
echo "  Удаление:                  curl -fsSL https://raw.githubusercontent.com/${REPO}/main/scripts/install.sh | bash -s -- --uninstall"

case ":${PATH}:" in
  *":${BIN_DIR}:"*) ;;
  *)
    printf '\n'
    warn "${BIN_DIR} не найден в PATH — для запуска командой 'xogram' добавь его:"
    echo "  bash/zsh: echo 'export PATH=\"\$HOME/.local/bin:\$PATH\"' >> ~/.bashrc"
    echo "  fish:     fish_add_path ~/.local/bin"
    ;;
esac
