# xogram Music — карта файлов и строк кода

Актуально для коммита клиента `ae736adf5c` (ветка `xogram`).  
Весь код музыкального плеера изолирован в `client/Telegram/SourceFiles/xogram/music/` (4 файла, 4713 строк) плюс 5 точечных врезок в upstream `tdesktop` / `AyuGram` и запись в `CMakeLists.txt`.

---

## 1. Ядро плеера, DSP, кэш и `.xgpl`

### `client/Telegram/SourceFiles/xogram/music/music_engine.h` (147 строк)
| Строки | Символ / блок | Назначение |
|---|---|---|
| L18–30 | `enum class TrackSource`, `SourceBadge`, `SourceColor` | Типы источников (`LocalFile`, `TelegramProfile`, `SoundCloud`, `Spotify`, `VkMusic`, `YandexMusic`, `WebLink`, `YouTube`, `Audius`) и их бейджи/цвета |
| L32–45 | `struct MusicTrack` | Модель трека (`id`, `title`, `artist`, `album`, `durationSec`, `source`, `localPath`, `externalUrl`, `coverPath`, `coverUrl`, `artistId`, `providerTrackId`) |
| L47–55 | `struct MusicPlaylist` | Плейлист (метаданные, цвет, `coverBase64`, список треков) |
| L57–64 | `struct ServiceConnection` | Подключённый сервис (`id`, `name`, `authUrl`, `connected`, `accountLabel`, `token`) |
| L66–86 | `enum class VisualizerStyle`, `struct EqualizerConfig` | Конфиг 10-полосного EQ, Speed, Reverb, Bass, 8D, громкости, визуализатора и скина |
| L88–93 | `struct MusicSettings` | Полное состояние модуля (`library`, `playlists`, `services`, `eq`) |
| L95–145 | Публичный API `Xogram::Music` | `Init`, `Current`, `Save`, `MusicCacheDir`, `ServiceToken`, `ProbeAudioTrack`, `.xgpl` / `.csv` / `.m3u` импорт-экспорт, `ProcessLiveSongPcm16`, `RenderTrackForPlayback` |

### `client/Telegram/SourceFiles/xogram/music/music_engine.cpp` (962 строки)
| Строки | Символ / блок | Назначение |
|---|---|---|
| L41–49 | `MusicDir()`, `ConfigPath()` | Путь к `<workdir>/xogram/music/library.json` |
| L51–122 | `SerializeTrack/DeserializeTrack`, `SerializePlaylist/DeserializePlaylist` | Сериализация треков и плейлистов в JSON (включая `providerTrackId`, без утечки локальных путей при portable-экспорте) |
| L124–133 | `DefaultServices()` | Список сервисов (`telegram`, `spotify`, `vk`, `yandex`, `soundcloud`, `youtube`) |
| L145–194 | `EnsureLoaded()` | Загрузка `library.json` при первом обращении |
| L199–234 | `struct Biquad` | Peaking Biquad-фильтр (RBJ Audio EQ Cookbook) для каждой из 10 полос |
| L238–266 | `SourceBadge()`, `SourceColor()` | Текстовые бейджи (`LOCAL`, `TG`, `SC`, `YM`, `AUDIUS`, …) и цвета |
| L268–291 | `Init()`, `Current()`, `MusicCacheDir()`, `ServiceToken()` | Доступ к настройкам, директории кэша `<workdir>/xogram/music/cache/` и токенам сервисов |
| L293–336 | `Save()` | Атомарное сохранение `library.json` через `QSaveFile` |
| L338–382 | `ProbeAudioTrack()` | Чтение тегов (`title`, `artist`, `album`, `duration`) локального файла через `libavformat` |
| L384–417 | `BuiltInEqPresetNames()`, `ApplyEqPreset()` | Встроенные пресеты эквалайзера (`Flat`, `Bass Boost`, `Vocal`, `Club`, `Rock`, `Lo-Fi`, `Slowed + Reverb`, `Nightcore`) |
| L419–466 | `ExportPlaylistXgpl()`, `ImportPlaylistXgpl()`, `FormatPlaylistCaption()` | Децентрализованный формат плейлистов `.xgpl` и подпись для отправки в чат |
| L468–656 | `RenderTrackForPlayback()` | Декодирование аудио (`libavformat`/`libavcodec`/`libswresample`), применение 10-band EQ + Bass + Reverb + 8D + Speed, расчёт 24-полосного спектра и сборка WAV-буфера для `Media::Audio::Track` (OpenAL) |
| L660–715 | `struct LiveDspState`, `BumpLiveEqRevision()` | Потокобезопасное состояние живого DSP для OpenAL-потока Telegram |
| L717–824 | `ProcessLiveSongPcm16()`, `CurrentLiveSpectrum()` | **Живой 10-band EQ + Bass/Reverb/8D** прямо в PCM-потоке песен Telegram + 24-полосный Goertzel-спектр |
| L832–960 | `ImportPortablePlaylistFile()` | Легальный импорт плейлистов из `.xgpl`, Exportify/Spotify `.csv`, `.m3u/.m3u8` и `.txt` (`Artist - Title`) |

