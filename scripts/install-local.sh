#!/usr/bin/env bash
# Ставит собранный xogram для текущего пользователя (без sudo):
# ярлык в меню приложений, иконки, D-Bus сервис и ~/.local/bin/xogram.
#
#   ./scripts/install-local.sh              # установить / обновить
#   ./scripts/install-local.sh --uninstall  # убрать
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$ROOT/dist"
APP_ID=org.xogram.desktop
DATA="${XDG_DATA_HOME:-$HOME/.local/share}"
BIN="$HOME/.local/bin/xogram"

files=(
  "$DATA/applications/$APP_ID.desktop"
  "$DATA/dbus-1/services/$APP_ID.service"
  "$DATA/metainfo/$APP_ID.metainfo.xml"
  "$BIN"
)

refresh() {
  command -v update-desktop-database >/dev/null && update-desktop-database -q "$DATA/applications" || true
  command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -q -t "$DATA/icons/hicolor" 2>/dev/null || true
}

if [[ "${1:-}" == --uninstall ]]; then
  rm -fv "${files[@]}"
  find "$DATA/icons/hicolor" -name "$APP_ID*" -print -delete 2>/dev/null || true
  refresh
  exit 0
fi

[[ -x "$DIST/bin/xogram" ]] || { echo "Нет $DIST/bin/xogram — сначала ./scripts/build.sh"; exit 1; }

mkdir -p "$(dirname "$BIN")" "$DATA/applications" "$DATA/dbus-1/services" "$DATA/metainfo"
ln -sfn "$DIST/bin/xogram" "$BIN"

# Exec с абсолютным путём: лаунчеры не всегда видят ~/.local/bin в PATH
sed -e "s|^TryExec=xogram|TryExec=$BIN|" \
    -e "s|^Exec=env DESKTOPINTEGRATION=1 xogram |Exec=env DESKTOPINTEGRATION=1 $BIN |" \
    -e "s|^Exec=xogram |Exec=$BIN |" \
    "$DIST/share/applications/$APP_ID.desktop" > "$DATA/applications/$APP_ID.desktop"
sed -e "s|^Exec=.*|Exec=$BIN|" \
    "$DIST/share/dbus-1/services/$APP_ID.service" > "$DATA/dbus-1/services/$APP_ID.service"
cp "$DIST/share/metainfo/$APP_ID.metainfo.xml" "$DATA/metainfo/"
cp -r "$DIST/share/icons/hicolor" "$DATA/icons/"

refresh
echo "Готово: xogram есть в меню приложений, из терминала — команда xogram"
