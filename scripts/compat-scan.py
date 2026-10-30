#!/usr/bin/env python3
"""Static compatibility report for exteraGram plugins (code is never executed).

    python3 -I scripts/compat-scan.py corpus/ > docs/compat.md
"""

from __future__ import annotations

import ast
import collections
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "client/Telegram/SourceFiles/xogram/python"))

from xogram_runtime.plugins import PluginError, parse_metadata  # noqa: E402

XPOSED = {"hook_method", "hook_all_methods", "hook_all_constructors", "MethodHook",
          "MethodReplacement"}
JAVA_INTEROP = {"find_class", "dynamic_proxy", "static_proxy", "jclass"}
ANDROID_PREFIXES = ("android", "androidx", "org.telegram.ui", "dalvik", "com.exteragram",
                    "org.telegram.messenger.R")
UNSUPPORTED_CALLS = {"send_photo", "send_document", "send_video", "send_audio",
                     "get_contacts_controller", "get_media_data_controller",
                     "get_connections_manager", "get_messages_storage",
                     "get_send_messages_helper", "get_file_loader", "get_notification_center",
                     "get_media_controller", "get_download_controller", "SimpleSettingFactory",
                     "Custom", "FilesController"}
HOOKS = {"add_on_send_message_hook", "add_hook", "add_menu_item", "create_settings",
         "pre_request_hook", "post_request_hook", "on_update_hook", "on_updates_hook"}


def analyze(source: str):
    tree = ast.parse(source)
    names, imports = set(), set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Name):
            names.add(node.id)
        elif isinstance(node, ast.Attribute):
            names.add(node.attr)
        elif isinstance(node, ast.FunctionDef):
            names.add(node.name)
        elif isinstance(node, ast.ImportFrom) and node.module:
            imports.add(node.module)
            names.update(a.name for a in node.names)
        elif isinstance(node, ast.Import):
            imports.update(a.name for a in node.names)
    xposed = sorted(names & XPOSED)
    android = sorted({m for m in imports if m.startswith(ANDROID_PREFIXES)} | (names & JAVA_INTEROP))
    unsupported = sorted(names & UNSUPPORTED_CALLS)
    hooks = sorted(names & HOOKS)
    if xposed:
        level = 3
    elif android or unsupported:
        level = 2
    else:
        level = 1
    return level, xposed, android, unsupported, hooks


def main(corpus: str):
    plugins = {}
    for path in sorted(pathlib.Path(corpus).rglob("*.plugin")):
        try:
            source = path.read_text(encoding="utf-8")
            info = parse_metadata(source, str(path))
        except (OSError, UnicodeDecodeError, PluginError):
            continue
        key = info.id
        prev = plugins.get(key)
        if prev and _version(prev[0].version) >= _version(info.version):
            continue
        try:
            plugins[key] = (info, analyze(source))
        except SyntaxError:
            continue

    by_level = collections.Counter(a[0] for _, a in plugins.values())
    total = len(plugins)
    out = ["# Совместимость плагинов exteraGram", "",
           f"Проанализировано уникальных плагинов: **{total}** (статически, код не запускался).", "",
           "| Уровень | Что значит | Плагинов |", "|---|---|---|",
           f"| 1 | Только хуки/настройки/сообщения — должны работать как есть | {by_level[1]} ({_pct(by_level[1], total)}) |",
           f"| 2 | Загружаются, но часть функций использует Android UI или ещё не реализованное API | {by_level[2]} ({_pct(by_level[2], total)}) |",
           f"| 3 | Основаны на Xposed-хуках Java-методов — нужен порт | {by_level[3]} ({_pct(by_level[3], total)}) |",
           "", "## Подробно", "",
           "| Плагин | id | Ур. | Хуки | Android/Java | Не реализовано |", "|---|---|---|---|---|---|"]
    for info, (level, xposed, android, unsupported, hooks) in sorted(
            plugins.values(), key=lambda x: (x[1][0], x[0].name.lower())):
        out.append("| {} | `{}` | {} | {} | {} | {} |".format(
            _cell(info.name), info.id, level, ", ".join(hooks) or "—",
            _cell(", ".join(xposed + android)[:120]) or "—",
            ", ".join(unsupported) or "—"))
    print("\n".join(out))


def _version(v: str):
    return tuple(int(x) for x in re.findall(r"\d+", v or "0")[:4])


def _pct(n, total):
    return f"{100 * n // max(total, 1)}%"


def _cell(text: str) -> str:
    return text.replace("|", "\\|").replace("\n", " ")


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else str(ROOT / "corpus"))
