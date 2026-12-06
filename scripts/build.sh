#!/usr/bin/env bash
# Сборка xogram: tde2e (из tdlib) + клиент.
#
#   ./scripts/build.sh              # Release
#   BUILD_TYPE=Debug ./scripts/build.sh
#   JOBS=6 ./scripts/build.sh       # если не хватает RAM
#
# Ключи берутся из .env в корне (см. .env.example).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
CLIENT="$ROOT/client"
DEPS="$ROOT/deps"
BUILD="$ROOT/build"

[[ -f "$ROOT/.env" ]] && source "$ROOT/.env"
: "${XOGRAM_API_ID:?Задай XOGRAM_API_ID в .env (https://my.telegram.org)}"
: "${XOGRAM_API_HASH:?Задай XOGRAM_API_HASH в .env (https://my.telegram.org)}"

# Обёртки /usr/lib/ccache/bin из PATH убираем: ccache подключается через
# CMAKE_*_COMPILER_LAUNCHER, иначе компилятор завернётся в него дважды.
PATH=$(tr ':' '\n' <<<"$PATH" | grep -vx '/usr/lib/ccache/bin/\?' | paste -sd:)
export PATH

BUILD_TYPE="${BUILD_TYPE:-Release}"
JOBS="${JOBS:-8}"   # ~1.5–2 ГБ RAM на поток в тяжёлых файлах

free_gb=$(df --output=avail -BG "$ROOT" | tail -1 | tr -dc '0-9')
# С нуля нужно ~30 ГБ. Повторная сборка перезаписывает объекты в build/ на месте,
# а ccache живёт в ~/.cache (другой диск), так что ей хватает пары гигабайт.
need_gb=30
[[ -f "$BUILD/client/build.ninja" ]] && need_gb=3
if (( free_gb < need_gb )); then
  echo "!! Свободно ${free_gb} ГБ, рекомендуется >= ${need_gb} ГБ. Продолжить? [y/N]"
  [[ -t 0 ]] || exit 1   # в фоне спросить некого
  read -r ans; [[ "$ans" == [yY] ]] || exit 1
fi

mkdir -p "$DEPS" "$BUILD"
LOG="$BUILD/build-$(date +%Y%m%d-%H%M%S).log"
exec > >(tee -a "$LOG") 2>&1
echo "== лог: $LOG"
start=$(date +%s)

# --- 1. tde2e ---------------------------------------------------------------
# Коммит tdlib берём из Dockerfile апстрима, чтобы он менялся вместе с мерджами.
TD_COMMIT=$(awk '/^git init tde2e/{f=1} f && /fetch --depth=1 origin/{print $NF; exit}' \
  "$CLIENT/Telegram/build/docker/centos_env/Dockerfile")
[[ "$TD_COMMIT" =~ ^[0-9a-f]{40}$ ]] || { echo "Не нашёл коммит tdlib в Dockerfile"; exit 1; }
TD_SRC="$DEPS/td"
TD_INSTALL="$DEPS/tde2e-install"
TD_STAMP="$TD_INSTALL/.commit"

if [[ "$(cat "$TD_STAMP" 2>/dev/null)" != "$TD_COMMIT" ]]; then
  echo "== tde2e @ $TD_COMMIT"
  rm -rf "$TD_SRC" "$TD_INSTALL"
  git init -q "$TD_SRC"
  git -C "$TD_SRC" remote add origin https://github.com/tdlib/td.git
  git -C "$TD_SRC" fetch --depth=1 origin "$TD_COMMIT"
  git -C "$TD_SRC" reset -q --hard FETCH_HEAD
  cmake -S "$TD_SRC" -B "$TD_SRC/build" -G Ninja -Wno-dev \
    -DCMAKE_BUILD_TYPE=Release \
    -DCMAKE_INSTALL_PREFIX="$TD_INSTALL" \
    -DTD_E2E_ONLY=ON
  cmake --build "$TD_SRC/build" -j "$JOBS"
  cmake --install "$TD_SRC/build"
  echo "$TD_COMMIT" > "$TD_STAMP"
else
  echo "== tde2e уже собран ($TD_COMMIT)"
fi

# --- 1b. whisper.cpp (встроенный офлайн STT без внешних зависимостей) -------
WHISPER_SRC="$DEPS/whisper.cpp"
WHISPER_INSTALL="$DEPS/whisper-install"
WHISPER_VK_STAMP="$WHISPER_INSTALL/.vulkan-v1"
WANT_VULKAN=OFF
if command -v glslc >/dev/null 2>&1 && [[ -f /usr/include/vulkan/vulkan.h ]]; then
  WANT_VULKAN=ON
