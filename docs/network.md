# Куда ходит xogram по сети (кроме Telegram)

Унаследовано от AyuGram (код в `client/Telegram/SourceFiles/ayu/`) и добавлено xogram.
Список составлен по исходникам 30.10.2026; при мердже апстрима стоит перепроверять:
`grep -rhoE '"https?://[^"]+"' client/Telegram/SourceFiles/ayu --include='*.cpp' | sort -u`.

| Адрес | Кто | Когда | Зачем |
|---|---|---|---|
| `update.ayugram.one/rc/current/desktop2` | AyuGram `RCManager` | при старте и **каждый час** | удалённый конфиг: списки разработчиков/официальных каналов для бейджей |
| `api.exteragram.app/api/v1/profiles/compact` | AyuGram `RCManager` | вместе с конфигом | бейджи exteraGram-профилей |
| `cdn.jsdelivr.net/gh/AyuGram/Languages…` | AyuGram `ayu_lang` | при старте / смене языка | переводы строк AyuGram |
| `translate-pa.googleapis.com`, `translate.yandex.net` | переводчик AyuGram | только когда пользователь переводит текст | перевод сообщений |
| `itunes.apple.com/search` | AyuGram (обложки музыки) | при проигрывании музыки | поиск обложек |
| `dpaste.com` | AyuGram | только по действию пользователя | выгрузка логов/текста |
| `pypi.org` (pip) | xogram, плагины | при установке плагина с `__requirements__` или без встроенных библиотек | установка Python-пакетов в `xogram/site-packages` |

Сами плагины — произвольный Python-код и могут ходить куда угодно (`requests` и т.п.).

## Если захочется отключить

- `RCManager` (часовой опрос серверов AyuGram) — `client/Telegram/SourceFiles/ayu/utils/rc_manager.cpp`,
  запускается из `ayu/ayu_infra.cpp`. Без него пропадут бейджи разработчиков AyuGram/exteraGram.
- Языковые пакеты AyuGram — `ayu/ayu_lang.cpp`; без них строки AyuGram останутся английскими.

Решение за тобой — сейчас всё оставлено как в AyuGram.
