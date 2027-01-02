# xogram — Текущее состояние проекта и релизный чеклист (v7.5.3)

Этот файл — краткий инженерный снимок проекта, чтобы в любом новом диалоге мгновенно видеть актуальную базу, готовые сборки, тесты и шаги перед публичным релизом.

## 1. Базовая версия и ветки
- **Корневой репозиторий** (`/mnt/rendo/codecodecode/xogram`, ветка `main`): документация, скрипты сборки, плагины (`plugins/*.plugin`), упаковка (Arch / AUR / AppImage), GitHub Actions CI, тесты (`tests/test_runtime.py`).
- **Клиент** (`client/`, отдельный git-репозиторий, ветка `xogram`): портирован на **Telegram Desktop v7.5.3** (`7005003`), включает наследие AyuGram и изолированные модули `Telegram/SourceFiles/xogram/`.
- **Сабмодуль `client/Telegram/lib_ui`** (ветка `xogram-v7.5.3`): ребейзнут на `v7.5.3` с патчами AyuGram и Vulkan RHI.

## 2. Ключевые подсистемы (состояние на 2026-12-14)
1. **Ядро Telegram Desktop v7.5.3**:
   - Вкладка **News**, редактор **Story Music**, WebRTC M159 (`deps/tg_owt-install/`), унифицированный `libtdesktop_rust.a` (`deps/tdesktop-rust/`).
   - Сборка одной командой `./scripts/build.sh` (авто-кэш `tde2e`, `whisper.cpp` с Vulkan, `tdesktop-rust`, `tg_owt`).
2. **xogram Music**:
   - Мульти-поиск с фильтром по площадкам, лайки + опциональный офлайн-кэш, 10 тем, полная кастомизация UI.
   - Перенос аккаунтов и плейлистов: прямой WAL-safe синк из Zen/Firefox/Gecko, Netscape `cookies.txt`, встроенный WebView с перехватчиком `fetch`/`XHR` + React Fiber (`music_account_sync.{h,cpp}`). Проверено на живом Zen + VK.
   - **Обновлённый `yt-dlp` резолвер**: чистка VK-мусора (`CleanTrackSearchQuery`), прямой URL fast-path (`DirectYtDlpUrlForTrack`), 2-фазный `--flat-playlist --dump-single-json` скоринг 5 кандидатов через `PickBestYtDlpCandidate` + `SelectBestFullCandidate` (отбрасывает 30-секундные Go+ превью, стримы, slowed/remix и длинные миксы).
   - **Интеграция в Сторисы v7.5.3**: `Editor::Paint::chooseAudioFile()` показывает меню «Выбрать из xogram Music…» / «Выбрать аудиофайл с диска…» → модальный пикер `OpenStoryTrackPicker` (Любимые, Офлайн-кэш, VK/плейлисты, онлайн-поиск) подставляет трек с обложкой, названием и исполнителем на нативный аудио-таймлайн сторис.
3. **Плагины и Fake NFT Gifts & Craft Studio v2.0**:
   - Встроенный CPython (`pybind11`), расширение **`HookStrategy.RESPOND` / `Filter::Respond`** для короткого замыкания MTP-запросов локальным ответом (0 сетевых запросов, 0 реальных Stars).
   - `plugins/fake_nft_gifts_prank.plugin` v2.0: локальный vault (`xogram_fake_nft_vault.json`, `schema_version=2` с полем `xogram_badge` под будущий peer-to-peer обмен между клиентами xogram), кэш реального каталога `TL_starGift` и TGS-атрибутов, нативный апгрейд (`TL_payments_upgradeStarGift` → конфетти), нативный крафт (`TL_payments_getCraftStarGifts` + `TL_payments_craftStarGift` → 3D-анимация ковки `star_gift_craft_animation`), команды `.gift`, `.nft`, `.craftpack`, `.mint`.