fi
if [[ ! -f "$WHISPER_INSTALL/lib/libwhisper.a" ]] \
   || [[ "$WANT_VULKAN" == "ON" && ! -f "$WHISPER_VK_STAMP" ]]; then
  echo "== whisper.cpp (static, Vulkan=$WANT_VULKAN)"
  if [[ ! -d "$WHISPER_SRC/.git" ]]; then
    git clone --depth 1 https://github.com/ggml-org/whisper.cpp.git "$WHISPER_SRC"
  fi
  VK_PREFIX_ARGS=()
  if [[ "$WANT_VULKAN" == "ON" ]]; then
    SPIRV_SRC="$DEPS/SPIRV-Headers"
    SPIRV_INSTALL="$DEPS/spirv-headers-install"
    if [[ ! -d "$SPIRV_INSTALL/share/cmake/SPIRV-Headers" ]]; then
      if [[ ! -d "$SPIRV_SRC/.git" ]]; then
        git clone --depth 1 https://github.com/KhronosGroup/SPIRV-Headers.git "$SPIRV_SRC"
      fi
      cmake -S "$SPIRV_SRC" -B "$BUILD/spirv-headers" -G Ninja -Wno-dev \
        -DCMAKE_INSTALL_PREFIX="$SPIRV_INSTALL"
      cmake --install "$BUILD/spirv-headers"
    fi
    VK_PREFIX_ARGS=(-DCMAKE_PREFIX_PATH="$SPIRV_INSTALL")
  fi
  rm -rf "$BUILD/whisper" "$WHISPER_INSTALL"
  cmake -S "$WHISPER_SRC" -B "$BUILD/whisper" -G Ninja -Wno-dev \
    "${VK_PREFIX_ARGS[@]}" \
    -DCMAKE_BUILD_TYPE=Release \
    -DCMAKE_INSTALL_PREFIX="$WHISPER_INSTALL" \
    -DBUILD_SHARED_LIBS=OFF \
    -DWHISPER_BUILD_EXAMPLES=OFF \
    -DWHISPER_BUILD_TESTS=OFF \
    -DWHISPER_BUILD_SERVER=OFF \
    -DGGML_OPENMP=OFF \
    -DGGML_NATIVE=OFF \
    -DGGML_AVX2=ON \
    -DGGML_FMA=ON \
    -DGGML_F16C=ON \
    -DGGML_VULKAN="$WANT_VULKAN"
  cmake --build "$BUILD/whisper" -j "$JOBS"
  cmake --install "$BUILD/whisper"
  if [[ "$WANT_VULKAN" == "ON" ]]; then
    echo "vulkan" > "$WHISPER_VK_STAMP"
  fi
else
  echo "== whisper.cpp уже собран (Vulkan=$WANT_VULKAN)"
fi

# --- 2. Клиент --------------------------------------------------------------
extra=()
# ccache по умолчанию живёт в ~/.cache — держим его рядом с проектом.
# Настройки пишем в ccache.conf, а не в env: тогда они действуют и при ручном
# `ninja -C build/client`. Без pch_defines/time_macros файлы с PCH (их ~1750)
# не кэшируются вовсе. GCC собирает .gch недетерминированно, поэтому важно,
# чтобы и сам .gch доставался из кэша — иначе любой touch заголовка из PCH
# (git checkout/merge) делает промахами все зависимые файлы. Для этого
# лаунчер scripts/ccache-launcher.sh удаляет старый .gch перед пересборкой.
export CCACHE_DIR="${CCACHE_DIR:-$DEPS/ccache}"
if command -v ccache >/dev/null; then
  mkdir -p "$CCACHE_DIR"
  ccache --set-config=max_size=8G
  ccache --set-config=sloppiness=pch_defines,time_macros,include_file_mtime,include_file_ctime
  launcher="$ROOT/scripts/ccache-launcher.sh"
  extra+=(-DCMAKE_C_COMPILER_LAUNCHER="$launcher" -DCMAKE_CXX_COMPILER_LAUNCHER="$launcher")
fi
command -v mold   >/dev/null && extra+=(-DCMAKE_EXE_LINKER_FLAGS=-fuse-ld=mold -DCMAKE_SHARED_LINKER_FLAGS=-fuse-ld=mold)

echo "== configure ($BUILD_TYPE, -j$JOBS)"
if [[ -d "$DEPS/tdesktop-rust" ]]; then
  extra+=(-DCMAKE_PREFIX_PATH="$DEPS/tdesktop-rust")
fi
cmake -S "$CLIENT" -B "$BUILD/client" -G Ninja -Wno-dev \
  -DCMAKE_BUILD_TYPE="$BUILD_TYPE" \
  -DCMAKE_INSTALL_PREFIX="$ROOT/dist" \
  -DTDESKTOP_API_ID="$XOGRAM_API_ID" \
  -DTDESKTOP_API_HASH="$XOGRAM_API_HASH" \
  -DDESKTOP_APP_DISABLE_AUTOUPDATE=ON \
  -DCMAKE_EXPORT_COMPILE_COMMANDS=ON \
  -Dtde2e_DIR="$TD_INSTALL/lib/cmake/tde2e" \
  "${extra[@]}"

ln -sfn "$BUILD/client/compile_commands.json" "$CLIENT/compile_commands.json"

echo "== build"
cmake --build "$BUILD/client" -j "$JOBS"

# Готовое приложение кладём в dist/, чтобы build/ можно было удалить
echo "== install → $ROOT/dist"
cmake --install "$BUILD/client" --strip

mins=$(( ($(date +%s) - start) / 60 ))
echo
echo "== готово за ${mins} мин"
echo "== приложение: $(find "$ROOT/dist/bin" -maxdepth 1 -type f -executable | head -1)"
