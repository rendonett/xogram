# xogram — Архитектурный журнал и руководство по обновлениям

> **Назначение документа**: живой технический журнал всех модулей `xogram`, точек врезки в upstream `tdesktop` / `AyuGramDesktop`, зависимостей сборки и детальных спецификаций следующих крупных подсистем.  
> **Зачем он нужен**: чтобы при смене сессии, переполнении контекста или обновлении базы `tdesktop` (rebase на новую версию Telegram Desktop) ничего не сломалось и не потерялось.

---

## 1. Базовая платформа и сборка

- **Корень проекта**: `/mnt/rendo/codecodecode/xogram` (ветка `main`)
- **Исходники клиента**: `/mnt/rendo/codecodecode/xogram/client` (ветка `xogram`, база `tdesktop v7.4.7` + фичи `AyuGram`)
- **Сборка**: `/mnt/rendo/codecodecode/xogram/scripts/build.sh`
  - Инкрементальная сборка CMake + Ninja, кэшированный статический `whisper.cpp` в `deps/whisper-install` (`libwhisper.a`, `libggml.a`, `libggml-cpu.a`, `libggml-base.a`, AVX2 + FMA + F16C).
  - В `client/Telegram/CMakeLists.txt` заголовок `whisper.h` подключается точечно через `set_source_files_properties(SourceFiles/xogram/ai/local_whisper.cpp PROPERTIES INCLUDE_DIRECTORIES ...)`, чтобы **не инвалидировать PCH `Telegram`**.
  - Итоговый stripped-бинарник: `dist/bin/xogram` (`~/.local/bin/xogram`).
- **Модели речи (офлайн)**: `dist/share/xogram/models/`
  - `ggml-base-q5_1.bin` (`57 МБ`, быстрая)
  - `ggml-small-q5_1.bin` (`182 МБ`, баланс RU/EN — **по умолчанию**)
  - `ggml-large-v3-turbo-q5_0.bin` (`574 МБ`, Pro Russian — докачивается 1 кликом в настройках)
- **Плагины**: `dist/share/xogram/bundled_plugins/` (35 отобранных плагинов + объединённый `xogram_text_styles.plugin` со стилями текста).
- **Безопасность**: `plugins/xogram-catalog.key` никогда не копировать в `dist/` и не коммитить; отдельный проект `xovoice` не трогать и не связывать с `xogram`.

---

## 2. Принцип обновления на новую версию Telegram Desktop (Rebase Strategy)

Вся логика `xogram` изолирована внутри **`client/Telegram/SourceFiles/xogram/`** (~95% кода). Точки врезки в upstream-файлы `tdesktop` строго минимальны и перечислены ниже — при обновлении на новый релиз `tdesktop` достаточно перенести/проверить именно этот список:

| Upstream-файл (`client/Telegram/SourceFiles/...`) | Что добавлено (`xogram`) |
|---|---|
| `CMakeLists.txt` | Подключение `SourceFiles/xogram/*` (включая `voicemod/`, `music/`), статика `libwhisper.a`/`libggml-vulkan.a`/`libggml*.a` |
| `window/window_main_menu.cpp` | Пункты меню `Appearance & Glass`, `xogram Canvas`, `xogram Motion`, `xogram Music`, `VoiceMod & Round Masks`, `Notes`, `Plugins`, `tg-ws-proxy` |
| `history/view/history_view_context_menu.cpp` | Вызовы `Xogram::Notes/ChatAi/Studio/Music/Convert/LinkDownload/Plugins::FillMessageMenu(...)` |
| `history/view/controls/history_view_voice_record_bar.{h,cpp}` | `StopType::Transcribe`, `transcribeVoiceRequests()`, `TranscribePillButton`, асинхронная обработка исходящих голосовых через `Xogram::VoiceMod::ProcessVoiceOgg` |
| `ui/controls/round_video_recorder.cpp` | Реалтайм-хук `Xogram::VoiceMod::ApplyActiveRoundFx` в `prepareFrame()` (живое превью) и `encodeVideoFrame()` (H.264 запись кружочка) |
| `history/view/controls/history_view_compose_controls.cpp` | `ComposeFxOverlay` (частицы/спрайты набора, удаления, отправки, клика, Combo HUD), `VoiceTranscribeBanner` (5 анимаций), кнопка `TextStyleButton` возле иконки эмодзи |
| `history/view/history_view_list_widget.cpp` | Подложка анимированного фона (`Xogram::Appearance`), Liquid Glass бабблы (`appearance_bubbles.cpp`), Click Ripple |
| `boxes/send_files_box.cpp` | Кнопки `xogram Motion`, `xogram Canvas`, `Universal Converter`, `Send As` |
| `core/application.cpp` | `Xogram::Appearance::Init()`, `Xogram::Plugins::Init()`, `Xogram::WsProxy` автозапуск |
| `settings/` | Интеграция настроек `xogram` + Streamer Mode автопереключение визуального профиля |

**Правило при добавлении новых модулей** (Music Player, VoiceMod, Round Masks):
- Весь новый код писать **строго в новых подпапках** (`xogram/music/`, `xogram/voicemod/`, `xogram/masks/`).
- В upstream-файлы вставлять только 1–3 строчные хуки (`Xogram::Music::...`, `Xogram::VoiceMod::...`).
- Все настройки хранить в JSON внутри `cWorkingDir() + "xogram/"` (не ломая бинарный формат настроек `tdesktop`).

---

## 3. Текущее состояние всех подсистем `xogram`

