# Куда ходит xogram по сети (кроме Telegram)

Унаследовано от AyuGram (код в `client/Telegram/SourceFiles/ayu/`) и добавлено xogram.
Список составлен по исходникам 30.10.2026; при мердже апстрима стоит перепроверять:
`grep -rhoE '"https?://[^"]+"' client/Telegram/SourceFiles/ayu --include='*.cpp' | sort -u`.

| Адрес | Кто | Когда | Зачем |
|---|---|---|---|
| `cdn.jsdelivr.net/gh/AyuGram/Languages…` | AyuGram `ayu_lang` | при старте / смене языка | переводы строк AyuGram |
| `translate-pa.googleapis.com`, `translate.yandex.net` | переводчик AyuGram | только когда пользователь переводит текст | перевод сообщений |
| `itunes.apple.com/search` | AyuGram (обложки музыки) | при проигрывании музыки | поиск обложек |
| `dpaste.com` | AyuGram | только по действию пользователя | выгрузка логов/текста |
| `pypi.org` (pip) | xogram, плагины | при установке плагина с `__requirements__` или без встроенных библиотек | установка Python-пакетов в `xogram/site-packages` |

Сами плагины — произвольный Python-код и могут ходить куда угодно (`requests` и т.п.).

## Отключено в xogram

- **`RCManager`** (с 01.11.2026): AyuGram раз в час запрашивал `update.ayugram.one/rc/current/desktop2`
  и `api.exteragram.app/api/v1/profiles/compact` — списки разработчиков, официальных каналов и
  донатеров для бейджей. Вызов убран в `ayu/ayu_infra.cpp`, встроенные списки AyuGram в
  `ayu/utils/rc_manager.cpp` очищены, ссылки `tg://support` / `tg://donate` (окно доната AyuGram)
  больше не обрабатываются. Код бейджей остался — пригодится для своих бейджей xogram.

## Что ещё можно отключить

- Языковые пакеты AyuGram — `ayu/ayu_lang.cpp`; без них строки AyuGram останутся английскими.
