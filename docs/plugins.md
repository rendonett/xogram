# Плагины в xogram

xogram запускает плагины exteraGram (`.plugin`, Python) через встроенный CPython
(системный Python, сейчас 3.14). Слой совместимости имитирует модули exteraGram SDK
(ориентир — SDK 1.4.5), поэтому многие плагины ставятся как есть.

## Как поставить

- Нажми на `.plugin` / `.elyx` / `.eaf`-файл в любом чате → «Install».
- Или: боковое меню → **Plugins** (или Настройки → xogram → Plugins) → «Install from file».
- Файлы лежат в `<папка данных>/xogram/plugins/`, настройки плагинов — в
  `<папка данных>/xogram/settings/<id>.json`, `__requirements__` ставятся через pip
  в `<папка данных>/xogram/site-packages/`.

Плагин — это произвольный код с полным доступом к аккаунту. Ставь только то, чему доверяешь.

## Что поддерживается

| exteraGram API | Статус |
|---|---|
| Метаданные `__id__`, `__name__`, `__description__`, `__author__`, `__version__`, `__requirements__`… (читаются через AST) | ✅ |
| `BasePlugin`: `on_plugin_load/unload`, `on_app_event`, `get/set_setting`, `export/import_settings`, `self.logger`, `self.client()` | ✅ |
| `add_hook` + `pre_request_hook` / `post_request_hook` (любые TL-методы) | ✅ |
| `on_update_hook` / `on_updates_hook` (`TL_updates`, `TL_updatesCombined`, `TL_updateShort`; `updateShortMessage` приходит как `TL_updateNewMessage`; сообщения и апдейты из `getDifference` / `getChannelDifference` тоже) | ✅ |
| `add_on_send_message_hook` / `on_send_message_hook` (текстовые сообщения: `message`, `entities`, `notify`, `scheduleDate`, `replyToMsg`) | ✅ |
| `HookStrategy.DEFAULT / CANCEL / MODIFY / MODIFY_FINAL`, приоритеты | ✅ |
| `org.telegram.tgnet.TLRPC.*` — все конструкторы/методы из `api.tl` клиента, Java-имена классов и полей, `ArrayList` | ✅ |
| Плагины загружаются после старта аккаунтов (можно слать запросы прямо в `on_plugin_load`); без сессии `send_request` вызывает callback с ошибкой `NO_SESSION` | ✅ |
| `client_utils.send_request`, `send_text`, `send_message`, `send_photo/document/video/audio`, `edit_message` (текст), `run_on_queue`, `get_user_config` | ✅ |
| `SendMessagesHelper` / `get_send_messages_helper()`: `sendMessage(SendMessageParams.of(...))`, `generatePhotoSizes`, `prepareSendingPhoto/Video/Document/Documents/Media` (файлы отправляет клиент; несколько фото/видео или документов уходят альбомом; Android-специфичные аргументы игнорируются). Альбом и из `send_message({"photos": [...]})` | ✅ |
| `get_messages_controller()`: `getUser/getChat` (настоящие `TL_user/TL_channel/TL_chat`), `getInputPeer/User/Channel` | ✅ |
| `com.exteragram.messenger.plugins.PluginsController` (`plugins`, `openPluginSettings`, `setPluginEnabled`…), `PluginSettingsActivity` через `presentFragment` | ✅ |
| **Elyx** (`.elyx`/`.eaf`): refmap/metainfo, модули с пространством имён на плагин, `from elyx import assets, strings, settings`, локализация, bundled wheels | ✅ |
| `ui.settings`: `Header`, `Divider`, `Switch`, `Selector`, `Input`, `EditText`, `Text` (+ вложенные страницы) | ✅ |
| `ui.bulletin.BulletinHelper` → тосты | ✅ |
| `ui.alert.AlertDialogBuilder` → диалог (заголовок, текст, список, кнопки) | ✅ |
| `android_utils.run_on_ui_thread`, `log`, `copy_to_clipboard` | ✅ |
| `markdown_utils.parse_markdown`, `extera_utils.text_formatting.parse_text` (HTML/Markdown) | ✅ |
| Пункты меню: `MESSAGE_CONTEXT_MENU`, `CHAT_ACTION_MENU`, `PROFILE_ACTION_MENU`, `DRAWER_MENU`, `MAIN_MENU` | ✅ |
| `NotificationCenter`: `addObserver/removeObserver`, `postNotificationName` между плагинами, событие `didReceiveNewMessages` | ✅ |
| `SharedConfig` прокси (`addProxy`, `deleteProxy`, `proxyList`, `currentProxy`, `proxyEnabled`), `SharedConfig$ProxyInfo`, `ConnectionsManager.setProxySettings` → настоящие настройки прокси клиента | ✅ |
| `FileLoader`: `loadFile`, `getPathToAttach`, `getPathToMessage`, `getAttachFileName` + события `fileLoaded`/`fileLoadFailed` (скачивание через клиент, голосовые и прочие кэш-файлы выгружаются в `xogram/cache/media`) | ✅ |
| `MessagesController`: `getDialogs/getAllDialogs/getDialog` (`TL_dialog` с `.id`), `getUserFull/getChatFull` (about, счётчики), `isDialogMuted`, `openByUserName`, `deleteMessages` | ✅ |
| Прочие контроллеры (`get_contacts_controller`, `get_messages_storage`…) | ⏳ (бросают `UnsupportedOnDesktop`) |
| Плагины-библиотеки: `import <id другого плагина>` (как `import zwylib`); библиотеки грузятся первыми | ✅ |
| Библиотеки, встроенные в exteraGram (`requests`, `bs4`, `lxml`, `packaging`, `PIL`, `yaml`, `debugpy`), ставятся автоматически, если их нет в системе; `audioop` → `audioop-lts` (удалён в Python 3.13) | ✅ |
| `java.io.File`, `ApplicationLoader.applicationContext.getFilesDir/getCacheDir`, `UserConfig.selectedAccount`, `LocaleController`, `ChatObject`, `UserObject`, `Utilities.Callback`, `AndroidUtilities.dp/bold/runOnUIThread/addToClipboard` | ✅ |
| `hook_method` / `MethodHook` (Xposed), `find_class`, Android `View`/`Context`, `Theme`, `Custom`-настройки | ❌ Android-only |

