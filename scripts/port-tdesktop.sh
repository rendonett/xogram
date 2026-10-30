#!/usr/bin/env bash
# Перенос официального Telegram Desktop в xogram (AyuGram/exteraGram не отслеживаем).
#
#   ./scripts/port-tdesktop.sh            # показать, насколько отстаём
#   ./scripts/port-tdesktop.sh v7.3.4     # начать перенос тега в ветку port-v7.3.4
#
# Перенос идёт в отдельной ветке: xogram остаётся рабочей, пока конфликты не разрешены.
# Официальные теги лежат как tdesktop/vX.Y.Z (у AyuGram теги с теми же именами).
set -euo pipefail

CLIENT="$(cd "$(dirname "$0")/.." && pwd)/client"
cd "$CLIENT"

if ! git remote get-url tdesktop >/dev/null 2>&1; then
  git remote add tdesktop https://github.com/telegramdesktop/tdesktop.git
  git config --replace-all remote.tdesktop.fetch '+refs/heads/dev:refs/remotes/tdesktop/dev'
  git config --add remote.tdesktop.fetch '+refs/tags/*:refs/tags/tdesktop/*'
  git config remote.tdesktop.tagOpt --no-tags
fi
git fetch -q tdesktop

base=""
for t in $(git tag -l 'tdesktop/v*' --sort=-v:refname | grep -vE 'beta|alpha'); do
  if git merge-base --is-ancestor "$t" xogram; then base=$t; break; fi
done
latest=$(git tag -l 'tdesktop/v*' --sort=-v:refname | grep -vE 'beta|alpha' | sed -n 1p)
echo "== xogram основан на ${base#tdesktop/}, последняя официальная версия ${latest#tdesktop/}"

TAG="${1:-}"
if [[ -z "$TAG" ]]; then
  echo "== коммитов до ${latest#tdesktop/}: $(git rev-list --count "xogram..$latest")"
  exit 0
fi

if [[ -n "$(git status --porcelain --untracked-files=no)" ]]; then
  echo "В client/ есть незакоммиченные изменения — сначала закоммить их."
  exit 1
fi
BRANCH="port-$TAG"
git switch -c "$BRANCH" xogram
if git merge --no-edit "tdesktop/$TAG"; then
  echo "== Слилось без конфликтов. Проверь сборку: ./scripts/build.sh"
else
  echo
  echo "== Конфликты ($(git diff --name-only --diff-filter=U | wc -l)):"
  git diff --name-only --diff-filter=U
  echo
  echo "Разреши их в ветке $BRANCH, затем: git add -A && git commit"
  echo "Отказаться: git merge --abort && git switch xogram && git branch -D $BRANCH"
fi
git submodule sync --recursive >/dev/null
echo "Сабмодули: git submodule update --init --recursive (после разрешения конфликтов)"