### 3.1. `xogram/appearance/` — Визуальная кастомизация и анимации
- Файлы: `appearance_settings.{h,cpp}`, `appearance_customizer.{h,cpp}`, `appearance_background.{h,cpp}`, `appearance_bubbles.{h,cpp}`, `compose_fx_overlay.{h,cpp}`.
- **Фоны**: глобальные и per-chat / per-topic (картинки, GIF, видео) + фильтры (яркость, контраст, насыщенность, блюр, глоу, виньетка, тинт, скорость).
- **Сообщения (Liquid Glass / Frosted / Neon / Gradient / Solid)**: настройка отдельно для incoming / outgoing / channels или унифицированно.
- **Палитра и профили**: 26 настраиваемых цветов (включая профиль, скроллбар, заметки), автосинхронизация Notes, экспорт/импорт `.xoprofile`, расписание День/Ночь и авто-переключение в Streamer Mode.
- **Visual FX движок**: 14 пресетов + **Custom Image Particles** (свои PNG/WebP/GIF спрайты на Type / Delete / Send с физикой: размер, кол-во, гравитация, разлёт, вращение + сохранение своих FX-пресетов) + Typing Combo HUD + Click Ripples.
- **Вкладка `Voice & Menus`**:
  - Выбор модели Whisper (`Base 57MB` / `Small 182MB` / `Large-v3-Turbo 574MB`) + автозагрузка недостающей модели 1 кликом.
  - Выбор языка (`Auto` / `Russian (RU)` / `English (EN)` / `Ukrainian (UK)`).
  - Синхронизация таблетки и баннера расшифровки с темой xogram + 4 стиля (`Liquid Glass`, `Neon Glow`, `Solid Accent`, `Minimal Outline`), радиус скругления (`6–22px`), 5 анимаций баннера (`Soundwave Bars`, `Shimmer Glow`, `Pulse Rings`, `Matrix Spectrum`, `Static Minimal`).
  - Тумблер `Show plugin actions in message context menu` (**по умолчанию ВЫКЛ** — убирает мусор из ПКМ по сообщениям).

### 3.2. `xogram/ai/` — Офлайн Whisper и Chat AI
- Файлы: `local_whisper.{h,cpp}`, `chat_ai.{h,cpp}`, `ai_translator.{h,cpp}`.
- **Пайплайн речи**: `libavformat`/`libavcodec`/`libswresample` → 16 kHz mono float32 → `PreprocessSpeechPcm` (удаление DC offset, RMS/Peak нормализация, 250ms тишины по краям от обрезки первых/последних слов) → `whisper_full` (`WHISPER_SAMPLING_BEAM_SEARCH`, `beam_size=2`, `temperature=0.0`, `no_speech_thold=0.55`, `n_threads=2..8`).
- Поддерживает как голосовую запись (`TranscribeBytes` → мгновенная отправка текстом или вставка в поле по Shift+Click), так и расшифровку входящих голосовых (`TranscribeFile`).

### 3.3. `xogram/media/video_editor.{h,cpp}` — `xogram Motion` (NLE-видеоредактор)
- **100% без внешних CLI**: нативные `libavformat` / `libavcodec` / `libswscale` / `libswresample` + `Media::Audio::Track` (OpenAL).
- **Фичи**:
  - Живой предпросмотр видео до 960px + **живой синхронизированный звук** (`BuildPreviewWavBytes` смешивает A1 + A2 BGM + Meme Voice DSP в память и играет через `Media::Audio::Track`).
  - Настройки композиции (`Seq`): пресеты (`1080p`, `720p`, `Shorts 9:16`, `Square 1:1`, `Round 480`, `Sticker 512`) + ручные `W × H`, `24–60 FPS`, CRF `16–32`, заливка фона (`Black` / `Blurred BG` / `Dark Slate`).
  - Таймлайн с **киноплёнкой превью-кадров (filmstrip)** на V1, реальными PCM-вейвформами на A1/A2, инструментами `V` Select / `C` Razor / `R` Rate Stretch / `M` Markers, Undo/Redo.
  - Общий WYSIWYG рендер `RenderCompositeFrame` (Color/FX/Overdrive/RGB Split/Grain/Vignette/Transform/6 переходов/титры).
  - Кнопки **`Save…`** (на диск) и **`✈ Send to Friend`** (отправка прямо в чат или выбор друга через `Window::ShowChooseRecipientBox` — работает даже при запуске из главного меню!).
- **Что ещё докрутить в следующих итерациях (v2)**:
  - Магнитное прилипание (snap) к playhead и стыкам клипов с визуальной направляющей.
  - Многодорожечный оверлей `V2` (картинка-в-картинке, стикеры/PNG поверх видео) + ключевые кадры (keyframes) для Scale/Position/Opacity.
  - Аппаратное ускорение кодирования (NVENC / VAAPI fallback → libx264).

### 3.4. `xogram/studio/` — `xogram Canvas` (растровый фоторедактор)
- Файлы: `studio_window.{h,cpp}`, `studio_canvas.{h,cpp}`, `studio_document.{h,cpp}`, `studio_panels.{h,cpp}`, `studio_adjust.{h,cpp}`, `studio_select.{h,cpp}`, `studio_timeline.{h,cpp}`, `studio_widgets.{h,cpp}`, `studio_entry.{h,cpp}`.
- **Фичи**:
  - Слои, режимы наложения, маски, векторный текст/фигуры, симметрия, направляющие перспективы, анимация (WebM стикеры).
  - Pro-артборд: мягкая студийная тень, деликатная тёмная сетка прозрачности, 1px контур артборда, **пиксельная сетка при зуме >= 800%**, линейки (`Rulers`), живая **RGB-гистограмма**, `Crop` (пресеты соотношений + X/Y/W/H), `fx` Layer Styles (Drop Shadow / Outer Glow / Outline), Quick FX (Cut BG, Outline, Meme, Prism, VHS, Glow, PSX, Manga).
  - Кнопки **`Save…`** и **`✈ Send`** (отправка напрямую другу в Telegram через `Window::ShowChooseRecipientBox`).
