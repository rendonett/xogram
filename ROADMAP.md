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
├── compat/             (этап 5) Python-пакет совместимости с exteraGram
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

## Этап 1 — Первая сборка «как есть»

Цель: убедиться, что неизменённый AyuGram собирается и работает на твоей системе.

- [ ] `scripts/install-deps.sh`
- [ ] `scripts/build.sh` (ночью, ~1–3 часа на 12 ядрах в первый раз)
- [ ] Запуск, логин **тестовым аккаунтом**, проверка на niri и KDE
      (Wayland, трей, уведомления, звонки, демонстрация экрана)
- [ ] Зафиксировать рабочую ревизию апстрима (тег) в `docs/building.md`

## Этап 2 — Ребрендинг в xogram

- [ ] Ветка `xogram` в `client/`, remote `upstream` → AyuGram
- [ ] Имя бинаря, `.desktop`, app-id (`org.xogram.desktop` или подобное), иконки
- [ ] **Отдельная папка данных** (`~/.local/share/xogram`), чтобы не конфликтовать
      с установленным Telegram/AyuGram
- [ ] Окно «О программе», версия `xogram X.Y (based on AyuGram A.B / tdesktop C.D)`
- [ ] Отключить автообновление AyuGram (`DESKTOP_APP_DISABLE_AUTOUPDATE`), убрать
      их ссылки/каналы где нужно
- [ ] `PKGBUILD` (`xogram-git`) для локальной установки через `makepkg -si`

## Этап 3 — Встроенный Python и загрузчик плагинов

- [ ] CMake-опция `XOGRAM_PLUGINS` (ON по умолчанию), линковка с системным
      CPython через `pybind11::embed`
- [ ] Модуль `Telegram/SourceFiles/xogram/plugins/`:
  - инициализация интерпретатора при старте, корректное завершение
  - модель потоков: Python не блокирует UI-поток Qt; хуки, которые должны
    отвечать синхронно (отправка сообщения, запросы), — с таймаутом и логом
    «медленный плагин»
  - изоляция ошибок: исключение в плагине → лог + отключение плагина, а не краш
- [ ] Папка плагинов `~/.local/share/xogram/plugins/`, у каждого плагина свои
      настройки (JSON) и свой `site-packages` для `__requirements__` (pip)
- [ ] Парсинг метаданных **через AST без исполнения** (как в exteraGram):
      `__id__`, `__name__`, `__description__`, `__author__`, `__version__`,
      `__icon__`, `__app_version__`, `__sdk_version__`, `__requirements__`, `__min_version__`
- [ ] UI: Настройки → Плагины (список, вкл/выкл, установка из файла / drag&drop
      `.plugin` в чат-окно, удаление, просмотр лога, экран настроек плагина)
- [ ] Предупреждение при установке: плагин — это произвольный код

## Этап 4 — Родной API xogram (C++ → Python)

Модуль `xogram` (pybind11), на котором потом строится совместимость.
Точки перехвата в коде tdesktop:

| Событие | Где в tdesktop (ориентир) |
|---|---|
| Исходящий MTProto-запрос (pre) | `MTP::Instance` / `MTP::Sender` / `Main::Session::api().request` |
| Ответ / ошибка (post) | обработчики `done`/`fail` там же |
| Апдейты (одиночные и контейнеры) | `Api::Updates::feedUpdates` / `applyUpdates` |
| Отправка сообщения | `Api::SendText` / `ApiWrap::sendMessage` |
| Пункты меню | контекстное меню сообщения, главное (боковое) меню, меню чата (⋮), профиль |
| UI-примитивы | `Ui::Toast`, `Ui::BoxContent` (диалоги), страницы настроек |

- [ ] Сериализация TL-объектов ⇄ Python: **генерация из схемы** `api.tl`
      (она есть в `client/Telegram/SourceFiles/mtproto/scheme/`), чтобы не писать
      обёртки руками и автоматически подхватывать новые слои API
- [ ] Мультиаккаунт: каждый хук получает индекс аккаунта
- [ ] Хуки: `pre_request`, `post_request`, `on_update`, `on_updates`, `on_send_message`,
      стратегии `DEFAULT / CANCEL / MODIFY / MODIFY_FINAL`, приоритеты
- [ ] `send_request`, отправка текста/фото/файлов, редактирование сообщений
- [ ] Настройки плагина: декларативное описание → Qt-виджеты
- [ ] Пункты меню с контекстом (`account`, `dialog_id`, `message`, `user`, `chat`…)

## Этап 5 — Слой совместимости exteraGram (`compat/`)

