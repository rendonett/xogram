#!/usr/bin/env bash
# Package a self-contained xogram Linux AppImage from dist/ (or CMAKE_INSTALL_PREFIX).
# Bundles:
#   - usr/bin/xogram + usr/libexec/TelegramDesktop/TelegramWidgetHelper
#   - Embedded Python runtime (stdlib + site-packages for xogram_ws_proxy & plugins)
#   - Qt6 plugins (platforms, wayland, imageformats, iconengines, tls, sqldrivers)
#   - All non-base shared libraries (keeps glibc, GPU/Mesa/Vulkan, Wayland/X11 host-linked)
#   - Optional bundled yt-dlp + ffmpeg tools in usr/bin/
#   - 35+ bundled xogram plugins & xogram_runtime (zero *.key / .env files)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
DIST="${1:-$ROOT/dist}"
OUT_APPIMAGE="${2:-$ROOT/xogram-linux-x86_64.AppImage}"
WORK="${WORK:-$ROOT/build/appimage-work}"
APPDIR="$WORK/AppDir"

[[ -x "$DIST/bin/xogram" ]] || { echo "Missing $DIST/bin/xogram — run ./scripts/build.sh first"; exit 1; }

rm -rf "$APPDIR"
mkdir -p "$APPDIR/usr/bin" "$APPDIR/usr/lib" "$APPDIR/usr/plugins" "$APPDIR/usr/share"

echo "== Copying dist/ into AppDir =="
cp -a "$DIST/bin/." "$APPDIR/usr/bin/"
[[ -d "$DIST/libexec" ]] && cp -a "$DIST/libexec" "$APPDIR/usr/"
cp -a "$DIST/share/." "$APPDIR/usr/share/"

# Never ship signing keys, local whisper weights, or caches inside AppImage
find "$APPDIR" \( -name '*.key' -o -name '.env' -o -name '*.pyc' -o -name '__pycache__' \) -exec rm -rf {} + 2>/dev/null || true
rm -rf "$APPDIR/usr/share/xogram/models"