- **Что ещё докрутить в следующих итерациях (v2)**:
  - Сглаживание кисти (Catmull-Rom / Lazy Brush stabilizer) + динамика кисти (scatter/jitter/texture) + градиентная карта (Gradient Map) и кривые (RGB Curves).
  - Неразрушающие (non-destructive) корректирующие слои и живые Layer Styles в стеке слоёв.

### 3.5. `xogram/net/` — Встроенный `tg-ws-proxy`
- Автозапуск и управление прокси прямо внутри клиента.

### 3.6. `xogram/notes/` — Встроенные Markdown-заметки
- Граф связей (непрозрачный, синхронизирован с темой), теги, напоминания, шаблоны, отправка в чаты.

---

## 4. Архитектурный план следующих крупных модулей (для следующих сессий)

### Модуль A: `xogram Music` — Встроенный кастомизируемый музыкальный плеер
**Папка**: `client/Telegram/SourceFiles/xogram/music/`  
**Жёсткое ограничение**: **никакого обхода DRM и подделки токенов** — только официальные OAuth/API, легальные потоки, локальные файлы и встроенное хранилище Telegram.

1. **Ядро аудио и DSP (`music_engine.{h,cpp}`, `music_eq.{h,cpp}`)**:
   - Декодер на встроенном `libavformat`/`libavcodec`/`libswresample` (MP3, FLAC, OGG/Opus, WAV, M4A, WebM) + ring-buffer вывод через OpenAL.
   - **10-полосный параметрический эквалайзер** (32 Hz – 16 kHz) с пресетами (Flat, Bass Boost, Vocal, Club, Rock, Lo-Fi, Custom) + Bass/Treble, Compressor, Crossfade, Speed/Pitch (Nightcore / Slowed+Reverb!).
   - **Плагинная система плеера**: Python/C++ хуки `MUSIC_TRACK_CHANGE`, `MUSIC_LYRICS_PROVIDER`, `MUSIC_DSP_PRESET`, `MUSIC_VISUALIZER` (интеграция с `xogram_plugins`).
2. **Коннекторы площадок (`music_sources.{h,cpp}`)**:
   - **Local & Telegram Audio**: сканирование локальных папок + все аудио из Избранного / чатов Telegram.
   - **SoundCloud**: официальный OAuth / публичные треки и плейлисты через легальный клиентский API / метаданные.
   - **Spotify**: официальный Spotify Web API (OAuth PKCE) для синхронизации библиотеки/плейлистов + воспроизведение превью / управление через Spotify Connect API.
   - **VK / Яндекс.Музыка**: авторизация через официальные OAuth-потоки пользователя (без подделки чужих клиентских ключей и без обхода DRM); синхронизация метаданных/плейлистов + привязка локальных/Telegram треков.
3. **Загрузка аудио в профиль Telegram и отправка другу (`music_telegram_bridge.{h,cpp}`)**:
   - **В профиль Telegram**: загрузка MP3/M4A с ID3-тегами и обложкой через `MTPaccount_SaveMusic` (если доступно в схеме TL текущей версии `tdesktop` v7.4.7 — проверить `mtproto/scheme.tl`!) либо публикация в канал/био-статус профиля.
   - **Отправка другу**: 1-клик `Window::ShowChooseRecipientBox` → `session->api().sendFiles(...)` с сохранением обложки, артиста и названия.
4. **Уникальная фича — Общие плейлисты `xogram` (Децентрализованный протокол `.xgpl`)**:
   - **Как сделать так, чтобы другие пользователи `xogram` видели красивый плейлист без нашего платного сервера?**
   - Плейлист сохраняется в компактный файл **`<name>.xgpl`** (JSON v1: название, описание, кастомная обложка base64/webp, тема оформления карточки, массив треков `{title, artist, duration, sourceType, externalUrl, tgDocRef / tgChannelMsgLink}`).
   - При отправке в чат: `xogram` прикрепляет `.xgpl` файл с человекочитаемой подписью (`🎵 xogram Playlist: <Название> (12 треков) · #xgpl`).
   - **В клиенте `xogram`**: парсер сообщений перехватывает `.xgpl` / `#xgpl` и рендерит прямо в чате **интерактивную стеклянную карточку плейлиста** (обложка, список треков, кнопки `▶ Play All`, `+ Save to Library`, `Fork`).
   - **В обычном Telegram**: отображается аккуратный список треков и прикреплённый файл — ничего не ломается!
5. **UI и визуализатор (`music_window.{h,cpp}`, `music_miniplayer.{h,cpp}`)**:
   - Полная синхронизация с `Xogram::Appearance` (Liquid Glass, цвета, радиусы, анимированный фон обложки).
   - Встроенный компактный док-плеер в сайдбаре Telegram + полноэкранный режим с FFT-визуализатором спектра и синхронными текстами песен (LRC).

---

### Модуль B: `xogram VoiceMod & Round Masks Studio` — Войсмод и AR-маски на кружочки
**Папка**: `client/Telegram/SourceFiles/xogram/voicemod/`

