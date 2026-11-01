# xogram — дорожная карта

**xogram** — десктопный Telegram-клиент для Linux на базе форка
[AyuGramDesktop](https://github.com/AyuGram/AyuGramDesktop) (он сам форк
официального [tdesktop](https://github.com/telegramdesktop/tdesktop), C++/Qt6),
с системой Python-плагинов, совместимой с плагинами
[exteraGram](https://plugins.exteragram.app/docs).

Лицензия: GPL-3.0-or-later WITH OpenSSL-exception (наследуется от tdesktop/AyuGram,
исходники xogram обязаны быть открытыми).

---

## Структура репозитория

```
xogram/
├── ROADMAP.md          ← этот файл
├── README.md
├── docs/
│   ├── building.md     как собрать (ночная сборка)
│   └── platforms.md    niri / KDE / Windows
├── scripts/
│   ├── install-deps.sh зависимости из pacman
│   └── build.sh        tde2e + конфигурация + сборка клиента
├── client/             форк AyuGramDesktop (отдельный git-репозиторий, ветка xogram)
├── tests/              тесты Python-рантайма и тестовые плагины
├── corpus/             плагины exteraGram из открытых репозиториев (только для анализа, в .gitignore)
├── plugins/            (этап 7) портированные/родные плагины xogram
└── deps/, build/       артефакты сборки (в .gitignore)
```

Принцип: **все наши изменения в C++ держим максимально изолированно** —
в `client/Telegram/SourceFiles/xogram/` (по аналогии с тем, как AyuGram держит
свои в `ayu/`), а в чужих файлах оставляем только короткие точки вызова
(`// xogram:` комментарии). Тогда мерджи апстрима AyuGram будут безболезненными.

---

## Этап 0 — Подготовка ✅

- [x] Рабочая папка, git, `.gitignore`
- [x] Клон AyuGramDesktop с сабмодулями в `client/`
- [x] Скрипты зависимостей и сборки, документация
- [ ] **Ты:** получить свои `api_id` / `api_hash` на <https://my.telegram.org> → *API development tools*,
      положить в `.env` (см. `docs/building.md`)
- [ ] **Ты:** освободить место (нужно ~35–45 ГБ: исходники + build + ccache)

## Этап 1 — Первая сборка «как есть» ✅

- [x] `scripts/install-deps.sh`
- [x] `scripts/build.sh` — первая сборка 30.10.2026, 30 мин
- [x] Запуск, логин тестовым аккаунтом на niri: окно, трей, уведомления работают
- [x] Ревизия апстрима зафиксирована в `docs/building.md`
- [ ] (по возможности) KDE, звонки, демонстрация экрана

## Этап 2 — Ребрендинг в xogram ✅

- [x] Ветка `xogram` в `client/`, remote `upstream` → AyuGram
- [x] Бинарь `xogram`, app-id `org.xogram.desktop`, `.desktop`/D-Bus/metainfo, иконка xo
      (иконка AyuGram оставлена как альтернативная в выборе иконок)
- [x] Отдельная папка данных `~/.local/share/xogram`
- [x] «О программе»: xogram + ссылка «Based on AyuGram Desktop»; строки интерфейса,
      где фигурирует название приложения (модуль `xogram/xogram_branding.*`)
- [x] Автообновление выключено, кнопка канала AyuGram убрана из «О программе»
- [x] `scripts/install-local.sh` — установка в `~/.local` без sudo (ярлык в меню, иконки, D-Bus)
- [x] `packaging/arch/PKGBUILD` — системный пакет из уже собранного дерева (`makepkg -si`)

## Этап 3 — Встроенный Python и загрузчик плагинов ✅

- [x] CPython 3.14 через `pybind11::embed`, GIL отпускается после старта (фоновые потоки плагинов работают)
- [x] Python-часть: `client/Telegram/SourceFiles/xogram/python/` (ставится в `share/xogram/python`,
      dev-сборка берёт её прямо из исходников)
- [x] Загрузчик: метаданные через AST, изоляция ошибок (исключение → лог, плагин помечается как упавший),
      `__requirements__` через pip в `xogram/site-packages`
- [x] Данные в `<папка данных>/xogram/{plugins,settings}`, состояние вкл/выкл в `plugins.json`
- [x] UI: Настройки → xogram → **Plugins** (список, вкл/выкл, настройки, удаление, установка из файла),
      кнопка «Install» при открытии `.plugin` в чате

## Этап 4 — Родной API xogram (C++ → Python) ✅ (основа)

- [x] Модуль `_xogram`: лог, пути, главный поток, `send_request`, `send_text`, аккаунты, пиры,
      тосты, диалоги, буфер обмена, пункты меню
- [x] Хуки в `MTP::Instance::sendRequest` / `processCallback`, `Api::Updates::applyUpdates`,
      `ApiWrap::sendMessage`; C++ зовёт Python только для подписанных конструкторов
- [x] TL-кодек на Python из `api.tl` (все типы, Java-имена, flags как в TLRPC)
- [x] Проверено на живом клиенте: pre/post-хуки на реальных запросах и ответах сервера
- [x] Отправка медиа (`send_photo/document/video/audio`, `send_message` с путём)
- [x] Пункты `DRAWER_MENU` / `MAIN_MENU` + кнопка «Plugins» в боковом меню
- [x] Хуки на `updates.getDifference` / `getChannelDifference`

## Этап 5 — Слой совместимости exteraGram ✅ (основа)

- [x] `base_plugin`, `client_utils`, `android_utils`, `hook_utils`, `file_utils`, `markdown_utils`,
      `extera_utils.text_formatting`, `ui.settings`, `ui.bulletin`, `ui.alert`, `org.telegram.tgnet.TLRPC`,
      `org.telegram.messenger` (MessageObject и др.), `java.*`
- [x] Android/Java-импорты подменяются заглушками → плагин грузится, ошибка только при использовании
- [x] Тесты рантайма: `python3 -I tests/test_runtime.py`
- [x] Формат Elyx (`.elyx`/`.eaf`), установка по клику в чате с подтверждением
- [x] `PluginsController`, `ui.dialogs`, `extera_utils.classes` и др. — все импорты из корпуса разрешаются
- [ ] Остальные контроллеры (`get_contacts_controller` и т.д.) по мере надобности

## Этап 6 — Корпус плагинов и отчёт о совместимости ✅ (первая версия)

- [x] Корпус из 5 открытых репозиториев в `corpus/` (388 уникальных плагинов)
- [x] `scripts/compat-scan.py` → `docs/compat.md`: уровень 1 — 20 (5%), уровень 2 — 163 (42%),
      уровень 3 (Xposed) — 205 (52%)
- [ ] Ручная проверка популярных плагинов уровня 1–2 в клиенте (на тестовом аккаунте)
- [ ] `scripts/sandbox-load.py` — загрузка всего корпуса в bubblewrap (исполняет чужой код, запускать вручную)

## Этап 7 — Портирование плагинов уровня 3

Анализ корпуса: Xposed-плагины перехватывают в основном Android UI (`createView`, `onDraw`,
`Theme`, `ChatActivity`, `ChatMessageCell`), а не логику клиента — универсальной эмуляции
не будет, порт делается вручную. Для этого в клиенте есть: просмотр лога плагина,
кнопка Reload и режим «перезагружать плагины при изменении файлов» (окно Plugins).

- [ ] Для частых Xposed-целей добавить десктопные аналоги в родной API
      (например: «перед отрисовкой сообщения», «кнопки в шапке чата», «поле ввода»)
- [ ] Переписать популярные плагины в `plugins/` под xogram (с уважением к
      лицензиям и авторам оригиналов)
- [ ] Возможно — «манифест совместимости», чтобы один плагин мог работать и в
      exteraGram, и в xogram (`if XOGRAM: ... else: ...`)

## Этап 8 — «Круче AyuGram»

Идеи, приоритеты решим позже:
- [x] Каталог плагинов внутри клиента (Plugins → Plugin catalog): источники — Telegram-тема
      t.me/c/4403807312/2 (только файлы админов) и `index.json` приватного репозитория
      `xogram-plugins` (с токеном); установка/обновление через обычное подтверждение
- [ ] Каталог: загрузки от обычных участников (модерация/одобрение), кнопка «Опубликовать» для админов,
      git-источник по умолчанию, когда репозиторий откроем
- [x] Hot reload плагинов при изменении файлов (Plugins → «Reload plugins when files change»)
- [x] Python-консоль в окне Plugins
- [x] Просмотр лога каждого плагина, кнопка Reload
- [x] Расширение API: `on_incoming_message_hook` (+ пример `plugins/anti_spoiler.plugin`)
- [ ] Свои фичи поверх AyuGram (обсуждаем отдельно)
- [x] Заметки (встроенный модуль, docs/notes.md): этап 1 — панель, дерево, вкладки, Markdown, темы
- [x] Заметки: отправка в Избранное/чаты/каналы, в т. ч. отложенная (Markdown → форматирование Telegram)
- [x] Заметки: напоминания (⏰ в строке, системные уведомления, копия отложенным сообщением в Избранное)
- [x] Заметки: картинки в тексте, вставка/перетаскивание, рисунки и стикеры (редактор Telegram), отправка с фото
- [ ] Заметки: [[ссылки]], поиск, теги, обратные ссылки

## Этап 9 — Дистрибуция

- [ ] AUR-пакет `xogram-git` / `xogram`
- [ ] CI (GitHub Actions): сборка на каждый push, кэш
- [ ] (позже) Windows-сборка — см. `docs/platforms.md`

---

## Обновления: свой путь

С 30.10.2026 xogram **не отслеживает** релизы AyuGram и exteraGram. Совместимость с
API плагинов exteraGram остаётся (это интерфейс, который мы эмулируем), но их обновлений не ждём.
Когда выходит официальный Telegram Desktop и он нам нужен, переносим его сами:

```sh
./scripts/port-tdesktop.sh           # на какой версии мы и насколько отстаём
./scripts/port-tdesktop.sh v7.3.4    # перенос в отдельную ветку port-v7.3.4
```

Состояние на 30.10.2026: xogram основан на tdesktop **7.2.9**, официальная последняя **7.3.4**
(1614 коммитов). Пробное слияние: 68 конфликтных файлов (≈20 служебных: `.github`, `.agents`,
ресурсы Windows/macOS; остальное — места, где AyuGram правил tdesktop). Для 7.3.x также
появилась новая зависимость сборки — `wallet-engine` (Rust).

- [ ] Перенос tdesktop 7.3.x (когда понадобится)
- [x] Свой Telegram-канал [@xogramo](https://t.me/xogramo), ссылка в настройках xogram
- [x] Не ходить на серверы AyuGram за бейджами (`RCManager` отключён, 01.11.2026); свои бейджи — позже

## Риски и правила

- Telegram может ограничить аккаунт за нестандартное поведение клиента —
  разработку и эксперименты с хуками запросов вести на **втором аккаунте**.
- Использовать свой `api_id`, не официальный от Telegram Desktop/AyuGram.
- Плагины — произвольный код с полным доступом к аккаунту. Ставить только доверенные.
- API exteraGram меняется (SDK-версии), слой совместимости надо версионировать
  и сверять с актуальной документацией.
