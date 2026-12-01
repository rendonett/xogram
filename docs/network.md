# Куда ходит xogram по сети (кроме Telegram)

Унаследовано от AyuGram (код в `client/Telegram/SourceFiles/ayu/`) и добавлено xogram.
Список составлен по исходникам 30.10.2026; при мердже апстрима стоит перепроверять:
`grep -rhoE '"https?://[^"]+"' client/Telegram/SourceFiles/ayu --include='*.cpp' | sort -u`.

| Адрес | Кто | Когда | Зачем |
|---|---|---|---|
| `translate-pa.googleapis.com`, `translate.yandex.net` | переводчик AyuGram | только когда пользователь переводит текст | перевод сообщений |
| `itunes.apple.com/search` | AyuGram (обложки музыки) | при проигрывании музыки | поиск обложек |
| `dpaste.com` | AyuGram | только по действию пользователя | выгрузка логов/текста |
| `pypi.org` (pip) | xogram, плагины | при установке плагина с `__requirements__` или без встроенных библиотек | установка Python-пакетов в `xogram/site-packages` |
| `raw.githubusercontent.com/Flowseal/tg-ws-proxy/main/.github/cfproxy-domains.txt` | xogram (`tg-ws-proxy`) | только при включённом обходе блокировок и включённом «Auto-update CF domains list» (без пользовательских CF-доменов) | обновление списка CF-прокси доменов раз в час |

Сами плагины — произвольный Python-код и могут ходить куда угодно (`requests` и т.п.).

## Отключено в xogram

- **`RCManager`** (с 01.11.2026): AyuGram раз в час запрашивал `update.ayugram.one/rc/current/desktop2`
  и `api.exteragram.app/api/v1/profiles/compact` — списки разработчиков, официальных каналов и
  донатеров для бейджей. Вызов убран в `ayu/ayu_infra.cpp`, встроенные списки AyuGram в
  `ayu/utils/rc_manager.cpp` очищены, ссылки `tg://support` / `tg://donate` (окно доната AyuGram)
  больше не обрабатываются. Код бейджей остался — пригодится для своих бейджей xogram.

- **Переводы строк AyuGram** (с 01.11.2026): раньше при каждом запуске скачивались с
  `cdn.jsdelivr.net/gh/AyuGram/Languages`. Теперь встроены в клиент
  (`client/Telegram/Resources/qrc/xogram/langs`, 25 языков, источник и коммит — в `langs/SOURCE`).
  Обновить: `./scripts/update-ayu-langs.sh [коммит]`.