1. **VoiceMod DSP-движок для голосовых (`voicemod_dsp.{h,cpp}`, `voicemod_presets.{h,cpp}`)**:
   - Хук в `HistoryView::VoiceRecordBar` (перед отправкой OGG/Opus — прогон через `libavcodec` decode → float DSP chain → `libopus` encode, 100% офлайн).
   - **Модульный стек эффектов (собирай свои пресеты!)**:
     - Pitch Shift (`-12..+12` полутонов, WSOLA / phase-vocoder без изменения скорости речи!)
     - Formant Shift (мужской ↔ женский ↔ гном ↔ демон)
     - Ring Modulator (Robot / Cyber / Dalek)
     - Bandpass + Saturation (Radio / Walkie-Talkie / Megaphone / Telephone)
     - Schroeder Reverb + Stereo Delay (Cathedral / Cave / Bathroom / Slowed+Reverb)
     - Bitcrusher & Sample-rate Reducer (8-Bit / Glitch)
     - Bass Boost + Compressor + Soft Limiter (Studio Podcast / Safe Bass)
     - Auto-Pitch / Vibrato + 8D Spatial Auto-Pan
   - **Встроенный тестовый сэмпл**: короткая встроенная голосовая фраза (или 3-секундная запись с микрофона прямо в окне) → мгновенное **предпрослушивание любого пресета** через `Media::Audio::Track` перед добавлением в избранное!
2. **Эффекты и TikTok-маски на кружочки (`round_masks.{h,cpp}`, `mask_renderer.{h,cpp}`)**:
   - Хук в пайплайн записи/превью кружочка (`media/streaming/media_streaming_round_preview.cpp` и `media/media_video_encode.cpp`): обработка каждого видеокадра в реальном времени (`QImage` / OpenGL).
   - **Два слоя эффектов**:
     1. **Видеофильтры/шейдеры**: Cyberpunk Neon, VHS Retro, Thermal Vision, Anime Soft Glow, Pixelate/PSX, Glitch RGB Split, Dreamy Bokeh, B&W Noir, Comic Halftone, Sparkle Particles.
     2. **Наложения и AR-маски (`.xgmask` формат)**:
        - Формат пакета `.xgmask` (ZIP/JSON, готовый для шаринга между пользователями и будущего каталога масок!):
          - `manifest.json`: `id`, `name`, `author`, `version`, `anchor` (`forehead` / `eyes` / `nose` / `mouth` / `full_face` / `frame_overlay`), `scale`, `offsetX/Y`, `blendMode`, `colorFilter`, `animatedFps`.
          - `assets/`: PNG/WebP спрайты или спрайт-лист анимации.
        - **Трекинг лица (2 уровня)**:
          - Уровень 1 (быстрый, 0 доп. моделей): лёгкий детектор центра лица/кожи + авто-масштабирование и ручная подстройка якоря (мгновенный запуск на любом CPU).
          - Уровень 2 (точный, опционально): компактная ONNX-модель (~2 МБ, BlazeFace / YuNet + 5 точек: глаза, нос, рот) для точного поворота и слежения за головой как в TikTok/Instagram!
   - **Библиотека пресетов и предпросмотр**:
     - Встроенная галерея готовых пресетов голоса и масок + кнопка **«Предпросмотр»** на встроенном демо-сэмпле / живой веб-камере (для кружочков).
     - Кнопки **«Создать свой пресет / маску»**, **«Экспорт `.xgmask` / `.xgvoice`»** и **«Поделиться в чат»** (другой юзер `xogram` нажимает на файл в чате → открывается превью → кнопка «Добавить себе»).

---

## 5. Лог последних изменений (Changelog)