Импорты `android.*`, `org.telegram.ui.*`, `java.*` и т.п. **не ломают загрузку**: модули
подменяются заглушками, и ошибка `UnsupportedOnDesktop` возникает только при реальном
использовании Android-класса. Остальная часть плагина продолжает работать.

## Расширения xogram

Возможности, которых нет в exteraGram (проверяй `hasattr(self, "add_incoming_message_hook")`,
чтобы плагин оставался совместимым):

| API | Что делает |
|---|---|
| `self.add_incoming_message_hook(priority=0)` + `on_incoming_message_hook(account, message)` | Каждое входящее сообщение (`TLRPC.Message`) из любого источника: новые и отредактированные, история чата, поиск, `getDifference`. `HookResult(strategy=MODIFY, message=...)` — изменить, `CANCEL` — скрыть. |
| `self.remove_incoming_message_hook()` | Отписаться |
| `HookStrategy.RESPOND` (`HookResult(strategy=HookStrategy.RESPOND, response=tl_obj)`) | В `pre_request_hook`: короткозамыкает MTP-запрос на клиенте без отправки на сервер Telegram и сразу отдаёт клиенту сериализованный TL-ответ (используется, например, в `fake_nft_gifts_prank.plugin` для нативных анимаций апгрейда и крафта подарков с 0 Stars). |
| `MenuItemType.NOTES_MENU` | Пункт в меню «⋯» заметок; `on_click(ctx)` получает `path`, `title`, `text`, `selection`, `folder` открытой заметки |
| `import xogram_notes` | `current()`, `insert(text)`, `replace_selection(text)`, `set_text(text)` (правки отменяются Ctrl+Z), `open_note(path)`, `list_notes()`, `read_note(path)`, `write_note(path, text)` |

```python
from base_plugin import BasePlugin, MenuItemData, MenuItemType
import xogram_notes

class Upper(BasePlugin):
    def on_plugin_load(self):
        self.add_menu_item(MenuItemData(
            menu_type=MenuItemType.NOTES_MENU, text="UPPERCASE selection",
            on_click=lambda ctx: xogram_notes.replace_selection(ctx["selection"].upper())))
```