---

## 2. UI плеера и интеграция с музыкальными сервисами

### `client/Telegram/SourceFiles/xogram/music/music_window.h` (36 строк)
| Строки | Символ / блок | Назначение |
|---|---|---|
| L26–30 | `OpenPlayer(show, initialTab, importXgplPath)` | Открытие встроенного окна `xogram Music` (`Ui::GenericBox`, 780px) |
| L32–34 | `FillMessageMenu(menu, item)` | Пункт ПКМ для `.xgpl` файлов в чатах |

### `client/Telegram/SourceFiles/xogram/music/music_window.cpp` (3568 строк)

#### Виджеты, скины и Telegram-утилиты
| Строки | Символ / блок | Назначение |
|---|---|---|
| L95–194 | `SkinColors`, `ResolveSkinColors()`, `HubStyleSheet()` | 5 скинов (`Theme Sync`, `Spotify Dark`, `Liquid Glass`, `Apple Blur`, `Neon Cyber`) |
| L196–260 | `ShowToast()`, `SendFileWithCaptionToFriend()`, `UploadAudioToTelegramProfile()` | Тосты, отправка файлов/плейлистов другу и загрузка трека в профиль Telegram (`savedMusic`) |
| L262–367 | `class ClickSeekBar` | Кастомный ползунок перемотки: клик в любую точку + drag-scrub |
| L369–528 | `class HeroVisualizerWidget` | Карточка текущего трека (обложка + 4 режима 24-полосного визуализатора) |
| L529–551 | `struct TelegramTrackRef`, `struct CatalogTrackRef` | Внутренние структуры результатов поиска (включая `trackAuthorization` для SoundCloud) |
| L554–730 | `class MusicHubWidget` (конструктор, транспорт-бар, подписка на `Media::Player::instance()`) | Главный виджет хаба, живая 2-сторонняя синхронизация с нативным плеером Telegram |

#### Вкладки интерфейса
| Строки | Метод | Назначение |
|---|---|---|
| L747–894 | `buildMainTab()` | Вкладка `Discover & Wave`: поиск, чипы `SOURCE: All \| TG \| SoundCloud \| Yandex \| Audius \| Deezer 30s \| Local`, полоса `WAVE`, список треков и кнопки действий |
| L896–979 | `buildArtistTab()` | Вкладка `Artist`: поиск и карточка артиста (аватар, фан-база, Топ-25 треков) |
| L981–1112 | `buildPlaylistsTab()` | Вкладка `Playlists`: управление плейлистами, `Import File`, `Import URL (SC / Yandex / Deezer)`, `Match in TG`, `Export .xgpl`, `Share` |
| L1114–1221 | `buildEqTab()` | Вкладка `EQ & FX`: 10 вертикальных слайдеров EQ, пресеты, выбор визуализатора, Speed / Bass / Reverb / 8D |
| L1223–1329 | `buildServicesTab()`, `rebuildServicesUi()`, `connectOfficialService()` | Вкладка `Services`: ввод SoundCloud `client_id` / Yandex OAuth-токена (с авто-очисткой префиксов `OAuth ` и `client_id=`), кнопка `❤ Sync Likes` |
| L1331–1349 | `applyEqLiveNow()` | Мгновенное (<50 мс) применение EQ к играющему Telegram- или локальному треку |