- **2026-12-14 (Порт на Telegram Desktop v7.5.3 + Story Music + yt-dlp 2-phase + Fake NFT Gifts Craft Studio + Cross-Platform Release Pipeline)**:
  - **Порт ядра `v7.4.7 → v7.5.3` (`client` ветка `xogram`)**:
    - Перенесены 645 коммитов апстрима (`News` tab, Story Music editor, WebRTC M159, единый `libtdesktop_rust.a`: `tlottie`, `wallet-engine`, `tinyasr`, `tinylid`, `tmath`, `tmarkdown`).
    - Ребейзнут `Telegram/lib_ui` (`xogram-v7.5.3`) поверх v7.5.3 с сохранением патчей AyuGram и Vulkan RHI.
    - Мигрированы все вызовы удалённого класса `Painter` → `QPainter` + `Ui::DrawTextLeft`/`Ui::DrawPixmapLeft`, адаптированы `Api::SendOptions::silent` (`std::optional<bool>`), удаление `Ui::Menu::ItemBase::action()`, и перенесены пер-пирные проверки панели реакций AyuGram в новый `history_view_reactions_selector_keyboard.cpp`.
    - В `scripts/build.sh` добавлены авто-кэшируемые секции `1c. tdesktop-rust` (`--ignore-rust-version`) и `1d. tg_owt` (WebRTC M159).
  - **Улучшение `yt-dlp` резолвера и интеграция xogram Music в Сторисы (`v7.5.3`)**:
    - В `xogram/music/music_resolver.{h,cpp}` добавлены `CleanTrackSearchQuery` (чистка VK-мусора `vk.com/...`, `[320kbps]`, `(prod. ...)`, дедупликация `Artist - Artist`), `DirectYtDlpUrlForTrack` (прямой fast-path для YT Music ID / SoundCloud URL) и `PickBestYtDlpCandidate` (отсеивает 30-секундные Go+ превью, лайв-стримы, замедленные/ремикс-версии и >20-минутные миксы через `SelectBestFullCandidate` + мягкий фолбек).
    - В `xogram/music/music_window.cpp` переписан `resolveAndCacheViaYtDlp` на 2-фазный пайплайн (`--flat-playlist --dump-single-json --playlist-end 5` → скоринг → прямое скачивание лучшего URL с 3-ступенчатым каскадом). Покрыто 14 юнит-тестами (`music_resolver_test.cpp`).
    - Добавлена функция `Xogram::Music::OpenStoryTrackPicker` и интеграция в `Editor::Paint::chooseAudioFile()` (`editor/editor_paint.cpp`): в редакторе сторис v7.5.3 открывается меню «Выбрать из xogram Music…» / «Выбрать аудиофайл с диска…» с поиском по Любимым, офлайн-кэшу, VK/плейлистам и онлайн-поиску, подтягиванием обложки, названия и исполнителя прямо на таймлайн и крутящуюся пластинку сторис.
  - **Локальный MTP mock-хук `HookStrategy.RESPOND` + Fake NFT Gifts & Craft Studio v2.0**:
    - Добавлена стратегия `HookStrategy.RESPOND` / `Xogram::Plugins::Filter::Respond` (`base_plugin.py`, `host.py`, `xogram_plugins.{h,cpp}`, `mtp_instance.cpp`), позволяющая плагинам короткозамыкать `pre_request_hook` локальным сериализованным TL-ответом без отправки запроса на сервер Telegram (0 реальных Stars).
    - Переписан `plugins/fake_nft_gifts_prank.plugin` v2.0: локальное хранилище `xogram_fake_nft_vault.json` (`schema_version=2`, с заделом под будущую видимость подарков и бейджей между клиентами xogram), пассивное кэширование реального каталога `TL_starGift` и настоящих TGS-атрибутов моделей/фонов/узоров, перехват `TL_payments_upgradeStarGift` (родное конфетти апгрейда Telegram!), `TL_payments_getCraftStarGifts` + `TL_payments_craftStarGift` (родная 3D-ковка Telegram 7.5.3 `star_gift_craft_animation` с сжиганием входов и крафтом `crafted=True` NFT!), `TL_payments_getUniqueStarGift`, `TL_payments_saveStarGift`, `TL_payments_toggleStarGiftsPinnedToTop`, команды `.gift`, `.nft`, `.craftpack`, `.mint` + кнопки в меню и настройках. Покрыто сквозным TL round-trip тестом в `tests/test_runtime.py`.
  - **Кроссплатформенность (Windows Portable + Linux AppImage + Self-Contained Arch + AUR)**:
    - `Telegram/CMakeLists.txt`: поддержка Windows MSVC (`whisper.lib` / `ggml*.lib` / `vulkan-1`) и Linux `.a`, кэшируемый `-DXOGRAM_WHISPER_INSTALL`.
    - `xogram_plugins.cpp`: авто-настройка `PYTHONHOME` для Windows Portable (`python_home/`) и AppImage (`../lib/python3.*`), поиск встроенного `python.exe`/`python3` для автономной работы плагинов и `tg-ws-proxy` без системного Python.
    - `music_account_sync.cpp`: полная детекция профилей браузеров на Windows (`%APPDATA%` / `%LOCALAPPDATA%`, включая `Network/Cookies` для Chromium ≥ 96) и macOS.
    - `music_window.cpp`, `converter.cpp`, `link_download.cpp`, `appearance_settings.cpp`: приоритетный поиск портативных `tools/yt-dlp(.exe)`, `tools/ffmpeg(.exe)` и встроенного Python рядом с бинарём.
    - Создан CI `.github/workflows/release.yml` (Windows x64 Portable `.zip` + Linux Universal AppImage в контейнере Rocky Linux 8 + `SHA256SUMS.txt`), скрипт `packaging/appimage/build-appimage.sh`, AUR PKGBUILD'ы (`packaging/arch/aur/xogram/` и `xogram-bin/`), самодостаточный Arch-пакет (`packaging/arch/bundle-libs.py`), новый не-ИИ `README.md` с ретина-баннером и скриншотами.

