#!/usr/bin/env python3
"""Bundle non-system shared libraries (media codecs, FFmpeg, libjxl, abseil, etc.)
into <pkgdir>/usr/lib/xogram and set $ORIGIN RUNPATH via patchelf.

Keeps core OS, GPU/Wayland/X11, Qt6, KDE, Python, GTK/GLib/TLS libraries linked
against the host system so desktop integration, themes, WebKitGTK, and Python
site-packages keep working cleanly.
"""
from __future__ import annotations

import os
import re
import shutil
import subprocess
import sys

DENY_PREFIXES = (
    # Core OS / glibc / C++ runtime (MUST match host libc & GPU drivers!)
    "ld-linux", "libc.so", "libm.so", "libmvec.so", "libdl.so", "libpthread.so",
    "librt.so", "libresolv.so", "libutil.so", "libgcc_s.so", "libstdc++.so",
    "libgomp.so", "libanl.so", "libcrypt.so",
    # GPU / Display / Audio server / Kernel / Hardware
    "libGL", "libEGL", "libOpenGL", "libvulkan", "libdrm", "libgbm",
    "libva", "libvdpau", "libOpenCL", "libwayland", "libX11", "libxcb",
    "libX", "libxkb", "libpipewire", "libspa", "libpulse", "libasound",
    "libdbus", "libsystemd", "libudev", "libcap", "libseccomp", "libacl", "libattr",
    # Qt6 / KDE / Python (must match host plugins & /usr/lib/python3.x stdlib!)
    "libQt6", "libKF6", "libpython3",
    # Stable GTK/GLib/Fonts/TLS/System core (shared with Qt/WebKitGTK)
    "libglib-", "libgio-", "libgobject-", "libgmodule-",
    "libcairo", "libpango", "libfontconfig", "libfreetype", "libharfbuzz",
    "libfribidi", "libgdk_pixbuf", "librsvg", "libpixman", "libpng",
    "libjpeg", "libwebp", "libz.so", "libbz2", "liblzma", "libzstd", "liblz4",
    "libssl", "libcrypto", "libgnutls", "libnss", "libnspr", "libplc4", "libplds4",
    "libp11-kit", "libkrb5", "libgssapi", "libk5crypto", "libcom_err", "libkeyutils",
    "libicu", "libpcre2", "libexpat", "libffi", "libmount", "libblkid",
    "libgmp", "libnettle", "libhogweed", "libtasn1", "libidn2", "libunistring",
    "libbrotli", "liblcms2", "libcurl", "libnghttp", "libngtcp2", "libssh",
    "libpsl", "libproxy", "libgraphite2", "libthai", "libdatrie", "libunibreak",
    "libmd4c", "libdouble-conversion", "libb2", "libduktape", "libglycin",
    "liburing", "libunwind", "libleancrypto", "libsmime3", "libnssutil3",
)


def is_denied(soname: str) -> bool:
    return soname.startswith(DENY_PREFIXES)


def read_needed(path: str) -> list[str]:
    out = subprocess.check_output(["readelf", "-d", path], text=True)
    return re.findall(r"\(NEEDED\)\s+Shared library: \[([^\]]+)\]", out)


def main() -> int:
    if len(sys.argv) != 3:
        print(f"Usage: {sys.argv[0]} <binary_path> <dest_lib_dir>", file=sys.stderr)
        return 2

    bin_path = os.path.abspath(sys.argv[1])
    dest_dir = os.path.abspath(sys.argv[2])
    os.makedirs(dest_dir, exist_ok=True)

    ldd_map: dict[str, str] = {}
    for line in subprocess.check_output(["ldd", bin_path], text=True).splitlines():
        m = re.match(r"\s*(\S+)\s+=>\s+(\S+)", line)
        if m and os.path.exists(m.group(2)):
            ldd_map[m.group(1)] = m.group(2)

    bundled: dict[str, str] = {}
    queue = [bin_path]
    visited = {bin_path}

    while queue:
        cur = queue.pop(0)
        for so in read_needed(cur):
            if is_denied(so):
                continue
            src = ldd_map.get(so)
            if not src:
                cand = os.path.join("/usr/lib", so)
                if os.path.exists(cand):
                    src = cand
            if not src:
                print(f"ERROR: cannot resolve needed library {so} (from {cur})", file=sys.stderr)
                return 1
            real_src = os.path.realpath(src)
            if so not in bundled:
                bundled[so] = real_src
                if real_src not in visited:
                    visited.add(real_src)
                    queue.append(real_src)

    # Copy each resolved shared library directly under its exact SONAME in dest_dir
    for so, real_src in sorted(bundled.items()):
        dst = os.path.join(dest_dir, so)
        shutil.copy2(real_src, dst)
        os.chmod(dst, 0o755)
        subprocess.check_call(["patchelf", "--set-rpath", "$ORIGIN", dst])

    # Point the main xogram binary to $ORIGIN/../lib/xogram
    subprocess.check_call(["patchelf", "--set-rpath", "$ORIGIN/../lib/xogram", bin_path])

    total_mib = sum(os.path.getsize(os.path.join(dest_dir, so)) for so in bundled) / (1024 * 1024)
    print(f"==> Bundled {len(bundled)} private shared libraries ({total_mib:.1f} MiB) into {dest_dir}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