#### Интеграция с музыкальными сервисами — поиск и парсинг
| Строки | Метод | Сервис / назначение |
|---|---|---|
| L1351–1368 | `updateSearchStatus()` | Живые счётчики `N TG · N SC · N YM · N AU · N DZ` |
| L1370–1399 | `makeSoundCloudRequest()`, `makeMediaDownloadRequest()`, `makeYandexRequest()` | HTTP-заголовки (`Origin`/`Referer` для SoundCloud API v2, `Accept: */*` для CDN, `Authorization: OAuth` для Яндекса) |
| L1401–1424 | `hasOpenFullSoundCloudStream()` | Отсев заблокированных (`blocked`/`BLOCK`) и 30-сек Go+ (`snipped`) треков SoundCloud |
| L1426–1502 | `parseSoundCloudTrackObj()`, `parseAudiusTrackObj()`, `parseYandexTrackObj()` | Парсеры JSON-ответов SoundCloud, Audius и Yandex Music |
| L1504–1526 | `runUnifiedSearch()` | Параллельный поиск по Telegram, Audius, Deezer, SoundCloud и Yandex Music |
| L1528–1553 | `searchAudius()` | `GET https://api.audius.co/v1/tracks/search` (полные MP3 без ключей) |
| L1555–1592 | `searchSoundCloud()` | `GET https://api-v2.soundcloud.com/search/tracks` (`limit=50`, `access=playable`, фильтр полных открытых потоков) |
| L1594–1627 | `searchYandexMusic()` | `GET https://api.music.yandex.net/search?type=track` |
| L1629–1680 | `searchTelegramMusic()` | `MTPmessages_SearchGlobal` с фильтром `MTP_inputMessagesFilterMusic()` |
| L1682–1793 | `searchPublicCatalog()`, `loadArtistByName()`, `loadArtistById()` | Публичный каталог и карточки артистов через `api.deezer.com` |

#### Импорт плейлистов по URL и синхронизация лайков
| Строки | Метод | Сервис / назначение |
|---|---|---|
| L1810–1831 | `importPlaylistByUrl()` | Автоопределение провайдера по URL (`soundcloud.com`, `music.yandex.*`, `deezer.com`) |
| L1833–1909 | `importSoundCloudPlaylistUrl()` | `api-v2.soundcloud.com/resolve` + батч-гидратация неполных треков через `/tracks?ids=...` |
| L1911–1962 | `importYandexPlaylistUrl()` | `/users/<login>/playlists/<kind>` и `/playlist/<uuid>` |
| L1964–2046 | `syncYandexUserLikes()` | `/account/status` → `/users/<uid>/likes/tracks` → `POST /tracks` → плейлист `❤ Yandex Likes` |
| L2048–2092 | `importDeezerPlaylistUrl()` | `api.deezer.com/playlist/<id>` |