- **2026-12-07 (Двухкомпонентная архитектура `xogram-music-api` на NL VPS + `PlaybackResolver` и `Wave` в клиенте)**:
  - **Сервер `server/xogram-music-api/` (Go 1.27 + SQLite WAL, статический бинарь 12 МБ, ~10 МБ RAM на NL VPS)**:
    - Развёрнут под системным юзером `xogram-music`, `systemd` (`MemoryHigh=384M`, `MemoryMax=512M`, `TasksMax=128`), слушает `127.0.0.1:8780`, наружу через существующий Caddy `https://<your-vps-host>:2096/xogram-music/*` (без касания 443/tcp, 3x-ui и остальных контейнеров).
    - Эндпоинты: `GET /v1/search` (Deezer + iTunes + LRCLIB + MusicBrainz параллельно, 3s таймаут на провайдера, кэш только `ok`+непусто, `ETag`/`304`), `GET /v1/suggest`, `GET /v1/lyrics` (LRCLIB `.lrc`), `POST/GET/PATCH /v1/imports` (асинхронные возобновляемые джобы, парсеры `.m3u/.m3u8/.pls/.json/.txt/.csv` вкл. UTF-16LE/BE BOM, 4 МБ кап, `TrackMatcher` ISRC → `SearchRanker` с 3–5 кандидатами на `review`), `POST /v1/wave` (`seeds`/`now`/`queue`, `mood`, `language: any|ru|foreign`, `excludes` до 100, ListenBrainz + Last.fm + Deezer Related).
    - Модуль `internal/ranker` покрыт 25 юнит-тестами (`Artist - Title`, `Title - Artist`, `ё/е`, `(Official Video)`, штрафы за мусор только при отсутствии слова в запросе, дедупликация по ISRC и `±3s`).
  - **Тонкий клиент `xogram` (`xogram/music/music_resolver.{h,cpp}`, `music_taste.{h,cpp}`, `music_api_client.{h,cpp}`, `music_window.cpp`)**:
    - **`PlaybackResolver` (`SelectBestFullCandidate`)**: строго **запрещает** молчаливое воспроизведение 30-секундных превью и голосовых (`voice`), жёстко отбрасывает `<45с` для треков `>60с` и мусор (`cover/slowed/live/remix/minus`), кэширует связки `CanonicalTrack -> PlayableSource` в локальном SQLite WAL (`music_state.db`). Если полный файл не найден — честно пишет «Полная версия не найдена» и показывает отдельную явную кнопку `▶ Превью 30с`.
    - **UI поиска и волны**: дебаунс 300 мс + `search_generation_id` + отмена устаревших запросов, вкладки `Все (TopResult) | Треки | Артисты | Альбомы | Плейлисты | По тексту`, `📜 Текст` (LRCLIB), `⚡ Smart Import (Server Review)`, `🌊 Моя волна`, `📻 Радио по треку` (с сохранением `context_queue`), `TasteProfile` (SQLite WAL), preload за 15–20 с до конца трека, автодогрузка очереди при `<=3` треках и мгновенный `👎 Дизлайк` (`dropDisliked` с разбором коллабов и защитой `queued: true`).
    - 9/9 нативных C++ юнит-тестов (`music_resolver_test.cpp`) пройдены.
- **2026-12-06 (Noverplay-style мультипровайдерный поиск и стриминг в `xogram Music Hub`)**:
  - **Единый параллельный поиск по всем источникам (`xogram/music/music_window.cpp`, `music_engine.{h,cpp}`)**:
    - Вкладка `Discover & Wave` получила панель фильтров провайдеров **`SOURCE: All | TG | SoundCloud | Yandex | Deezer | Local`** и живые счётчики (`N TG · N SC · N YM · N DZ`).
    - Один запрос параллельно ищет в Telegram Global Music, **SoundCloud API v2** (по пользовательскому `client_id`), **Yandex Music API** (по пользовательскому OAuth-токену) и публичном каталоге **Deezer**.
  - **Полноформатный стриминг с дисковым кэшированием (`cWorkingDir()/xogram/music/cache/`) и полным EQ/визуализатором (0% DRM-обхода!)**:
    - **SoundCloud**: резолв `media.transcodings[]` (приоритет `progressive` MP3, автоматический fallback на последовательную сборку сегментов `HLS .m3u8`) → воспроизведение через `libavformat` + 10-band EQ + OpenAL + `ClickSeekBar` + `⬇ Download` + `★ Profile`.
    - **Yandex Music**: строго незашифрованные MP3/AAC потоки (`tracks/<id>/download-info` → XML-дескриптор → MD5-подпись; **без `encraw` / без обхода DRM**) + кнопка **`❤ Sync Likes`** для импорта лайков в плейлист `❤ Yandex Likes`.
    - **Универсальный импорт плейлистов по URL (`🌐 Import URL (SC / Yandex / Deezer)`)**: авто-определение ссылки (`soundcloud.com` с батч-гидратацией `/tracks?ids=...`, `music.yandex.ru/users/.../playlists/...` и `/playlists/<uuid>`, `deezer.com/playlist/<id>`).
    - **Кросс-девайс `.xgpl` и умный фоллбек**: в `.xgpl` сохраняется `providerTrackId` и `source`; при воспроизведении трека из `.xgpl`, CSV или `Artist Card` сначала проверяется локальный файл / прямой провайдер (`SoundCloud` / `Yandex`), затем Telegram Global Music, затем умный поиск по подключённым провайдерам и только в крайнем случае — официальный 30-сек превью.
