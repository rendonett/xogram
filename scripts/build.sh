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

# --- 1c. tdesktop-rust (tlottie + wallet-engine + tinyasr + tinylid + tmath + tmarkdown) ---
RUST_INSTALL="$DEPS/tdesktop-rust"
RUST_STAMP="$RUST_INSTALL/.commit"
DOCKERFILE="$CLIENT/Telegram/build/docker/centos_env/Dockerfile"
PATCHES_DIR="$CLIENT/Telegram/ThirdParty/patches"

_df_commit() {
  awk -v repo="$1" '$0 ~ "^git init " repo "$" {f=1} f && /fetch --depth=1.*origin/ {print $NF; exit}' "$DOCKERFILE"
}
TLOTTIE_REV=$(_df_commit tlottie)
WALLET_REV=$(_df_commit wallet-engine)
TINYASR_REV=$(_df_commit tinyasr)
TINYLID_REV=$(_df_commit tinylid)
TMATH_REV=$(_df_commit tmath)
TMARKDOWN_REV=$(_df_commit tmarkdown)
RUST_KEY=$(printf '%s\n' "$TLOTTIE_REV" "$WALLET_REV" "$TINYASR_REV" "$TINYLID_REV" "$TMATH_REV" "$TMARKDOWN_REV" \
  "$(sha256sum "$PATCHES_DIR/tdesktop_rust/Cargo.lock" "$PATCHES_DIR/wallet-engine.patch" 2>/dev/null | sha256sum | awk '{print $1}')" \
  | sha256sum | awk '{print $1}')

if [[ "$(cat "$RUST_STAMP" 2>/dev/null)" != "$RUST_KEY" || ! -f "$RUST_INSTALL/include/tinyasr/tinyasr.h" || ! -f "$RUST_INSTALL/include/tmath/tmath.h" ]]; then
  echo "== tdesktop-rust (tlottie + wallet-engine + tinyasr + tinylid + tmath + tmarkdown)"
  RUST_WORK="$BUILD/tdesktop-rust-work"
  rm -rf "$RUST_WORK" "$RUST_INSTALL"
  mkdir -p "$RUST_WORK" "$DEPS/cargo"
  export CARGO_HOME="$DEPS/cargo"
  export CARGO_TARGET_DIR="$RUST_WORK/target"
  (
    cd "$RUST_WORK"
    _fetch_repo() {
      local dir="$1" url="$2" rev="$3"
      git init -q "$dir"
      git -C "$dir" remote add origin "$url"
      git -C "$dir" fetch --depth=1 origin "$rev"
      git -C "$dir" reset -q --hard FETCH_HEAD
    }
    _fetch_repo tlottie       https://github.com/dkaraush/tlottie.git      "$TLOTTIE_REV"
    _fetch_repo wallet-engine https://github.com/i582/wallet-engine.git    "$WALLET_REV"
    git -C wallet-engine apply "$PATCHES_DIR/wallet-engine.patch"
    git init -q tinyasr
    git -C tinyasr remote add origin https://github.com/dkaraush/tinyasr.git
    git -C tinyasr sparse-checkout set --cone include src
    git -C tinyasr fetch --depth=1 --filter=blob:none origin "$TINYASR_REV"
    git -C tinyasr checkout -q FETCH_HEAD
    _fetch_repo tinylid       https://github.com/dkaraush/tinylid.git      "$TINYLID_REV"
    _fetch_repo tmath         https://github.com/desktop-app/tmath.git     "$TMATH_REV"
    _fetch_repo tmarkdown     https://github.com/desktop-app/tmarkdown.git "$TMARKDOWN_REV"

    cargo new --lib --vcs none tdesktop_rust
    cd tdesktop_rust
    printf 'pub use ::tlottie;\npub use ::wallet_engine;\npub use ::tinyasr;\npub use ::tinylid;\npub use ::tmath_c;\npub use ::tmarkdown_c;\n' > src/lib.rs
    cp "$PATCHES_DIR/tdesktop_rust/Cargo.toml" "$PATCHES_DIR/tdesktop_rust/Cargo.lock" .
    cargo rustc --locked --ignore-rust-version --lib --release --crate-type staticlib --crate-type cdylib

    mkdir -p "$RUST_INSTALL/lib" \
      "$RUST_INSTALL/include/tlottie" \
      "$RUST_INSTALL/include/wallet_engine" \
      "$RUST_INSTALL/include/tinyasr" \
      "$RUST_INSTALL/include/tinylid" \
      "$RUST_INSTALL/include/tmath" \
      "$RUST_INSTALL/include/tmarkdown"
    cp "$CARGO_TARGET_DIR/release/libtdesktop_rust.a" "$RUST_INSTALL/lib/libtdesktop_rust.a"
    cp ../tlottie/include/tlottie.h "$RUST_INSTALL/include/tlottie/tlottie.h"
    cp ../tinyasr/include/tinyasr.h "$RUST_INSTALL/include/tinyasr/tinyasr.h"
    cp ../tinylid/include/tinylid.h "$RUST_INSTALL/include/tinylid/tinylid.h"
    cp ../tmath/include/tmath.h "$RUST_INSTALL/include/tmath/"
    cp -R ../tmath/replay/. "$RUST_INSTALL/include/tmath/"
    cp ../tmarkdown/include/tmarkdown.h "$RUST_INSTALL/include/tmarkdown/"
    cargo run --manifest-path ../wallet-engine/bindgen/cpp/bindgen/Cargo.toml --locked --ignore-rust-version -- \
      --library --out-dir "$RUST_INSTALL/include/wallet_engine" \
      "$CARGO_TARGET_DIR/release/libtdesktop_rust.so"
  )
  rm -rf "$RUST_WORK"
  echo "$RUST_KEY" > "$RUST_STAMP"