4. **Кроссплатформенность (Windows Portable + Linux AppImage + Arch/AUR)**:
   - `Telegram/CMakeLists.txt`: `XOGRAM_WHISPER_INSTALL` поддерживает Windows MSVC `.lib` + Linux `.a`.
   - `xogram_plugins.cpp`: авто-настройка `PYTHONHOME` для Windows Portable (`python_home/`) и AppImage (`../lib/python3.*`), поэтому плагины и встроенный **`tg-ws-proxy`** (`xogram_ws_proxy`) работают на чистой Windows без установленного Python.
   - `music_account_sync.cpp`: авто-детект браузеров на Linux, Windows (`%APPDATA%`/`%LOCALAPPDATA%`, включая `Network/Cookies`) и macOS.
   - Приоритетный поиск портативных `tools/yt-dlp(.exe)`, `tools/ffmpeg(.exe)` и встроенного Python во всех модулях (`music_window.cpp`, `converter.cpp`, `link_download.cpp`, `appearance_settings.cpp`).
5. **Упаковка и CI**:
   - `.github/workflows/release.yml` — Windows x64 Portable `.zip` + Linux Universal AppImage (Rocky Linux 8) + GitHub Release + `SHA256SUMS.txt`.
   - `packaging/appimage/build-appimage.sh` — сборщик AppImage.
   - `packaging/arch/PKGBUILD` + `bundle-libs.py` — самодостаточный Arch `.pkg.tar.zst` (78 приватных `.so` в `/usr/lib/xogram/`).
   - `packaging/arch/aur/xogram/PKGBUILD` (`yay -S xogram`, из исходников) и `packaging/arch/aur/xogram-bin/PKGBUILD` (`yay -S xogram-bin`, из готового AppImage).

## 3. Чеклист перед публикацией на GitHub и в AUR
> **Статус на 2026-12-14:** пустые репозитории на GitHub уже созданы пользователем, но **пуш намеренно отложен** до прогона тестов друзьями на Arch. Когда вернёмся к публикации — **напомнить и дать подробный пошаговый тутор** (с нуля: SSH/токен, 3 сабмодуля, `client`, `main`, Secrets, тег `v7.5.3` и AUR).
> Регистрация новых аккаунтов в AUR (`aur.archlinux.org/register`) на 2026-12-14 **временно закрыта (HTTP 503)** из-за волны ботов — отслеживать открытие в `aur-general` / Arch News.

1. **Связать `client/` как git submodule** (сейчас `/client/` указан в `.gitignore`, так как это отдельный локальный репозиторий):
   - Запушить `client/` (ветку `xogram`) в отдельный публичный репозиторий, например `https://github.com/<USER>/xogram-client`, и `Telegram/lib_ui` (ветку `xogram-v7.5.3`) в форк `lib_ui` (или оставить патч-файл), затем подключить `client` как submodule в корневом репо — тогда `submodules: recursive` в `.github/workflows/release.yml` отработает автоматически.
2. **Подставить свой GitHub-логин**:
   - Заменить `YOUR_GITHUB_USER` в `packaging/arch/aur/xogram/PKGBUILD` и `packaging/arch/aur/xogram-bin/PKGBUILD`.
3. **Задать GitHub Actions Secrets** (опционально, рекомендуемо для продакшен-сборок):
   - `XOGRAM_API_ID` и `XOGRAM_API_HASH` (с `my.telegram.org`) в Settings → Secrets and variables → Actions.
4. **Запустить первый релиз**:
   - Создать тег `v7.5.3` и запушить → GitHub Actions соберёт Windows Portable `.zip` и Linux AppImage и оформит Release.
   - После публикации Release обновить `sha256sums` в `packaging/arch/aur/xogram-bin/PKGBUILD` (`updpkgsums`) и выложить оба пакета в AUR.