- **2026-12-06 (Live EQ в OpenAL + Dotify Music Hub + Live FX-сегменты в голосовых)**:
  - **Живой 10-полосный EQ + реальный спектр на всех треках Telegram (`media/audio/media_audio_loaders.cpp`, `xogram/music/music_engine.{h,cpp}`)**:
    - Врезка `ProcessLiveSongPcm16(...)` прямо перед `alBufferData(...)` в нативном OpenAL-стримере Telegram для `AudioMsgId::Type::Song`: все 10 полос Peaking Biquad EQ (32 Гц – 16 кГц), Bass Boost, Reverb, 8D Spatial и Speed теперь **реально обрабатывают звук любой песни в Telegram в реальном времени** (<50 мс при смене слайдера через мгновенный пере-буфер на текущей миллисекунде) + отдают реальный 24-полосный Goertzel-спектр в визуализатор!
  - **Dotify-апгрейд `xogram Music Hub` (`xogram/music/music_window.cpp`)**:
    - Кастомный **`ClickSeekBar`** (клик в любую точку полосы мгновенно перематывает трек + плавный drag-scrub, круглый хендл с подсветкой при наведении).
    - Кнопка **`⬇ Download`** (в транспорт-баре и на списке треков) — скачивание играющего/выбранного Telegram-трека файлом на диск, копирование локальных файлов или загрузка превью.
    - **Карточки артистов (`👤 Artist`) + глобальный поиск каталога**: легальный публичный `Deezer Public API` (без API-ключей и без обхода DRM!) — фото артиста, фан-база, альбомы, Топ-25 треков; при нажатии Play/Download сначала ищется полная версия в Telegram (`MTPmessages_SearchGlobal`), иначе проигрывается официальный 30-сек превью.
    - **Легальный импорт библиотек и кросс-девайс `.xgpl`**: импорт из `.xgpl`, **Exportify/Spotify `.csv`**, **`.m3u/.m3u8`**, **`.txt`** (`Artist - Title`) и публичных ссылок **Deezer Playlist URL** (`api.deezer.com/playlist/<id>`) + `⚡ Match in TG` для авто-гидратации на втором устройстве.
    - **Оптимизация UI**: 0% нагрузки визуализатора на паузе, батч-обновление списков (`setUpdatesEnabled(false/true)`), чистый современный стиль.
  - **Live FX-сегменты при записи голосового (`xogram/voicemod/`, `history_view_voice_record_bar.{h,cpp}`)**:
    - Опциональный режим **`Live FX segments`** (вкл/выкл в окне VoiceMod): нажатие на таблетку **`🎙 FX`** во время записи ГС фиксирует точную временную отметку (`_recordingSamples / 48000`); участки с выключенным эффектом остаются 100% чистым голосом, а включённые участки обрабатываются выбранным эффектом с плавным 15 мс кроссфейдом на стыках (без щелчков).
- **2026-12-06 (UX Overhaul Pass 1 & Pass 2 — ребрендинг, интеграция в Telegram, Multi-Track NLE и Music Hub)**:
  - **Ребрендинг и чистка меню**:
    - Полностью убрано `AyuGram Desktop` из футера левого меню (`xogram` → `https://t.me/xogramo`) и lang-строк (`xogram_branding.cpp`), с честной подписью `Based on AyuGram Desktop & Telegram Desktop` в настройках (`settings_main.cpp`).
    - Из левого сайдбара убраны `Command Palette`, `xogram Music` и `VoiceMod & Round Masks` — перенесены в `xogram preferences`; `Command Palette (Ctrl+Shift+P)` сделана отключаемым тумблером (по умолчанию **OFF**).
  - **Встроенный `VoiceMod & Round Masks` (`xogram/voicemod/`)**:
    - Переделан из отдельного окна в нативный **`Ui::GenericBox` внутри Telegram** + компактная плавающая таблетка **`🎙 FX` / `🎭 Mask`** прямо рядом с панелью записи голосового и кружочка (ЛКМ — мгновенно вкл/выкл, `⚙`/ПКМ — выбор пресета).
    - Расширено до **21 пресета голоса** и **16 масок на кружочки** + запись **3 секунд своего реального голоса с микрофона** (`Media::Capture::instance()`) прямо в окне для предпрослушивания любого эффекта на живом голосе!
  - **Drag-and-Drop и отправка внутри окна (`xogram/ui/in_window_peer_picker.{h,cpp}`)**:
    - Исправлен Drag-and-Drop в **`xogram Canvas`** (картинки добавляются как новый слой, `.ora/.kra/.psd` открываются как проект) и **`xogram Motion`** (видео/аудио/картинки + `Shift+Drop` для PiP-видео).
    - Диалог выбора чата/друга при отправке из `Canvas` и `Motion` теперь открывается **модально внутри самого редактора** (`PickRecipientInWindow`), не перехватывая фокус главного окна на `niri`.
  - **`xogram Motion v3` — Smart Multi-Track NLE + CapCut UX (`xogram/media/video_editor.cpp`)**:
    - Динамические дорожки **`V1..Vn`** (с `👁` видимостью и `+ V`) и **`A1..An`** (с `M` Mute / `S` Solo и `+ A`) в прокручиваемом таймлайне.
    - **Умный мульти-трековый парсер (`ProbeAudioStreamsNative`)**: при импорте/дропе видео с несколькими аудиодорожками (например OBS-запись с 3 дорожками: игра + микрофон + Discord) автоматически создаются дорожки `A1..AN` с реальными именами и независимыми волноформами, перетаскиванием, обрезкой, нарезкой Razor и микшированием на превью и рендере.
    - Полноценный **PiP (картинка в картинке) для видео и мемов** на дорожках `V2..Vn` (`+ PiP`).
    - **20 настраиваемых CapCut-эффектов** в наглядной 2-колоночной плитке со слайдером интенсивности (`Glitch RGB`, `Shake`, `Zoom Pulse`, `Flash Beat`, `VHS 90s`, `Cyber Neon`, `Thermal`, `8-Bit`, `Dream Glow`, `Comic`, `Mirror X/4×`, `Negative` и др.).
  - **Интегрированный `xogram Music Hub` (`xogram/music/`, `media/player/media_player_widget.cpp`)**:
    - Встроен прямо в Telegram (`Ui::GenericBox` 760px) и **открывается кликом по названию трека в верхнем плеере Telegram** (и из настроек `xogram preferences`).
    - **Живая 2-сторонняя синхронизация с `Media::Player::instance()`**: сразу видит играющий в Telegram трек, управляет Play/Pause/Prev/Next/Seek, рисует живой визуализатор и даёт 1-клик **`★ Profile`** (закрепление играющего трека в профиль Telegram через `savedMusic().save`).
    - **5 Spicetify-скинов** (`Theme Sync`, `Spotify Dark`, `Liquid Glass`, `Apple Blur`, `Neon Cyber`), живой поиск музыки по всему Telegram (`MTPmessages_SearchGlobal` + `MTP_inputMessagesFilterMusic`), **Умное Радио / Волна (`🔥 My Wave`, `🌙 Chill`, `⚡ Phonk/Gym`, `🎧 Focus`, `🎯 Similar`)**, `.xgpl` плейлисты, 10-полосный EQ и официальное подключение аккаунтов через локальный OAuth2 callback (`Spotify`, `VK`, `Yandex Music`, `SoundCloud`, `YouTube` — без обхода DRM и подделки токенов).
