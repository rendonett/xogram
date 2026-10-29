#!/usr/bin/env bash
# Освобождает место после сборки. Готовое приложение в dist/ не трогается.
#
#   ./scripts/clean.sh          # удалить build/ и исходники tdlib, ccache оставить
#   ./scripts/clean.sh --all    # плюс ccache и tde2e (следующая сборка — с нуля)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"

targets=("$ROOT/build/client" "$ROOT/deps/td")
[[ "${1:-}" == --all ]] && targets+=("$ROOT/deps/ccache" "$ROOT/deps/tde2e-install")

# логи сборки сохраняем
if compgen -G "$ROOT/build/*.log" >/dev/null; then
  mkdir -p "$ROOT/dist/logs"
  mv "$ROOT"/build/*.log "$ROOT/dist/logs/"
fi

for t in "${targets[@]}"; do
  [[ -e "$t" ]] || continue
  echo "rm $(du -sh "$t" | cut -f1)	$t"
  rm -rf "$t"
done
rmdir "$ROOT/build" 2>/dev/null || true

df -h "$ROOT" | tail -1