## 4. Будущие идеи (Post-v7.5.3)
- **xogram Native Updater с бэкапом и откатом** ✅ *(реализовано 2027-01-01)*: `client/Telegram/SourceFiles/xogram/updater/xogram_updater.{h,cpp}` — проверка GitHub Releases (`rendonett/xogram`), нативная кнопка снизу в списке диалогов (`_updateTelegram`), потоковый SHA256 (`SHA256SUMS.txt`), автоматический бэкап прошлой версии + 1-клик откат из настроек и аварийные `rollback.cmd` / `rollback.sh` (Windows Portable, Linux AppImage, Linux `~/.local/share/xogram-app`, системный пакет Arch). Тест: `python3 tests/test_updater_flows.py`.
- **xogram Community Badges & Mutual Fake Gifts**: лёгкий публичный реестр (на своём VPS / подписанные JSON-манифесты по `user_id` с opt-in в настройках) — клиенты xogram видят уникальные бейджи возле имён «своих» и локально скрафченные NFT-подарки друзей в xogram.
- **xogram Music v2 — Этап 2 (скорость, звук и качество)** ✅ *(реализовано 2027-01-02)*:
  - Универсальная 2-фазная **предзагрузка следующего трека** (Stage A: фоновый кэш SC/ЯМ/Audius/`yt-dlp` через отдельный `_preloadProc`; Stage B: фоновый DSP-пререндер `RenderTrackForPlayback` → **переключение за 0 мс** во всех режимах: плейлисты, поиск, артист, волна, радио).
  - Нативный **двухдековый Equal-Power Crossfade** (`cos(t·π/2)` / `sin(t·π/2)` на двух `Media::Audio::Track` слотах: `Выкл (Gapless) / 2 / 4 / 6 / 8 / 10 с` в **⚙ Настройки → Воспроизведение и кэширование**).
  - **HD-обложки** (авто-апгрейд с фолбэком для SoundCloud `-original`/`-t1080x1080`, ЯМ `1000x1000`, iTunes `3000x3000`, YT Music `w1200`, YouTube `maxresdefault`, Deezer `1000x1000`) + кнопка **«🖼 Сохранить обложку (HD)…»** (сохраняет сырые оригинальные байты без пережатия) по ПКМ на треке, в плейлисте, на обложке плеера и на hero-баннере.
  - **«🔄 Другой вариант (`yt-dlp`)…»** (интерактивный диалог с параллельным поиском 6 YouTube + 4 SoundCloud кандидатов и строкой уточнения запроса — заменяет локальный кэш и сразу играет выбранную версию) + **«✈ Отправить трек в чат…»** (с выбором чата/топика через `PickRecipientInWindow`, красивым именем `Artist - Title.ext`, тегами и обложкой) + полноценное контекстное меню списка треков в плейлистах.
- **xogram Music v2 — Этап 3 (умная волна, караоке, облако и комнаты)** ✅ *(реализовано 2027-01-02)*:
  - **Умная локальная «Моя волна» без VPS**: `startRelatedLocalWave(...)` на базе публичного графа похожих артистов **Deezer** (`/search/artist` → `/artist/{id}/related` → `/artist/{id}/top`) + **SoundCloud** (`/tracks/{id}/related`) + учёт времени суток (утро/день/вечер/ночь), выбранного вайба и языка (`ru`/`en`/`all`) + примешивание ~30% знакомых любимых треков + пункт **«🎯 Волна по конкретному артисту…»** в меню «Настроить» и быстрый поиск по `Ctrl+K` / `Ctrl+F`.
  - **Встроенный Караоке-экран (LRC)** в `MusicHubWidget` (страница 7, кнопка `📜` в доке и контекстное меню): парсер `ParseSyncedLrc` (мульти-таймкоды `[mm:ss.xx]`, миллисекунды, фильтрация метатегов, фолбэк в plain-текст), кастомный `KaraokeLyricDelegate` (30 FPS подсветка активной строки с плавным автоскроллом в центр и адаптацией под скин), перемотка кликом по любой строке, автоподгрузка текста и обложки при смене трека.
  - **Бессерверная облачная синхронизация через «Избранное» Telegram** (`#xogram_music_sync`): `ExportLibrarySyncJson()` / `MergeLibrarySyncJson(...)` (2-стороннее слияние ♥ Любимых и всех плейлистов без дублей и без утечки локальных путей/токенов), кнопки `☁ В Telegram` и `⬇ Из Telegram` в разделе Плейлистов и в **⚙ Настройки → Карточка 4**, а также пункт ПКМ **«☁ Синхронизировать библиотеку (xogram Music)»** прямо в чате.
  - **Бессерверная «Комната с друзьями» (Listening Party)**: запуск через ПКМ по треку / плейлисту / активному треку → выбор чата или топика → отправка компактной карточки `#xgparty v1|<base64url>` с текущим треком, позицией, временем отправки и очередью до 10 треков. Друг нажимает ПКМ по сообщению → **«🎧 Присоединиться к комнате (xogram Music)»** — трек и очередь автоматически стартуют с компенсацией прошедшего времени (`_pendingPartySeekSec`), а в верхней панели плеера появляется активный баннер комнаты с кнопками `🔄 Синк` и выхода.