#### Стриминг, кэширование и воспроизведение
| Строки | Метод | Назначение |
|---|---|---|
| L2094–2145 | `refreshCombinedList()` | Отрисовка объединённого списка с учётом активного фильтра `SOURCE` |
| L2147–2184 | `syncFromTelegramPlayer()` | Синхронизация метаданных, позиции и прогресса с `Media::Player::instance()` |
| L2186–2378 | `playCatalogTrackSmart()`, `playSmartProviderFallback()`, `playPublicPreviewUrl()` | Умный фоллбек для `Artist Card` / `.xgpl` / `.csv` / `[DZ 30s]`: `TG → Yandex → SoundCloud (full) → Audius (full) → 30s preview` |
| L2394–2505 | `downloadHlsToFile()` | Скачивание SoundCloud HLS `.m3u8` (с парсингом `#EXT-X-MAP:URI="..."` для fMP4 AAC) в дисковый кэш |
| L2507–2694 | `resolveAndCacheSoundCloud()` | Резолв `/tracks/<id>`, выбор и перебор всех полных (`!snipped`) `transcodings` с `&track_authorization=...`, кэш `sc_<id>.{mp3,m4a,ogg}` |
| L2696–2764 | `resolveAndCacheAudius()`, `playAudiusTrack()`, `downloadAudiusTrack()` | Стриминг и сохранение полных MP3 из `api.audius.co/v1/tracks/<id>/stream` (`au_<id>.mp3`) |
| L2766–2799 | `playSoundCloudTrack()`, `downloadSoundCloudTrack()` | Воспроизведение и сохранение треков SoundCloud |
| L2801–2937 | `resolveAndCacheYandex()`, `playYandexTrack()`, `downloadYandexTrack()` | Незашифрованные MP3/AAC Яндекса (`/tracks/<id>/download-info` → XML → MD5-подпись, без `encraw`/DRM; кэш `ym_<id>.mp3`) |
| L2939–3148 | `playSelectedRow()`, `openArtistCardForSelectedRow()`, `download*()`, `playSelectedPlaylistTrack()` | Действия по выбранной строке, скачивание и кросс-девайс воспроизведение `.xgpl` |
| L3150–3217 | `startSmartWave()`, `advanceWave()` | Умное радио / Волна по всем загруженным источникам |
| L3219–3286 | `startLocalTrack()`, `togglePlayPause()`, `playNext()`, `playPrevious()` | Запуск декодированного трека через `RenderTrackForPlayback` + автоочистка битого кэша |
| L3288–3377 | `pinActiveTrackToProfile()`, `pinSelectedRowToProfile()`, `addSelectedRowToPlaylist()` | Закрепление любого трека (включая SC/YM/Audius) в профиль Telegram и добавление в плейлисты |
| L3379–3446 | `onTick()`, `refreshPlaylists()`, `refreshPlaylistTracks()`, `syncEqUi()` | 40 мс тик визуализатора (0% CPU на паузе) и синхронизация UI |
| L3528–3566 | `OpenPlayer()`, `FillMessageMenu()` | Экспортируемые точки входа модуля |

---

## 3. Точки врезки в upstream Telegram Desktop / AyuGram

| Файл (`client/Telegram/...`) | Строки | Что делает врезка |
|---|---|---|
| `CMakeLists.txt` | L178–181 | Подключает 4 файла `xogram/music/*` в сборку цели `Telegram` |
| `SourceFiles/media/audio/media_audio_loaders.cpp` | L14, L288–295 | Врезка `Xogram::Music::ProcessLiveSongPcm16(...)` прямо перед `alBufferData(...)` для живого EQ и спектра на всех песнях Telegram |
| `SourceFiles/media/player/media_player_widget.cpp` | L39, L543 | Клик по названию трека в верхнем плеере Telegram открывает `xogram Music Hub` |
| `SourceFiles/ayu/ui/settings/settings_main.cpp` | L33, L151–155 | Пункт `xogram Music` внутри `Settings → xogram preferences` |
| `SourceFiles/history/view/history_view_context_menu.cpp` | L134, L2051 | Пункт `🎵 Open xogram Playlist (.xgpl)` в контекстном меню сообщений |
| `SourceFiles/xogram/ui/command_palette.cpp` | L27, L296 | Команда открытия `xogram Music` из Command Palette (`Ctrl+Shift+P`) |