- **2026-12-06 (Этапы 1–4 — полный цикл)**:
  - **Этап 1**:
    - Собран и статически слинкован `whisper.cpp` с **Vulkan GPU** (`libggml-vulkan.a`, локальные `SPIRV-Headers` в `deps/spirv-headers-install`, авто-fallback на CPU + тумблер `Whisper GPU Acceleration (Vulkan)` в `Appearance & Glass → Voice & Menus`).
    - Создан единый движок стилизации `ResolveUiSurfaceTheme` + `PaintThemedSurface` и применён ко всем окнам/меню `xogram`: `TranscribePill`, `VoiceTranscribeBanner`, кнопка `Aa`, `Command Palette`, `Universal Converter`, `tg-ws-proxy` Box, `Sticker Pack Studio`.
  - **Этап 2**:
    - **`xogram Motion v2`**: дорожка оверлеев **`V2`** (PNG/стикеры/мемы с перетаскиванием, ресайзом и инспектором), **магнитный Snap (`🧲 Snap`)** с вертикальной направляющей, **Motion Keyframes (`Start → End`)** со smoothstep easing, настоящая отправка **Telegram Round Video Note** (`sendVoiceMessage(..., round=true)`).
    - **`xogram Canvas v2`**: мягкий **стабилизатор кисти (`Smooth`) включён по умолчанию** (`xogram/editor/tools.h`), сетка композиции **Rule-of-Thirds (`3×3`)** на холсте и в шапке документа.
  - **Этап 3 — `xogram VoiceMod & Round Masks Studio` (`xogram/voicemod/`)**:
    - 14 встроенных пресетов голоса + модульный DSP-конструктор (гранулярный Pitch Shift, Formant, RingMod Robot, Radio, Megaphone, Schroeder Reverb, Echo, Bass, 8-Bit, Vibrato, 8D) + встроенный демо-сэмпл для предпрослушивания + `.xgvoice` экспорт/импорт/шаринг + авто-обработка исходящих OGG/Opus голосовых.
    - 12 реалтайм видеофильтров + 10 AR-масок (включая загрузку своих PNG/WebP) + сглаженный авто-трекинг лица + живой 30 FPS превью-кружочек + `.xgmask` экспорт/импорт/шаринг + врезка в `RoundVideoRecorder` (превью + H.264 запись).
  - **Этап 4 — `xogram Music` (`xogram/music/`)**:
    - Встроенный кастомизируемый плеер на `libavcodec` + OpenAL, **10-полосный параметрический Biquad EQ** (32 Hz – 16 kHz, 8 пресетов) + Speed (Slowed/Nightcore), Reverb, Bass, 8D.
    - Живой **24-полосный реальный аудио-визуализатор** (Goertzel-спектр, 4 режима: Neon Bars, Mirror Spectrum, Wave Ribbon, Circular Pulse).
    - Загрузка локального трека **в профиль Telegram** (`MTPaccount_SaveMusic` через Saved Messages), импорт музыки из профиля Telegram, 1-клик отправка трека другу.
    - Децентрализованные общие плейлисты **`.xgpl`** (экспорт/импорт/шаринг в чат + `🎵 Open xogram Playlist (.xgpl)` прямо в ПКМ по сообщению!).
    - Легальные коннекторы сервисов (Telegram Profile, VK, SoundCloud, Spotify, Yandex Music — официальный OAuth и публичные ссылки без обхода DRM).
- **2026-12-04**:
  - По умолчанию скрыты пункты плагинов из ПКМ по сообщениям (`voiceUi.showPluginMessageMenu = false`) + добавлен тумблер в `Appearance & Glass → Voice & Menus`.
  - Усилена офлайн-расшифровка `LocalWhisper`: новая модель по умолчанию **`ggml-small-q5_1.bin` (182 МБ)**, добавлен выбор `Base / Small / Large-v3-Turbo` и языка (`Auto / RU / EN / UK`), добавлены RMS/Peak-нормализация, 250ms padding по краям и Beam Search (`beam_size=2`).
  - Добавлена полная кастомизация дизайна и анимаций таблетки/баннера расшифровки (`Voice & Menus`: синхронизация с темой, 4 стиля, радиус, 5 анимаций).
  - Улучшен **`xogram Motion`**: добавлено живое синхронизированное воспроизведение звука (`Media::Audio::Track` + микс A1/A2/DSP), киноплёнка превью-кадров (filmstrip) на таймлайне, превью до 960px, кнопки `Save…` и `✈ Send to Friend` (работают из любого меню через `ShowChooseRecipientBox`).
  - Улучшен **`xogram Canvas`**: pro-сетка прозрачности, мягкая студийная тень, контур артборда, пиксельная сетка >= 800%, кнопка `✈ Send` другу в шапке и меню.
  - Создан этот архитектурный журнал (`docs/ARCHITECTURE_JOURNAL.md`).