else
  echo "== tdesktop-rust уже собран (${RUST_KEY:0:12})"
fi

# --- 1d. tg_owt (WebRTC M159, коммит из Dockerfile апстрима) -----------------
TG_OWT_REV=$(_df_commit tg_owt)
TG_OWT_INSTALL="$DEPS/tg_owt-install"
TG_OWT_STAMP="$TG_OWT_INSTALL/.commit"
if [[ -n "$TG_OWT_REV" && "$(cat "$TG_OWT_STAMP" 2>/dev/null)" != "$TG_OWT_REV" ]]; then
  echo "== tg_owt @ $TG_OWT_REV"
  TG_OWT_WORK="$BUILD/tg_owt-work"
  rm -rf "$TG_OWT_WORK" "$TG_OWT_INSTALL"
  git init -q "$TG_OWT_WORK"
  git -C "$TG_OWT_WORK" remote add origin https://github.com/desktop-app/tg_owt.git
  git -C "$TG_OWT_WORK" fetch --depth=1 origin "$TG_OWT_REV"
  git -C "$TG_OWT_WORK" reset -q --hard FETCH_HEAD
  git -C "$TG_OWT_WORK" submodule update --init --recursive --depth=1
  owt_extra=()
  if command -v ccache >/dev/null; then
    owt_extra+=(-DCMAKE_C_COMPILER_LAUNCHER=ccache -DCMAKE_CXX_COMPILER_LAUNCHER=ccache)
  fi
  cmake -S "$TG_OWT_WORK" -B "$TG_OWT_WORK/build" -G Ninja -Wno-dev \
    -DCMAKE_BUILD_TYPE=Release \
    -DCMAKE_INSTALL_PREFIX="$TG_OWT_INSTALL" \
    -DTG_OWT_DLOPEN_PIPEWIRE=ON \
    "${owt_extra[@]}"
  cmake --build "$TG_OWT_WORK/build" -j "$JOBS"
  cmake --install "$TG_OWT_WORK/build"
  rm -rf "$TG_OWT_WORK"
  echo "$TG_OWT_REV" > "$TG_OWT_STAMP"
else
  echo "== tg_owt уже собран (${TG_OWT_REV:-system})"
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
export CARGO_HOME="${CARGO_HOME:-$DEPS/cargo}"
export TMPDIR="${TMPDIR:-$BUILD/tmp}"
mkdir -p "$CARGO_HOME" "$TMPDIR"
if command -v ccache >/dev/null; then
  mkdir -p "$CCACHE_DIR"
  ccache --set-config=max_size=8G
  ccache --set-config=sloppiness=pch_defines,time_macros,include_file_mtime,include_file_ctime
  launcher="$ROOT/scripts/ccache-launcher.sh"
  extra+=(-DCMAKE_C_COMPILER_LAUNCHER="$launcher" -DCMAKE_CXX_COMPILER_LAUNCHER="$launcher")
fi
command -v mold   >/dev/null && extra+=(-DCMAKE_EXE_LINKER_FLAGS=-fuse-ld=mold -DCMAKE_SHARED_LINKER_FLAGS=-fuse-ld=mold)

echo "== configure ($BUILD_TYPE, -j$JOBS)"
prefix_paths=()
[[ -d "$DEPS/tdesktop-rust" ]] && prefix_paths+=("$DEPS/tdesktop-rust")
[[ -d "$TG_OWT_INSTALL" ]] && prefix_paths+=("$TG_OWT_INSTALL")
if (( ${#prefix_paths[@]} > 0 )); then
  extra+=(-DCMAKE_PREFIX_PATH="$(IFS=';'; echo "${prefix_paths[*]}")")
fi
if [[ -d "$TG_OWT_INSTALL/lib/cmake/tg_owt" ]]; then
  extra+=(-Dtg_owt_DIR="$TG_OWT_INSTALL/lib/cmake/tg_owt")
elif [[ -d "$TG_OWT_INSTALL/lib64/cmake/tg_owt" ]]; then
  extra+=(-Dtg_owt_DIR="$TG_OWT_INSTALL/lib64/cmake/tg_owt")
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
