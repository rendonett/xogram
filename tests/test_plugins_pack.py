"""End-to-end verification suite for all xogram bundled plugins.

Run with: python3 -I tests/test_plugins_pack.py
Loads every `.plugin` in `plugins/`, validates metadata, `create_settings()`,
representative send/incoming/menu/notes/studio hooks, and clean unload.
"""

import glob
import os
import shutil
import sys
import tempfile
import traceback

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, ".."))
PLUGINS_SRC = os.path.join(ROOT, "plugins")
sys.path.insert(0, os.path.join(ROOT, "client", "Telegram", "SourceFiles", "xogram", "python"))

TMP_DIR = tempfile.mkdtemp(prefix="xogram-plugins-pack-")
os.environ["XOGRAM_FAKE_DIR"] = TMP_DIR

from xogram_runtime import host, native, schema, tl  # noqa: E402


def main():
    try:
        fake = native.impl
        plugins_dir = fake.paths()["plugins"]
        os.makedirs(plugins_dir, exist_ok=True)
        notes_dir = os.path.join(TMP_DIR, "notes")
        os.makedirs(notes_dir, exist_ok=True)
        notes_state_data = {
            "path": "Test.md",
            "title": "Test",
            "text": "# Heading 1\n\n- [x] Done task\n- [ ] Open task\n\n| a | bb |\n| --- | --- |\n| 1 | 222 |\n\nVisit https://example.com and [[OtherNote]].\n",
            "selection": "",
            "folder": notes_dir,
        }
        fake.notes = notes_state_data

        def _notes_state():
            return dict(notes_state_data)

        def _notes_edit(op, text):
            if op == "set_text":
                notes_state_data["text"] = text
            elif op in ("insert", "replace_selection"):
                notes_state_data["text"] += "\n" + text
            return True

        def _notes_open(path):
            notes_state_data["path"] = path
            return True

        fake.notes_state = _notes_state
        fake.notes_edit = _notes_edit
        fake.notes_open = _notes_open

        assert host.start(), "runtime start failed"
        host.load_plugins()

        plugin_files = sorted(glob.glob(os.path.join(PLUGINS_SRC, "*.plugin")))
        print(f"Found {len(plugin_files)} plugin files in {PLUGINS_SRC}")
        assert len(plugin_files) >= 100, f"Expected >= 100 plugins, found {len(plugin_files)}"

        errors = []
        seen_ids = set()
        loaded_ids = []

        for path in plugin_files:
            name = os.path.basename(path)
            r = host.install(path)
            if not r.get("ok"):
                errors.append(f"{name}: install failed: {r}")
                continue
            p = r["plugin"]
            pid = p["id"]
            if pid in seen_ids:
                errors.append(f"{name}: duplicate __id__ {pid!r}")
                continue
            seen_ids.add(pid)
            if not p.get("loaded"):
                errors.append(f"{name} ({pid}): not loaded: {p.get('error')}")
                continue
            loaded_ids.append(pid)

            # Validate create_settings() & settings_describe()
            try:
                desc = host.settings_describe(pid, [])
                assert isinstance(desc, list), f"settings_describe returned {type(desc)}"
            except Exception:
                errors.append(f"{name} ({pid}): settings_describe crashed:\n{traceback.format_exc()}")

        # Exercise representative hooks across loaded plugins
        # 1) Plain message should pass through without crashing any plugin
        plain = host.send_message(0, {"peer": 100, "message": "Hello world", "entities": b"", "silent": False})
        assert plain is None or isinstance(plain, dict), plain

        # 2) Representative command checks (spot-checking key plugins)
        checks = [
            (".calc 2*(3+4)", "14"),
            (".fix ghbdtn", "привет"),
            (".roman 2026", "MMXXVI"),
            (".base 255", "0xff"),
            (".chmod 755", "rwxr-xr-x"),
            (".cidr 192.168.1.0/24", "192.168.1.255"),
            (".b64 hello", "aGVsbG8="),
            (".rev abcdef", "fedcba"),
            (".upper hello", "HELLO"),
            (".conv 100 cm m", "1"),
            (".http 404", "Not Found"),
            (".nato AB", "Alfa"),
        ]
        for cmd, expected_sub in checks:
            out = host.send_message(0, {"peer": 101, "message": cmd, "entities": b"", "silent": False})
            if not isinstance(out, dict) or expected_sub.lower() not in out.get("message", "").lower():
                errors.append(f"Command {cmd!r} expected substring {expected_sub!r}, got {out!r}")

        # 3) Test incoming message hook path doesn't crash any plugin
        TL = schema().by_name
        short = TL["TL_updateShortMessage"](
            id=42, user_id=77, message="Normal incoming test message with https://example.com/?utm_source=x&a=1",
            pts=1, pts_count=1, date=1700000000,
        ).serialize()
        res = host.updates(0, short)
        assert res is None or res is False or isinstance(res, (bytes, bytearray)), type(res)

        # 4) Test every STUDIO_FILTER menu item on a 16x16 RGBA synthetic image
        studio_in = os.path.join(TMP_DIR, "studio_in.rgba")
        studio_out = os.path.join(TMP_DIR, "studio_out.rgba")
        w, h = 16, 16
        raw = bytearray(w * h * 4)
        for y in range(h):
            for x in range(w):
                idx = (y * w + x) * 4
                raw[idx] = (x * 16) % 256
                raw[idx + 1] = (y * 16) % 256
                raw[idx + 2] = 128
                raw[idx + 3] = 255
        with open(studio_in, "wb") as f:
            f.write(raw)

        studio_tested = 0
        notes_tested = 0
        msg_menu_tested = 0

        for item_id, entry in list(host.manager.menu_items.items()):
            mtype = entry["data"].menu_type.value
            pid = entry["plugin"]
            if mtype == "STUDIO_FILTER":
                if os.path.exists(studio_out):
                    os.remove(studio_out)
                try:
                    entry["data"].on_click({
                        "width": w,
                        "height": h,
                        "input": studio_in,
                        "output": studio_out,
                    })
                    if not os.path.exists(studio_out):
                        errors.append(f"STUDIO_FILTER {pid} ({item_id}): did not write output")
                    else:
                        with open(studio_out, "rb") as f:
                            out_bytes = f.read()
                        if len(out_bytes) != len(raw):
                            errors.append(f"STUDIO_FILTER {pid}: output size {len(out_bytes)} != {len(raw)}")
                    studio_tested += 1
                except Exception:
                    errors.append(f"STUDIO_FILTER {pid}: crashed:\n{traceback.format_exc()}")
            elif mtype == "NOTES_MENU":
                try:
                    entry["data"].on_click(dict(fake.notes))
                    notes_tested += 1
                except Exception:
                    errors.append(f"NOTES_MENU {pid}: crashed:\n{traceback.format_exc()}")
            elif mtype == "MESSAGE_CONTEXT_MENU":
                try:
                    host.menu_click(item_id, {
                        "account": 0,
                        "peer_id": 100,
                        "message": {
                            "id": 1,
                            "peer_id": 100,
                            "text": "Sample message https://example.com aGVsbG8= hello world",
                            "date": 1700000000,
                        },
                    })
                    msg_menu_tested += 1
                except Exception:
                    errors.append(f"MESSAGE_CONTEXT_MENU {pid}: crashed:\n{traceback.format_exc()}")

        # 5) Unload all plugins cleanly
        for pid in loaded_ids:
            try:
                host.set_enabled(pid, False)
            except Exception:
                errors.append(f"unload {pid}: crashed:\n{traceback.format_exc()}")

        print(
            f"Tested: {len(loaded_ids)}/{len(plugin_files)} loaded, "
            f"{studio_tested} studio filters, {notes_tested} notes menus, "
            f"{msg_menu_tested} message menus"
        )
        if errors:
            print(f"FAILURES ({len(errors)}):")
            for err in errors:
                print(" -", err)
            sys.exit(1)
        print("ALL PLUGINS PACK TESTS PASSED!")
    finally:
        shutil.rmtree(TMP_DIR, ignore_errors=True)


if __name__ == "__main__":
    main()
