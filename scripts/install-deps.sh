#!/usr/bin/env bash
# Устанавливает всё, что нужно для сборки xogram на Arch / CachyOS.
set -euo pipefail

# Рантайм-зависимости (как у ayugram-desktop / telegram-desktop в Arch)
runtime=(
  abseil-cpp ada cmark-gfm ffmpeg glib2 hunspell kcoreaddons libavif libfido2
  libheif libjpeg-turbo libjxl libpipewire libsrtp libvpx libxcb libxcomposite
  libxdamage libxext libxfixes libxkbcommon libxrandr libxtst lz4 minizip openal
  openh264 openssl opus pipewire qt6-base qt6-declarative qt6-imageformats
  qt6-svg qt6-wayland rnnoise tlottie xxhash
)

# Сборочные зависимости
build=(
  base-devel git cmake ninja python boost boost-libs glib2-devel
  gobject-introspection qt6-shadertools gperf libtg_owt microsoft-gsl range-v3
  tl-expected vulkan-headers
  ccache mold      # ускорение пересборок и линковки
  pybind11         # этап 3: встроенный Python для плагинов
)

# Опционально: интеграция с десктопом
optional=(
  xdg-desktop-portal
  # библиотеки, которые exteraGram даёт плагинам из коробки
  python-pip python-requests python-beautifulsoup4 python-lxml python-packaging
  python-pillow python-yaml
)

# По умолчанию -Syu: со старой базой пакетов зеркала отдают 404 на уже удалённые
# версии, а -Sy без -u в Arch — частичное обновление, так делать нельзя.
# NO_UPGRADE=1 — ставить без обновления системы (то, что пропало с зеркал,
# придётся взять из archive.archlinux.org через pacman -U).
if [[ "${NO_UPGRADE:-0}" == 1 ]]; then
  sudo pacman -S --needed "${runtime[@]}" "${build[@]}" "${optional[@]}"
else
  sudo pacman -Syu --needed "${runtime[@]}" "${build[@]}" "${optional[@]}"
fi
