# Сборка xogram (Arch / CachyOS)

## Один раз

1. Ключи API: <https://my.telegram.org> → *API development tools* → создать приложение
   (название `xogram`, платформа Desktop). Затем:
   ```sh
   cp .env.example .env   # и вписать XOGRAM_API_ID / XOGRAM_API_HASH
   ```
2. Зависимости:
   ```sh
   ./scripts/install-deps.sh
   ```
3. Место на диске: **~30–45 ГБ** свободно на разделе с проектом (исходники ~1.1 ГБ, build ~15–25 ГБ, ccache до 8 ГБ — он лежит в `deps/ccache`, а не в `~/.cache`).

## Сборка (на ночь)

```sh
./scripts/build.sh                 # Release, 8 потоков
JOBS=6 ./scripts/build.sh          # если система свопится
BUILD_TYPE=Debug ./scripts/build.sh
```

Что делает скрипт:
1. Скачивает tdlib на коммите, который указан в апстримном Dockerfile, и собирает
   только `tde2e` (E2E для групповых звонков) → `deps/tde2e-install`.
2. Конфигурирует клиент в `build/client` (Ninja, ccache и mold, если они установлены,
   автообновление выключено).
3. Собирает. Лог пишется в `build/build-*.log`.

Первая сборка заняла **30 минут** на 12 ядрах (`-j8`, пик RAM 12 ГБ), `build/` ≈ 6 ГБ. Повторные сборки с ccache идут быстрее
(пересобирается только изменённое).

Готовое приложение ставится в `dist/` (`dist/bin/xogram`). Оно не зависит от `build/`.

## Установка

```sh
./scripts/install-local.sh              # в ~/.local: ярлык в меню, команда xogram (без sudo)
./scripts/install-local.sh --uninstall
# или системный пакет:
cd packaging/arch && makepkg -si
```
Данные по умолчанию: `~/.local/share/xogram`.

## Освободить место после сборки

```sh
./scripts/clean.sh          # удалить build/ (~6 ГБ), ccache оставить
./scripts/clean.sh --all    # удалить и ccache — следующая сборка с нуля (~30 мин)
```
`dist/` и логи (переезжают в `dist/logs/`) не удаляются.

Тестовый профиль в отдельной папке:
```sh
xogram -workdir ~/.local/share/xogram-dev
```

## Если что-то упало

- `Could not find tde2e` → удали `deps/tde2e-install` и запусти скрипт снова.
- Ошибки про Qt / приватные заголовки Qt → проверь, что `qt6-base` обновлён
  вместе со всей системой (`sudo pacman -Syu`): tdesktop чувствителен к версии Qt.
- Компилятор убит OOM killer'ом → уменьши `JOBS`.
- Пришли лог (`build/build-*.log`, последние ~100 строк) — разберёмся.

## Ревизия апстрима

| Что | Значение |
|---|---|
| Основа | AyuGramDesktop `v7.2.9-2-g0f2a31bb42` = tdesktop 7.2.9 + AyuGram (их обновления больше не отслеживаем) |
| tdlib (tde2e) | `51743dfd01dff6179e2d8f7095729caa4e2222e9` |