Фильтры для xogram Studio: `MenuItemType.STUDIO_FILTER` добавляет пункт в меню Filters.
`xogram_studio.pixels(ctx)` отдаёт пиксели активного слоя (или маски) — RGBA по 8 бит, без
premultiply, строками сверху; `xogram_studio.save(ctx, data)` возвращает новые того же размера,
`xogram_studio.size(ctx)` — ширина и высота. Результат применяется одним шагом отмены и только
внутри выделения, если оно есть. Python медленный попиксельно — лучше срезы (`data[0::4]`), они
работают в C:

```python
import xogram_studio

class Warm(BasePlugin):
    def on_plugin_load(self):
        self.add_menu_item(MenuItemData(
            menu_type=MenuItemType.STUDIO_FILTER, text="Warm up", on_click=self.warm))

    def warm(self, ctx):
        data = xogram_studio.pixels(ctx)
        data[0::4] = bytes(min(255, r + 20) for r in data[0::4])
        xogram_studio.save(ctx, data)
```

Пример — [`plugins/anti_spoiler.plugin`](../plugins/anti_spoiler.plugin).

Надёжность: если клиент завис или упал во время загрузки плагина, при следующем запуске
этот плагин автоматически выключается. Хуки дольше 150 мс на UI-потоке пишут предупреждение
в лог плагина (Plugins → плагин → Show log).

## Плагины с AI («вайбкодинг»)

В панели AI (в заметках) кнопка **Plugins** включает мастерскую: опиши плагин словами, и
ассистент напишет его, проверит без запуска (синтаксис и метаданные) и сохранит черновик.
Под ответом появятся ссылки **Install** (поставить и включить — после подтверждения) и **Code**
(посмотреть и скопировать код). Ассистент видит список плагинов, их код и логи, поэтому
«Fix the last one» чинит плагин по ошибкам из лога. Запускает код только пользователь.
Черновики лежат в `<папка данных>/xogram/plugin-drafts/`.

**Идеи**: на стартовом экране мастерской — готовые идеи (автоответчик, фильтр по словам,
уведомление по слову, текстовые сокращения, перевод, сообщение в заметку), клик — AI пишет такой
плагин.

**Спрашивать перед опасными действиями**: в окне плагина переключатель (по умолчанию выключен).
Если включён, удаление чатов и сообщений, выход из групп, блокировки, завершение сессий и
сообщения во много чатов за минуту ждут ответа «Allow / Block»; заблокированный запрос получает
ошибку `BLOCKED_BY_USER`. Плагинам, которые для этого и сделаны, его просто не включают.

## Каталог плагинов

**Автообновление**: через минуту после запуска и затем раз в 6 часов клиент проверяет каталог и
сам ставит новые версии установленных плагинов (только опубликованные; когда каталог подписывает
файлы — только подписанные). Выключенный плагин остаётся выключенным, обновлённые перечисляются
во всплывающем сообщении. Переключатель — «Update installed plugins automatically» в окне каталога
(`<папка данных>/catalog/settings.json`).

Plugins → **Plugin catalog**. Список собирается из источников в
`<данные>/xogram/catalog/sources.json` (без файла — только Telegram-тема xogram):

- `telegram` — тема форума: каждый `.plugin`, загруженный туда админом чата (или анонимно от
  имени чата), — запись каталога. Метаданные читаются из файла; из повторных загрузок одного
  имени берётся самая свежая, из файлов с одним `__id__` — с большей версией. Нужно состоять
  в чате (пока он закрытый).
  Загрузки обычных участников (`"moderation": true`, по умолчанию) ждут проверки: админ
  отвечает на файл `✅` (или `/approve`) — он попадает в каталог, `❌` (`/reject`) — нет.
  Считается последний ответ админа; одобрение относится к этой загрузке, новая версия снова
  идёт на проверку. Загрузка участника не может подменить файл админа с тем же именем.
- `git` — `index.json` по https (для приватного репозитория — с `token`). Формат и
  инструмент сборки индекса — в репозитории `xogram-plugins` (`scripts/build-index.py`).

**Публикация из клиента.** В окне каталога — «Publish a plugin or brush» (для админов чата: файл
сразу в каталоге) или «Suggest a plugin or brush» (для остальных: файл уходит в тему с пометкой
`#review` и ждёт проверки). Файл проверяется до отправки и называется по `__id__`
(`<id>.plugin`), чтобы новая версия заменяла старую. Админы видят раздел «Waiting for review»:
у каждой загрузки — автор, версия, **код целиком** и кнопки Approve / Reject (ответ ✅/❌ уходит
в чат от их имени). Участники видят свои загрузки в «Your submissions» (ждёт / одобрено /
отклонено). Кисти публикуются так же — из «Студии»: «Кисти» → «Catalog» → «Share my brush…».

