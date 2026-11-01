#!/usr/bin/env bash
# Встраивает переводы строк AyuGram (github.com/AyuGram/Languages, ветка l10n_main)
# в клиент как Qt-ресурс. Клиент больше не скачивает их с CDN при каждом запуске.
#
#   ./scripts/update-ayu-langs.sh            # последний коммит l10n_main
#   ./scripts/update-ayu-langs.sh <commit>   # конкретный коммит
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEST="$ROOT/client/Telegram/Resources/qrc/xogram"
REF="${1:-l10n_main}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

git -C "$TMP" init -q
git -C "$TMP" remote add origin https://github.com/AyuGram/Languages.git
git -C "$TMP" fetch -q --depth 1 --filter=blob:none origin "$REF"
git -C "$TMP" sparse-checkout set values/langs
git -C "$TMP" checkout -q FETCH_HEAD
COMMIT=$(git -C "$TMP" rev-parse HEAD)

rm -rf "$DEST/langs"
mkdir -p "$DEST/langs"
python3 -I - "$TMP/values/langs" "$DEST" "$COMMIT" <<'PY'
import json, pathlib, sys
src, dest, commit = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2]), sys.argv[3]
files = []
for shared in sorted(src.glob("*/Shared.json")):
    lang = shared.parent.name
    data = json.loads(shared.read_text(encoding="utf-8"))
    if not isinstance(data, dict) or not all(isinstance(v, str) for v in data.values()):
        sys.exit(f"{lang}: unexpected format")
    (dest / "langs" / f"{lang}.json").write_text(
        json.dumps(data, ensure_ascii=False, separators=(",", ":")), encoding="utf-8")
    files.append(lang)
qrc = ['<RCC>', '    <qresource prefix="/xogram">']
qrc += [f'        <file alias="langs/{l}.json">langs/{l}.json</file>' for l in files]
qrc += ['    </qresource>', '</RCC>', '']
(dest / "xogram_langs.qrc").write_text("\n".join(qrc), encoding="utf-8")
(dest / "langs" / "SOURCE").write_text(
    f"https://github.com/AyuGram/Languages/tree/{commit}/values/langs\n"
    "Translations of AyuGram strings by the AyuGram community (Crowdin).\n"
    "Updated by scripts/update-ayu-langs.sh.\n", encoding="utf-8")
print(f"{len(files)} languages @ {commit[:12]}")
PY
