#!/usr/bin/env python3
"""Load every corpus plugin inside bubblewrap (no network, no home, 15s timeout).

This EXECUTES third-party plugin code (sandboxed). Run it yourself if you accept that:

    python3 -I scripts/sandbox-load.py [corpus] > docs/load-report.md
"""

from __future__ import annotations

import collections
import json
import pathlib
import re
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

ROOT = pathlib.Path(__file__).resolve().parent.parent
PY = ROOT / "client/Telegram/SourceFiles/xogram/python"
API_TL = ROOT / "client/Telegram/SourceFiles/mtproto/scheme/api.tl"
sys.path.insert(0, str(PY))
from xogram_runtime.plugins import PluginError, parse_metadata  # noqa: E402


def bwrap(plugin: pathlib.Path) -> list[str]:
    return [
        "bwrap", "--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib",
        "--symlink", "usr/lib64", "/lib64", "--symlink", "usr/bin", "/bin",
        "--ro-bind", "/etc/ssl", "/etc/ssl", "--proc", "/proc", "--dev", "/dev",
        "--tmpfs", "/tmp", "--ro-bind", str(PY), "/x/python",
        "--ro-bind", str(API_TL), "/x/python/xogram_runtime/api.tl",
        "--ro-bind", str(ROOT / "tests/sandbox_one.py"), "/x/one.py",
        "--ro-bind", str(plugin), "/x/plugin.plugin",
        "--unshare-all", "--die-with-parent", "--new-session",
        "python3", "-I", "/x/one.py", "/x/plugin.plugin",
    ]


def run(plugin: pathlib.Path) -> dict:
    try:
        done = subprocess.run(bwrap(plugin), capture_output=True, text=True, timeout=15)
        line = done.stdout.strip().splitlines()[-1] if done.stdout.strip() else ""
        return json.loads(line) if line else {"ok": False, "error": f"crashed ({done.returncode})"}
    except subprocess.TimeoutExpired:
        return {"ok": False, "error": "timeout (blocks in load)"}
    except json.JSONDecodeError:
        return {"ok": False, "error": "bad output"}


def latest(corpus: pathlib.Path) -> dict:
    found = {}
    for path in sorted(corpus.rglob("*.plugin")):
        try:
            info = parse_metadata(path.read_text(encoding="utf-8"), str(path))
        except (OSError, UnicodeDecodeError, PluginError):
            continue
        ver = tuple(int(x) for x in re.findall(r"\d+", info.version)[:4])
        if info.id not in found or found[info.id][0] < ver:
            found[info.id] = (ver, info, path)
    return found


def classify(error: str) -> str:
    if not error:
        return "ok"
    if "pip failed" in error:
        return "нужны pip-зависимости (в песочнице нет сети)"
    if "UnsupportedOnDesktop" in error:
        return "Android API при загрузке"
    if "timeout" in error:
        return "таймаут"
    return "ошибка"


def main():
    corpus = pathlib.Path(sys.argv[1] if len(sys.argv) > 1 else ROOT / "corpus")
    plugins = latest(corpus)
    with ThreadPoolExecutor(max_workers=6) as pool:
        results = dict(zip(plugins, pool.map(lambda k: run(plugins[k][2]), plugins)))
    kinds = collections.Counter(classify(r.get("error", "")) for r in results.values())
    total = len(results)
    out = ["# Загрузка плагинов в песочнице", "",
           f"Каждый из {total} плагинов загружен в xogram-рантайме (фейковый клиент) внутри bubblewrap:",
           "без сети, без доступа к домашней папке, таймаут 15 с. Проверяется исполнение модуля и `on_plugin_load`.",
           "", "| Результат | Плагинов |", "|---|---|"]
    for kind, n in kinds.most_common():
        out.append(f"| {kind} | {n} ({100 * n // total}%) |")
    out += ["", "## Ошибки", "", "| Плагин | id | Ошибка |", "|---|---|---|"]
    for pid, r in sorted(results.items(), key=lambda x: plugins[x[0]][1].name.lower()):
        if not r.get("ok"):
            err = (r.get("error") or "").replace("|", "\\|").replace("\n", " ")[:160]
            out.append(f"| {plugins[pid][1].name.replace('|', '/')} | `{pid}` | {err} |")
    print("\n".join(out))


if __name__ == "__main__":
    main()