echo "== Bundling Python binary, stdlib & plugin/ws_proxy packages =="
PY_BIN=$(python3 -c 'import sys; print(sys.executable)')
cp -L "$PY_BIN" "$APPDIR/usr/bin/python3"
chmod +x "$APPDIR/usr/bin/python3"
PY_VER=$(python3 -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")')
PY_STDLIB=$(python3 -c 'import sysconfig; print(sysconfig.get_path("stdlib"))')
PY_PLATLIB=$(python3 -c 'import sysconfig; print(sysconfig.get_path("platstdlib"))')
mkdir -p "$APPDIR/usr/lib/python${PY_VER}"
cp -a "$PY_STDLIB/." "$APPDIR/usr/lib/python${PY_VER}/"
if [[ "$PY_PLATLIB" != "$PY_STDLIB" && -d "$PY_PLATLIB" ]]; then
  cp -an "$PY_PLATLIB/." "$APPDIR/usr/lib/python${PY_VER}/" 2>/dev/null || true
fi
# Trim test suites & __pycache__ from stdlib to save ~40 MB
rm -rf "$APPDIR/usr/lib/python${PY_VER}/test" \
       "$APPDIR/usr/lib/python${PY_VER}/idlelib" \
       "$APPDIR/usr/lib/python${PY_VER}/tkinter" \
       "$APPDIR/usr/lib/python${PY_VER}/ensurepip"
find "$APPDIR/usr/lib/python${PY_VER}" -name '__pycache__' -exec rm -rf {} + 2>/dev/null || true

# Copy third-party Python packages used by exteraGram plugins & xogram_ws_proxy
SITE_DST="$APPDIR/usr/lib/python${PY_VER}/site-packages"
mkdir -p "$SITE_DST"
python3 - "$SITE_DST" << 'PYEOF'
import importlib.util, os, shutil, sys
dst = sys.argv[1]
pkgs = [
    "requests", "urllib3", "charset_normalizer", "idna", "certifi",
    "bs4", "soupsieve", "lxml", "packaging", "PIL", "yaml",
    "httpx", "httpcore", "anyio", "sniffio", "h11", "h2", "hpack", "hyperframe",
    "cryptography", "cffi", "pycparser", "typing_extensions",
]
copied = set()
for mod in pkgs:
    spec = importlib.util.find_spec(mod)
    if not spec or not spec.origin:
        continue
    origin = os.path.realpath(spec.origin)
    if spec.submodule_search_locations:
        src = os.path.realpath(list(spec.submodule_search_locations)[0])
        name = os.path.basename(src)
        if name not in copied and os.path.isdir(src):
            shutil.copytree(src, os.path.join(dst, name), dirs_exist_ok=True,
                            ignore=shutil.ignore_patterns("__pycache__", "*.pyc"))
            copied.add(name)
    elif os.path.isfile(origin):
        name = os.path.basename(origin)
        if name not in copied:
            shutil.copy2(origin, os.path.join(dst, name))
            copied.add(name)
print(f"Copied {len(copied)} Python packages into site-packages")
PYEOF

echo "== Bundling Qt6 plugins =="
QT_PLUGINS=$(qtpaths6 --query QT_INSTALL_PLUGINS 2>/dev/null || qmake6 -query QT_INSTALL_PLUGINS 2>/dev/null || echo "/usr/lib/qt6/plugins")
for sub in platforms platformthemes platforminputcontexts wayland-shell-integration wayland-decoration-client wayland-graphics-integration-client xcbglintegrations imageformats iconengines tls networkinformation sqldrivers; do
  if [[ -d "$QT_PLUGINS/$sub" ]]; then
    cp -a "$QT_PLUGINS/$sub" "$APPDIR/usr/plugins/"
  fi
done
cat > "$APPDIR/usr/bin/qt.conf" << 'EOF'
[Paths]
Prefix = ..
Plugins = plugins
EOF

echo "== Bundling yt-dlp if not already in dist/bin =="
if [[ ! -x "$APPDIR/usr/bin/yt-dlp" ]] && command -v yt-dlp >/dev/null 2>&1; then
  # Prefer standalone yt-dlp binary if non-script; otherwise download static release if online
  if file "$(command -v yt-dlp)" | grep -q ELF; then
    cp -L "$(command -v yt-dlp)" "$APPDIR/usr/bin/yt-dlp"
    chmod +x "$APPDIR/usr/bin/yt-dlp"
  fi
fi

echo "== Collecting shared libraries (keeping glibc, GPU/Mesa/Vulkan, Wayland/X11 host-linked) =="
python3 - "$APPDIR" << 'PYEOF'
import os, re, shutil, subprocess, sys

appdir = sys.argv[1]
lib_dst = os.path.join(appdir, "usr", "lib")

# Standard AppImage excludelist (core libc, dynamic linker, GPU/Mesa/DRI, Wayland/X11 base)
EXCLUDE = (
    "ld-linux", "libc.so", "libm.so", "libmvec.so", "libdl.so", "libpthread.so",
    "librt.so", "libresolv.so", "libutil.so", "libanl.so", "libcrypt.so",
    "libnss_files", "libnss_dns", "libnss_compat", "libthread_db",
    "libGL.so", "libGLX.so", "libGLdispatch.so", "libEGL.so", "libOpenGL.so",
    "libdrm.so", "libgbm.so", "libvulkan.so", "libva.so", "libva-drm.so",
    "libva-x11.so", "libvdpau.so", "libOpenCL.so",
    "libX11.so", "libX11-xcb.so", "libxcb.so", "libXext.so", "libXau.so",
    "libXdmcp.so", "libwayland-client.so", "libwayland-server.so",
    "libwayland-egl.so", "libwayland-cursor.so", "libpipewire-0.3.so",
    "libasound.so", "libpulse.so", "libdbus-1.so", "libsystemd.so",
    "libudev.so", "libfontconfig.so", "libfreetype.so", "libfribidi.so",
    "libharfbuzz.so", "libexpat.so", "libgpg-error.so",
)

def excluded(so):
    return so.startswith(EXCLUDE)

def scan_elfs():
    roots = [
        os.path.join(appdir, "usr", "bin", "xogram"),
        os.path.join(appdir, "usr", "bin", "python3"),
        os.path.join(appdir, "usr", "libexec", "TelegramDesktop", "TelegramWidgetHelper"),
    ]
    for base in (os.path.join(appdir, "usr", "plugins"), os.path.join(appdir, "usr", "lib")):
        for r, _, files in os.walk(base):
            for f in files:
                if f.endswith(".so") or ".so." in f:
                    roots.append(os.path.join(r, f))
    return [p for p in roots if os.path.isfile(p)]

seen_files = set()
copied = {}
queue = scan_elfs()

while queue:
    cur = queue.pop(0)
    if cur in seen_files:
        continue
    seen_files.add(cur)
    try:
        out = subprocess.check_output(["ldd", cur], text=True, stderr=subprocess.DEVNULL)
    except Exception:
        continue
    for line in out.splitlines():
        m = re.match(r"\s*(\S+)\s+=>\s+(\S+)", line)
        if not m:
            continue
        so, path = m.group(1), m.group(2)
        if excluded(so) or not os.path.exists(path):
            continue
        if so not in copied:
            real = os.path.realpath(path)
            dst = os.path.join(lib_dst, so)
            if not os.path.exists(dst):
                shutil.copy2(real, dst)
                os.chmod(dst, 0o755)
            copied[so] = dst
            queue.append(dst)

print(f"Bundled {len(copied)} shared libraries into AppDir/usr/lib")
PYEOF

echo "== Writing AppRun, desktop entry & icon =="
cp "$APPDIR/usr/share/applications/org.xogram.desktop.desktop" "$APPDIR/org.xogram.desktop.desktop"
cp "$APPDIR/usr/share/icons/hicolor/256x256/apps/org.xogram.desktop.png" "$APPDIR/org.xogram.desktop.png"
ln -sf org.xogram.desktop.png "$APPDIR/.DirIcon"

cat > "$APPDIR/AppRun" << EOF
#!/usr/bin/env bash
HERE="\$(dirname "\$(readlink -f "\$0")")"
export PATH="\$HERE/usr/bin:\$PATH"
export LD_LIBRARY_PATH="\$HERE/usr/lib\${LD_LIBRARY_PATH:+:\$LD_LIBRARY_PATH}"
export QT_PLUGIN_PATH="\$HERE/usr/plugins"
export XOGRAM_PYTHON_DIR="\$HERE/usr/share/xogram/python"
export PYTHONHOME="\$HERE/usr"
export PYTHONPATH="\$HERE/usr/share/xogram/python:\$HERE/usr/lib/python${PY_VER}:\$HERE/usr/lib/python${PY_VER}/lib-dynload:\$HERE/usr/lib/python${PY_VER}/site-packages"
exec "\$HERE/usr/bin/xogram" "\$@"
EOF
chmod +x "$APPDIR/AppRun"

echo "== Building AppImage with appimagetool =="
TOOL="$WORK/appimagetool-x86_64.AppImage"
if command -v appimagetool >/dev/null 2>&1; then
  APPIMAGETOOL="$(command -v appimagetool)"
else
  if [[ ! -x "$TOOL" ]]; then
    curl -sSL -o "$TOOL" "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage"
    chmod +x "$TOOL"
  fi
  APPIMAGETOOL="$TOOL"
fi

ARCH=x86_64 APPIMAGE_EXTRACT_AND_RUN=1 "$APPIMAGETOOL" "$APPDIR" "$OUT_APPIMAGE"
chmod +x "$OUT_APPIMAGE"
echo "== AppImage ready: $OUT_APPIMAGE ($(du -h "$OUT_APPIMAGE" | awk '{print $1}')) =="