Python-пакет, который подкладывается в `sys.path` плагина и имитирует модули
exteraGram SDK (ориентир — SDK 1.4.x, Python 3.11 на Android; у нас системный Python 3.14,
это тоже нужно учитывать):

| Модуль exteraGram | Что делаем |
|---|---|
| `base_plugin` | `BasePlugin`, `HookResult`, `HookStrategy`, `MenuItemData`, `MenuItemType`, `AppEvent`, `get/set_setting`, `self.logger` → наш API |
| `client_utils` | `send_request`, `send_text/photo/document/video/audio`, `send_message`, `edit_message`, `run_on_queue`, `get_*_controller` (частично, прокси-объекты) |
| `ui.settings` | `Header`, `Switch`, `Input`, `Selector`, `Text`, `Divider`… → Qt |
| `ui.bulletin` (`BulletinHelper`) | → тосты tdesktop |
| `ui.alert` (`AlertDialogBuilder`) | → `Ui::BoxContent` |
| `android_utils` | `run_on_ui_thread`, `log`, буфер обмена; `OnClickListener` и т.п. — заглушки |
| `file_utils` | директории плагина → XDG-пути |
| `extera_utils.*` | форматирование текста, метаданные |
| `org.telegram.tgnet.TLRPC` | `TLRPC.TL_*` с **Java-именами** классов и полей поверх наших TL-объектов (кодоген) |
| `java.util.*` (`ArrayList` и др.) | минимальные Python-эмуляции |
| `hook_utils`, `xposed`-хуки | **не поддерживаются** → понятная ошибка «плагин требует портирования» |

- [ ] Эмуляция `SendMessagesHelper.SendMessageParams` для `on_send_message_hook`
- [ ] Совместимые имена хуков запросов (`"TL_messages_sendMessage"` и т.п.)
- [ ] Поддержка формата **Elyx** (`.elyx` / `.eaf` — zip с `refmap.yml`, `main.py`,
      `metainfo.yml`, `assets/`, `strings/`) — после классических `.plugin`

## Этап 6 — Корпус плагинов и отчёт о совместимости

- [ ] Собрать популярные плагины exteraGram (каналы/каталоги плагинов) в `compat/corpus/`
      (только для тестов, с указанием авторов/лицензий)
- [ ] Статический анализатор `scripts/compat-scan.py`: по импортам и вызовам
      (`find_class`, `hook_method`, `org.telegram.ui.*`, `android.*`) определяет уровень:
  1. высокоуровневые хуки — должно работать как есть
  2. Java-объекты TLRPC / контроллеры — работает через эмуляцию
  3. Xposed/Android UI — требует портирования
- [ ] Таблица `docs/compat.md`: плагин → уровень → статус

## Этап 7 — Портирование плагинов уровня 3

- [ ] Для частых Xposed-целей добавить десктопные аналоги в родной API
      (например: «перед отрисовкой сообщения», «кнопки в шапке чата», «поле ввода»)
- [ ] Переписать популярные плагины в `plugins/` под xogram (с уважением к
      лицензиям и авторам оригиналов)
- [ ] Возможно — «манифест совместимости», чтобы один плагин мог работать и в
      exteraGram, и в xogram (`if XOGRAM: ... else: ...`)

## Этап 8 — «Круче AyuGram»

Идеи, приоритеты решим позже:
- [ ] Каталог плагинов внутри клиента (установка/обновление в один клик)
- [ ] Dev-сервер с hot reload плагинов (аналог exteraGram dev-server)
- [ ] Консоль/REPL плагинов для отладки
- [ ] Свои фичи поверх AyuGram (обсуждаем отдельно)

## Этап 9 — Дистрибуция

- [ ] AUR-пакет `xogram-git` / `xogram`
- [ ] CI (GitHub Actions): сборка на каждый push, кэш
- [ ] (позже) Windows-сборка — см. `docs/platforms.md`

---

## Поддержка апстрима

```sh
cd client
git fetch upstream
git merge upstream/dev        # или rebase на новый тег AyuGram
git submodule update --init --recursive
```
Мерджить регулярно (раз в релиз AyuGram), иначе конфликты копятся.

## Риски и правила

- Telegram может ограничить аккаунт за нестандартное поведение клиента —
  разработку и эксперименты с хуками запросов вести на **втором аккаунте**.
- Использовать свой `api_id`, не официальный от Telegram Desktop/AyuGram.
- Плагины — произвольный код с полным доступом к аккаунту. Ставить только доверенные.
- API exteraGram меняется (SDK-версии), слой совместимости надо версионировать
  и сверять с актуальной документацией.
