#!/usr/bin/env bash
# Подтягивает свежий AyuGram (upstream/dev) в ветку xogram.
#
#   ./scripts/update-upstream.sh          # merge upstream/dev
#   ./scripts/update-upstream.sh v7.3.0   # merge конкретного тега
#
# При конфликтах скрипт останавливается и печатает список файлов;
# наши изменения в чужих файлах помечены коротко, ищи "Xogram::" / "xogram".
set -euo pipefail

CLIENT="$(cd "$(dirname "$0")/.." && pwd)/client"
TARGET="${1:-upstream/dev}"
cd "$CLIENT"

if [[ -n "$(git status --porcelain --untracked-files=no)" ]]; then
  echo "В client/ есть незакоммиченные изменения — сначала закоммить их."
  exit 1
fi
[[ "$(git branch --show-current)" == xogram ]] || git switch xogram

git fetch --tags upstream
new=$(git rev-list --count "xogram..$TARGET")
if (( new == 0 )); then
  echo "Новых коммитов в $TARGET нет."
  exit 0
fi
echo "== $new новых коммитов в $TARGET:"
git log --oneline "xogram..$TARGET" | head -30

if ! git merge --no-edit "$TARGET"; then
  echo
  echo "== Конфликты:"
  git diff --name-only --diff-filter=U
  echo "Разреши, затем: git add -A && git commit; или откати: git merge --abort"
  exit 1
fi
git submodule sync --recursive
git submodule update --init --recursive --jobs 8
echo "== Готово. Дальше: ./scripts/build.sh"
