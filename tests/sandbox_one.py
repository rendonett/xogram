"""Load one plugin with the fake native module; prints a JSON result line.

Runs inside a bubblewrap sandbox (no network, no home) — see scripts/sandbox-load.py.
"""

import json
import os
import sys
import tempfile

sys.path.insert(0, "/x/python")
os.environ["XOGRAM_FAKE_DIR"] = tempfile.mkdtemp(dir="/tmp")
sys.stderr = open(os.devnull, "w")

from xogram_runtime import host, native  # noqa: E402

errors = []
native.impl.log = lambda level, tag, msg: errors.append(msg) if level == "error" else None
host.start()
host.load_plugins()
result = host.install(sys.argv[1])
plugin = result.get("plugin") or {}
settings_ok = None
if result.get("ok") and plugin.get("has_settings"):
    settings_ok = bool(host.settings_describe(plugin["id"], []))
print(json.dumps({
    "ok": bool(result.get("ok")),
    "error": result.get("error", ""),
    "id": plugin.get("id", ""),
    "settings": settings_ok,
    "log_errors": [e.splitlines()[-1][:200] for e in errors if e][:3],
}))
