<p align="center">
  <img src="docs/assets/banner.png" alt="xogram" width="100%" />
</p>

<p align="center">
  <a href="https://t.me/xogramo"><img src="https://img.shields.io/badge/Telegram-@xogramo-229ED9?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram Channel" /></a>
  <a href="#установка"><img src="https://img.shields.io/badge/Telegram_Base-7.5.3-161b2e?style=for-the-badge&labelColor=0b0d17&color=5eead4" alt="Base 7.5.3" /></a>
  <a href="#установка"><img src="https://img.shields.io/badge/Linux-AppImage_%7C_AUR-161b2e?style=for-the-badge&logo=linux&logoColor=white" alt="Linux" /></a>
  <a href="#установка"><img src="https://img.shields.io/badge/Windows-Portable_.zip-161b2e?style=for-the-badge&logo=windows11&logoColor=60a5fa" alt="Windows Portable" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-161b2e?style=for-the-badge" alt="GPL-3.0" /></a>
</p>

<p align="center">
  Десктопный Telegram-клиент на базе <b>Telegram Desktop 7.5.3</b> и <b>AyuGram</b>.<br />
  Встроенный Python-рантайм для плагинов exteraGram, собственный музыкальный плеер, редактор фото и видео, заметки, офлайн Whisper и встроенный <code>tg-ws-proxy</code> — всё в одном нативном C++/Qt6-клиенте.
</p>

<p align="center">
  <a href="#что-внутри">Что внутри</a> ·
  <a href="#xogram-music">Музыка</a> ·
  <a href="#установка">Установка</a> ·
  <a href="#сборка-из-исходников">Сборка</a> ·
  <a href="docs/plugins.md">Документация плагинов</a>
</p>

---

## Что внутри

xogram делается как полноценный повседневный клиент, а не просто «форк с двумя тумблерами». Весь собственный код изолирован в `client/Telegram/SourceFiles/xogram/`, поэтому база регулярно обновляется вслед за свежим `tdesktop` (сейчас **7.5.3** — включая новую вкладку **News** и музыку в сторисах).