- **Этап 4 — Community Badges, мгновенные NFT-подарки, визуальные платные сообщения и живой пинг Bypass** ✅ *(реализовано 2027-01-02)*:
  - **Мгновенное обновление NFT-подарков без нажатия Esc**: нативные `UpgradeGift` (`boxes/star_gift_box.cpp`) и `ShowGiftCraftBox` (`boxes/star_gift_craft_box.cpp`) + `info_profile_top_bar.cpp` теперь мгновенно шлют `Data::GiftUpdate::Action::HostChange`, а встроенный Python-модуль `_xogram` получил `notify_gifts_changed(account, peer_id)` — после `.gift`, `.nft`, `.craftpack`, апгрейда, крафта или пина сетка подарков и обложка профиля перерисовываются сразу на месте.
  - **Визуальные платные сообщения за Stars** (`plugins/fake_stars_prank.plugin` v2.0 + `plugins/fake_nft_gifts_prank.plugin` v2.5 + `_xogram.set_local_stars_balance`): при включённом фейк-балансе Stars можно визуально писать людям с платными сообщениями (`allow_paid_stars > 0`, включая текст, медиа и альбомы) — запрос перехватывается локально через `HookStrategy.RESPOND` (`TL_updateMessageID` + `TL_updateStarsBalance`, 0 реальных Stars и 0 запросов на сервер), пузырёк в чате переходит в «отправлено ✓», баланс точно уменьшается и сохраняется, а в Настройки → Telegram Stars появляется чек `-N ⭐`.
  - **xogram Community Badges & взаимные Fake NFT между друзьями** (`xogram/community/xogram_community.{h,cpp}`, `community/badges.json`, `info_profile_badge.{h,cpp}`, `ui/unread_badge.cpp`): векторный градиентный бейдж xogram (и золотой градиент для Founder/Dev) рядом с именем в профилях, шапке, настройках и списке диалогов; автоподхват из JSON-реестра (`community/badges.json` или свой VPS) и бессерверный P2P-обмен через команду `.sharevault` (`#xgnft v1|<base64url>`): когда друг открывает чат с карточкой (или жмёт ПКМ → «✦ Показать xogram-бейдж и NFT друга»), у него сразу загорается твой xogram-бейдж и в твоём профиле отображаются твои скрафченные/улучшенные фейк NFT-подарки.
  - **Живой индикатор пинга и маршрута Bypass (`tg-ws-proxy`)** (`xogram_ws_proxy/runner.py`, `ws_bridge.{h,cpp}`, `ws_bridge_box.cpp`, `window_main_menu.cpp`, `ayu/ui/settings/settings_main.cpp`, `command_palette.cpp`): периодический неблокирующий TCP RTT-зонд каждые 8 с + определение активного маршрута (`WS`/`CF`/`CF+H2`/`Front`/`Direct`), цветной live-индикатор в окне Bypass (зелёный `<120 ms`, жёлтый `<280 ms`, красный `≥280 ms`), живая строка `Bypass · 42 ms · WS` в боковом меню, настройках и Command Palette.
  - Тест-набор: `python3 tests/test_stage4_features.py`.