**Подписи.** Telegram решает только, кто может писать в тему: угнанный аккаунт любого админа
мог бы выложить вредонос. Поэтому каталог проверяет подпись Ed25519 мейнтейнера:

- ключ создаётся в клиенте: Plugin catalog → **Signing key** → Create (файл
  `<данные>/xogram/catalog/signing.key`, права 0600; там же — копирование открытого ключа и
  резервная копия). Закрытый ключ никуда не отправляется;
- открытый ключ вшивается в клиент (`TRUSTED_KEYS` в `xogram_runtime/catalog.py`) или
  добавляется локально в `sources.json` (`"trusted_keys": ["<hex>"]`). Пока ключей нет, всё
  работает как раньше (доверие админам чата);
- с ключом в каталоге только файлы с действительной подписью: `xosig:<sha256>:<base64>` в
  подписи к файлу или в любом сообщении темы (клиент ставит её сам при «Publish» и «Approve»
  у владельца ключа), `"sig"` в git-индексе (`build-index.py --key`). Неподписанное видят только
  админы — в очереди со статусом «not signed»;
- подпись привязана к sha256 файла: изменённый файл её теряет; перед установкой sha256
  проверяется ещё раз.

Открытый ключ безопасно публиковать с исходниками: модифицированный клиент обманывает только
своего пользователя, а подделать подпись без закрытого ключа нельзя. Если ключ утёк — новый
ключ, новая сборка клиента без старого.

Файлы скачиваются в `<данные>/xogram/catalog/files` при обновлении списка; установка идёт
через обычное окно подтверждения. Код: `xogram_runtime/catalog.py`, окно —
`xogram_plugins_ui.cpp` (`CatalogBox`). Список обновляется при открытии окна, если ему больше
10 минут, или кнопкой Refresh.

## Совместимость с реальными плагинами

`python3 -I scripts/compat-scan.py corpus > docs/compat.md` — статический отчёт по
корпусу из открытых репозиториев (код не запускается). См. [compat.md](compat.md).

## Как портировать плагин

Обычно Android-часть — это UI (кнопки, View) или Xposed-хук метода клиента. На десктопе:

1. Xposed-хук на отправку/получение → замени на `add_hook("TL_...")` + `pre/post_request_hook`
   или `on_update_hook`: они работают с сырыми TL-объектами на любой платформе.
2. Кнопки в интерфейсе → `add_menu_item(MenuItemData(...))`.
3. Диалоги/вью → `AlertDialogBuilder` и `ui.settings`.
4. Проверка платформы: `import xogram_runtime` есть только в xogram:

```python
try:
    import xogram_runtime  # noqa: F401
    ON_XOGRAM = True
except ImportError:
    ON_XOGRAM = False
```

## Для разработки

- `XOGRAM_PYTHON_DIR=/path/to/client/Telegram/SourceFiles/xogram/python` — брать
  Python-часть из исходников (правки без пересборки C++, нужен только перезапуск).
  Сборка из `build/client` делает это автоматически.
- `XOGRAM_NO_PLUGINS=1` — запустить клиент без плагинов.
- `XOGRAM_TL_AUDIT=1` — проверять TL-кодек на живом трафике: каждый запрос/ответ/апдейт
  разбирается и собирается обратно, расхождения пишутся в лог (`tl-audit`, только типы и смещения).
  Прогон 30.10.2026: 100+ объектов при старте клиента, 0 расхождений.
- Логи плагинов — в `log.txt` в папке данных (`Plugin [level] tag: ...`).
- Тесты рантайма без клиента: `python3 -I tests/test_runtime.py`.
- Plugins → **Python console**: выполнить код в рантайме клиента (есть `TLRPC`, `TL`, `send_request`,
  `plugin(id)` и т.д.). Plugins → плагин → **Show log** / **Reload**.

## Кисти в каталоге

Каталог принимает и кисти редактора (`.xobrush`): из темы Telegram (как плагины, учитываются
загрузки админов) и из git-индекса (список `brushes` в `index.json`). Плагины в настройках их
не показывают — кисти видны в редакторе: «Студия» → «Кисти» → «Catalog».