| Модуль | Что умеет |
|---|---|
| **Плагины exteraGram (`.plugin` / `.elyx`)** | Встроенный CPython (`pybind11`), pre/post-хуки на любые TL-запросы (включая локальные mock-ответы), перехват входящих/исходящих сообщений, автоматическая установка `__requirements__`, 35+ встроенных плагинов (включая Fake NFT Gifts & Craft Studio). |
| **xogram Music** | Встроенный плеер поверх OpenAL + 48 kHz Kaiser DSP + 10-полосный EQ + живой спектр. Поиск по Telegram, VK, Яндекс Музыке, SoundCloud, iTunes и YouTube; лайки и офлайн-кэш; быстрый перенос библиотек напрямую из Zen/Firefox или через встроенный WebView; выбор трека прямо в сторис. |
| **Canvas & Motion** | Встроенный растровый редактор со слоями, кистями и фильтрами (`.ora`/`.kra`/`.psd`), быстрый фоторедактор для диалогов, многодорожечный видеоредактор (`V1..Vn` + `A1..An`, PiP, эффекты, кружочки) и Sticker Pack Studio 512×512. |
| **Голос и офлайн AI** | Встроенный `whisper.cpp` (Vulkan GPU + CPU fallback) для расшифровки голосовых без облака и Premium; VoiceMod (21 пресет голоса, live-сегменты) и маски на видеокружочки. |
| **Заметки (`Notes`)** | Встроенная панель Markdown-заметок, совместимая с папкой Obsidian (`[[ссылки]]`, чеклисты, вкладки, напоминания, отправка в чат). |
| **Встроенный обход (`tg-ws-proxy`)** | Встроенный движок [Flowseal/tg-ws-proxy](https://github.com/Flowseal/tg-ws-proxy) без внешних демонов + ротируемый пул прокси для музыкальных API. |
| **Наследие AyuGram** | Призрачный режим, локальная история удалённых/отредактированных сообщений, фильтры, гибкие настройки интерфейса и кастомные иконки. |

---

## xogram Music

Музыкальный хаб открывается прямо внутри окна Telegram без отдельной рамки. Поддерживаются 10 тем оформления, настройка каждого элемента, фильтр поиска по конкретным площадкам, система лайков с офлайн-кэшем и перенос плейлистов из **VK, YouTube Music, Яндекс Музыки, SoundCloud и Spotify** (только из вашей активной веб-сессии — без обхода DRM и поддельных токенов).

<table>
  <tr>
    <td><img src="docs/assets/music_nordic.png" alt="xogram Music — Nordic Frost" /></td>
    <td><img src="docs/assets/music_monolith.png" alt="xogram Music — Monolith Pro" /></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Nordic Frost</b> — главная с лайками по площадкам и офлайн-кэшем</sub></td>
    <td align="center"><sub><b>Monolith Pro</b> — живой стерео-индикатор и док с громкостью</sub></td>
  </tr>
</table>

<p align="center">
  <img src="docs/assets/music_search.png" alt="xogram Music — мульти-поиск" width="82%" /><br />
  <sub><b>Midnight Velvet</b> — мульти-площадочный фильтр поиска и радио</sub>
</p>

---

## Установка

### Windows (Portable)

Скачай `xogram-v7.5.3-windows-x64-portable.zip` со страницы **Releases**, распакуй в любую папку и запускай `xogram.exe`.
Внутри архива уже всё лежит: встроенный Python, `tg-ws-proxy`, 35+ плагинов, `yt-dlp.exe` и `ffmpeg.exe`. Ничего дополнительно ставить не нужно, данные хранятся рядом в `tdata/`.

### Linux — установка одной командой (без `sudo`)

Работает на любом дистрибутиве (**Arch, CachyOS, Ubuntu 22.04+, Debian 12+, Fedora, openSUSE, SteamOS**) — скачивает свежий AppImage, проверяет SHA256, распаковывает в `~/.local/share/xogram-app` (FUSE2 не нужен), сразу создаёт `.desktop`-ярлык в меню приложений, иконки и команду `xogram`:

```bash
curl -fsSL https://raw.githubusercontent.com/rendonett/xogram/main/scripts/install.sh | bash
```

Обновление — та же команда. Удаление (без потери переписок):

```bash
curl -fsSL https://raw.githubusercontent.com/rendonett/xogram/main/scripts/install.sh | bash -s -- --uninstall
```

Можно также скачать и запускать **`xogram-v7.5.3-linux-x86_64.AppImage`** напрямую без установки:

```bash
chmod +x xogram-v7.5.3-linux-x86_64.AppImage
./xogram-v7.5.3-linux-x86_64.AppImage
```

### Arch Linux / CachyOS / EndeavourOS

**Готовый пакет (`.pkg.tar.zst` из Releases или канала [@xogramo](https://t.me/xogramo)):**

```bash
sudo pacman -U xogram-*.pkg.tar.zst
```

**Через AUR (после публикации пакетов):**

```bash
yay -S xogram-bin   # готовый собранный билд (быстро, без компиляции)
yay -S xogram       # сборка из исходников прямо на твоём ПК
```

---

## Сборка из исходников

Нужны ключи API с [my.telegram.org](https://my.telegram.org) (*API development tools*), положенные в `.env` (см. `.env.example`), и ~35 ГБ свободного места на диске для первой сборки.

```bash
./scripts/install-deps.sh   # Arch / CachyOS
./scripts/build.sh          # tde2e + whisper.cpp + tdesktop-rust + tg_owt + клиент → dist/
./scripts/install-local.sh  # ярлык в меню, иконки и ~/.local/bin/xogram без sudo
```

Собрать самодостаточный Arch-пакет (с 78 приватными `.so` внутри `/usr/lib/xogram/`) или AppImage:

```bash
cd packaging/arch && makepkg -f
# или AppImage:
./packaging/appimage/build-appimage.sh
```

Подробности по сборке, `ccache`, `niri`/KDE/Windows и структуре модулей — в папке [docs/](docs/):

- [docs/building.md](docs/building.md) — сборка, `ccache`, очистка кэша
- [docs/CI_TROUBLESHOOTING.md](docs/CI_TROUBLESHOOTING.md) — разбор всех граблей Windows/Linux CI и кэша `ccache`
- [docs/platforms.md](docs/platforms.md) — особенности niri, KDE Plasma и Windows Portable
- [docs/plugins.md](docs/plugins.md) — API плагинов и совместимость с exteraGram ([отчёт](docs/compat.md))
- [docs/ARCHITECTURE_JOURNAL.md](docs/ARCHITECTURE_JOURNAL.md) — инженерный журнал всех изменений
- [docs/MUSIC_PLAYER_CODE_MAP.md](docs/MUSIC_PLAYER_CODE_MAP.md) — карта архитектуры xogram Music
- [ROADMAP.md](ROADMAP.md) — план развития

---

## Лицензия и благодарности

- База клиента: [Telegram Desktop](https://github.com/telegramdesktop/tdesktop) и [AyuGramDesktop](https://github.com/AyuGram/AyuGramDesktop)
- Совместимость плагинов: спецификация [exteraGram Plugins](https://plugins.exteragram.app/docs)
- Встроенный обход: [Flowseal/tg-ws-proxy](https://github.com/Flowseal/tg-ws-proxy) (MIT)
- Офлайн-распознавание речи: [whisper.cpp](https://github.com/ggml-org/whisper.cpp) (MIT)

Исходный код распространяется под лицензией **GPL-3.0-or-later WITH OpenSSL-exception**. Канал релизов и новостей: **[@xogramo](https://t.me/xogramo)**.
