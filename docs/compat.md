# Совместимость плагинов exteraGram

Проанализировано уникальных плагинов: **388** (статически, код не запускался).

| Уровень | Что значит | Плагинов |
|---|---|---|
| 1 | Только хуки/настройки/сообщения — должны работать как есть | 20 (5%) |
| 2 | Загружаются, но часть функций использует Android UI или ещё не реализованное API | 163 (42%) |
| 3 | Основаны на Xposed-хуках Java-методов — нужен порт | 205 (52%) |

## Подробно

| Плагин | id | Ур. | Хуки | Android/Java | Не реализовано |
|---|---|---|---|---|---|
| Beszel Stats | `beszel_stats` | 1 | add_on_send_message_hook, create_settings | — | — |
| BirthdayTime | `birthday_time` | 1 | add_on_send_message_hook, create_settings | — | — |
| DateTimer | `date_timer_rn` | 1 | add_on_send_message_hook, create_settings | — | — |
| DotaStats | `dotastats` | 1 | add_on_send_message_hook, create_settings | — | — |
| gender-oriented library | `genderlib` | 1 | add_on_send_message_hook, create_settings | — | — |
| Gift Parser | `gift_parser` | 1 | add_on_send_message_hook, create_settings | — | — |
| HTML Formatter | `html_formatter` | 1 | add_on_send_message_hook, create_settings | — | — |
| Info Block | `info_block` | 1 | add_on_send_message_hook, create_settings | — | — |
| Kangel Plugins Manager | `kangel_plugins_manager` | 1 | — | — | — |
| LongQuoteAuto | `long_quote_auto` | 1 | add_on_send_message_hook, create_settings | — | — |
| Modrinth Search | `shareui_modrinth` | 1 | add_on_send_message_hook, create_settings | — | — |
| Nowfy | `nowfy` | 1 | — | — | — |
| Quote-Converter | `quote_message_converter` | 1 | add_on_send_message_hook, create_settings | — | — |
| Song Linker | `songlinker` | 1 | add_on_send_message_hook, create_settings | — | — |
| Spam | `spam_troll` | 1 | add_on_send_message_hook, create_settings | — | — |
| text-to-speech | `tailed-tts` | 1 | add_on_send_message_hook, create_settings | — | — |
| Token Guard | `token_guard` | 1 | add_on_send_message_hook, create_settings | — | — |
| YeStyle | `yestyle` | 1 | add_menu_item, add_on_send_message_hook, create_settings | — | — |
| Автоматическая подпись к сообщению | `auto_advanced` | 1 | add_on_send_message_hook, create_settings | — | — |
| Управление участниками | `user_manager` | 1 | add_menu_item, create_settings | — | — |
| Account Age Checker | `account_age_checker` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui, org.telegram.ui.ActionBar | — |
| AccountHider | `account_hider` | 2 | — | dalvik.system | — |
| AdminTools | `zwyAdminTools` | 2 | add_hook, add_menu_item, create_settings, on_update_hook, on_updates_hook | android.view, android_utils, com.exteragram.messenger, com.exteragram.messenger.ai.network, com.exteragram.messenger.plu | Custom, get_send_messages_helper |
| AI Assistant | `ai_assistant_by_mihailkotovski` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.content, android.net, android_utils | get_file_loader |
| Anti-Spoiler | `anti_spoiler` | 2 | — | android.os, jclass | — |
| Antivirus | `antivirus_vt` | 2 | add_on_send_message_hook, create_settings | android_utils | get_file_loader |
| Audio Router | `audio_router` | 2 | create_settings | android_utils, jclass | — |
| Auto Delete | `auto_delete` | 2 | add_hook, add_menu_item, add_on_send_message_hook, create_settings, post_request_hook | android.util, android.view, android.widget, android_utils, org.telegram.ui.ActionBar, org.telegram.ui.Components | — |
| Auto Read | `auto_read` | 2 | add_hook, add_menu_item, create_settings, on_update_hook, on_updates_hook | android_utils, find_class | — |
| Auto Scroll | `auto_scroll` | 2 | add_menu_item, create_settings | android.graphics, android.os, android.util, android.view, android.widget, android_utils, dynamic_proxy, jclass, org.tele | — |
| Ayu Rofls | `ayu_rofls` | 2 | — | jclass | — |
| Block Blast | `block_blast` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.graphics, android.graphics.drawable, android.view, android.widget, android_utils, dynamic_proxy | — |
| Bot Login | `bot_login` | 2 | create_settings | android_utils, jclass | — |
| CactusLib Mini | `cactuslib_mini` | 2 | add_on_send_message_hook, create_settings | android_utils, com.exteragram.messenger.plugins | send_document |
| Cashier | `cashier` | 2 | add_hook, add_menu_item, add_on_send_message_hook, create_settings, post_request_hook, pre_request_hook | android.graphics, android.graphics.drawable, android.os, android.text, android.text.style, android.view, android.view.an | — |
| Channel Stats | `channelstats` | 2 | add_menu_item, create_settings | android_utils, find_class | — |
| Chat Cleaner | `dchat_cleaner` | 2 | add_menu_item | android.util, android.view, android.widget, android_utils, dynamic_proxy, org.telegram.ui.ActionBar, org.telegram.ui.Com | — |
| Chat Export | `chatexport` | 2 | add_menu_item | android.animation, android.content, android.content.res, android.graphics, android.graphics.drawable, android.net, andro | get_connections_manager, get_messages_storage |
| Chat Stickers | `chatstickers` | 2 | add_menu_item, create_settings | android.graphics, android.graphics.drawable, android.os, android.provider, android.view, android.widget, android_utils,  | — |
| Chat Summary | `chat_summary` | 2 | add_menu_item, create_settings | android.content, android.graphics.drawable, android.os, android.util, android.view, android.widget, android_utils, org.t | — |
| Chat Wallpaper Downloader | `download_chat_wallpaper` | 2 | add_menu_item | android_utils, find_class | — |
| ClearURLs | `clearURLs` | 2 | add_on_send_message_hook | jclass | — |
| Coin Flip | `coin_flip` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| Command List | `command_list_by_mihailkotovski` | 2 | add_on_send_message_hook, create_settings | android_utils, com.exteragram.messenger.plugins | — |
| Converter 💱 | `currency_fiat_crypto` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.os, android_utils | — |
| Crypter | `Crypter` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.content, android.content.res, android.graphics, android.graphics.drawable, android.text, android.view, android.w | — |
| Crypto Analiz | `crypto_analiz` | 2 | add_on_send_message_hook, create_settings | android.content, android_utils | — |
| Crypto Converter | `crypto_converter` | 2 | add_on_send_message_hook, create_settings | android.content, android_utils | — |
| Currency Converter | `currency` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| Currency Converter | `currency_converter` | 2 | add_on_send_message_hook, create_settings | android_utils | get_send_messages_helper |
| Custom Now Playing | `extera_rpc` | 2 | create_settings | android_utils, com.exteragram.messenger.api.dto, com.exteragram.messenger.api.model, com.exteragram.messenger.nowplaying | — |
| Custom Snow | `custom_snow` | 2 | create_settings | dynamic_proxy, find_class, jclass | Custom |
| CutURL | `cuturl` | 2 | add_on_send_message_hook, create_settings | android_utils, org.telegram.ui.ActionBar | — |
| Debug | `debug` | 2 | add_on_send_message_hook, create_settings | android.app, android.content, android.net, android.os, android_utils | get_send_messages_helper |
| Deleted Gift Sender | `deleted_gift_sender` | 2 | add_hook, add_on_send_message_hook, post_request_hook, pre_request_hook | android.content, android_utils | — |
| Demotivator | `demotiv` | 2 | add_on_send_message_hook, create_settings | android.content, android.graphics, android.media, android_utils, org.telegram.ui.Components | get_file_loader, get_send_messages_helper |
| Diamond Hunt | `diamond_hunt` | 2 | add_menu_item, create_settings | android_utils, dynamic_proxy, find_class | — |
| Dino Runner | `dinorunner` | 2 | add_menu_item, create_settings | android_utils, dynamic_proxy, find_class | — |
| Disable Link Preview | `disable_link_preview` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| Discord RPC | `discord_rpc` | 2 | create_settings | android.content, android.net, android_utils, find_class | — |
| Emoji Parser | `emoji_parser` | 2 | add_on_send_message_hook, create_settings | android.content, android_utils | — |
| Epic Games | `epicgames` | 2 | add_on_send_message_hook, create_settings | android_utils, org.telegram.ui.ActionBar | get_send_messages_helper |
| exteraClean | `extera_clean` | 2 | add_menu_item, create_settings | android.content.res, android.graphics, android.graphics.drawable, android.text, android.util, android.view, android.widg | — |
| exteraFetch | `shareui_efch` | 2 | add_on_send_message_hook, create_settings | android.app, android.content, android.content.res, android.graphics, android.graphics.drawable, android.net, android.os, | get_send_messages_helper |
| exteraGit | `shareui_exteragit` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| ExteraRSS | `ExteraRSS` | 2 | add_menu_item, create_settings | android.content, android.graphics, android.graphics.drawable, android.net, android.view, android.view.animation, android | — |
| File Viewer & Editor | `file_viewer_editor_pg` | 2 | add_on_send_message_hook, create_settings | android.content, android.graphics, android.net, android.text, android.text.style, android.util, android.view, android.wi | — |
| FileText | `send_file_text` | 2 | create_settings | dalvik.system, find_class | — |
| Floating Attach Button | `floating_attach_button` | 2 | — | jclass | — |
| Folders Below | `folders_below` | 2 | — | android_utils, dalvik.system, dynamic_proxy | — |
| Forced Infinity Online | `forced_online` | 2 | create_settings | android_utils | — |
| Forwards | `forwards` | 2 | — | android_utils, dalvik.system, dynamic_proxy | — |
| Frida Gadget | `FridaGadget` | 2 | create_settings | android_utils, jclass | — |
| Fuck Now Playing | `fuck_now_playing` | 2 | — | dalvik.system, jclass | — |
| Genius Lyrics | `genius_lyrics` | 2 | add_on_send_message_hook | android_utils, org.telegram.ui.ActionBar | — |
| GitHubInfo | `githubinfo` | 2 | add_on_send_message_hook | android_utils | — |
| Google Search | `google_search` | 2 | add_on_send_message_hook, create_settings | — | get_send_messages_helper |
| GoogleThat | `googlethat` | 2 | create_settings | jclass | — |
| Hide Proxy Sponsor | `hide_proxy_sponsor` | 2 | — | android_utils, dalvik.system | — |
| HideShortcuts | `hide_shortcuts` | 2 | — | dalvik.system | — |
| Icon Mover | `iconmover` | 2 | add_menu_item, create_settings | android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui, find_class | — |
| Icon Themer | `icon_themer_plugin` | 2 | add_on_send_message_hook, create_settings | android_utils, dalvik.system, dynamic_proxy, jclass | — |
| ImageFX | `image_fx` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui | get_send_messages_helper |
| Imitator | `imitator_plugin_enhanced` | 2 | add_on_send_message_hook | android_utils, find_class | — |
| IP Info | `ipinfo_plugin` | 2 | add_on_send_message_hook | android_utils | — |
| LastFM | `lastfm` | 2 | add_on_send_message_hook, create_settings | android_utils, org.telegram.ui.ActionBar | get_send_messages_helper |
| Local Gift Hider | `local_gift_hider` | 2 | — | jclass | — |
| Local Tags | `message_tags` | 2 | add_menu_item, create_settings | android.graphics, android.os, android.view, android.widget, org.telegram.ui, org.telegram.ui.Components | Custom, SimpleSettingFactory |
| Local_Chat_Cleaner | `local_chat_cleaner` | 2 | add_hook, add_menu_item, create_settings, on_update_hook | android_utils, org.telegram.ui.ActionBar | get_connections_manager |
| Media Downloader | `downloader` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.content, android.net, android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui | get_media_data_controller, send_audio, send_video |
| MediaUPL | `mediaupl` | 2 | add_menu_item, create_settings | android.content, android.graphics, android.widget, android_utils | — |
| memeframe | `meme_ramka_tiptop` | 2 | add_on_send_message_hook | android_utils, find_class | send_photo |
| Memory Match | `memorymatch` | 2 | add_menu_item | android_utils, dynamic_proxy, find_class | — |
| Memory Monitor Pro | `memory_monitor_pro` | 2 | create_settings | android.content, android.text, android.text.method, android.view, android.widget, android_utils, com.exteragram.messenge | — |
| Message Analyzer | `MessageAnalyzer` | 2 | add_on_send_message_hook, create_settings | android.content, android.net, android_utils | get_connections_manager |
| Message Filter Cleaner | `message_filter_cleaner` | 2 | add_menu_item, create_settings | android.os, android.view.animation, android_utils, com.exteragram.messenger.plugins | get_connections_manager |
| Metadata Stripper | `metadata_stripper_pro` | 2 | add_on_send_message_hook | android.media, android.widget, android_utils | — |
| Minesweeper | `minesweeper` | 2 | add_menu_item, create_settings | android_utils, dynamic_proxy, find_class | — |
| Mirror | `mirror` | 2 | add_menu_item, create_settings | android_utils, dynamic_proxy, jclass | — |
| ModuleInstaller | `py_module_installer` | 2 | create_settings | android_utils, dalvik.system, jclass | — |
| MonoColor UI | `monocolorui` | 2 | create_settings | android.graphics.drawable, android.view, android.widget, dynamic_proxy, jclass, org.telegram.ui, org.telegram.ui.ActionB | — |
| Motion Blur | `motion_blur_fx` | 2 | create_settings | android.os, jclass | — |
| Msg2HTML | `msg2html` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.content, android.content.pm, android.media, android.net, android_utils | — |
| Murin Language | `murintranslator` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| Music Downloader | `music_dl` | 2 | add_menu_item, add_on_send_message_hook, create_settings | — | send_audio |
| Music Stats | `music_stats_v2` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.content, android.net, android.os, android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plug | — |
| nanoCL | `nanoCL` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.view, android.widget, android_utils | — |
| NoForwardLimit | `zwyNoForwardLimit` | 2 | add_menu_item, add_on_send_message_hook | android.os, android_utils, dalvik.system, jclass | get_send_messages_helper |
| Oneline | `oneline` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.graphics, android.graphics.drawable, android.view, android.widget, android_utils, dynamic_proxy | — |
| osu! Search | `osu_mur_stats` | 2 | add_on_send_message_hook, create_settings | android.os, android_utils | get_send_messages_helper |
| Own Messages Deleter | `msgsDeleter` | 2 | add_menu_item | android_utils, org.telegram.ui.ActionBar | get_connections_manager |
| OzonSearch | `ozonsearch_ozon_420` | 2 | add_on_send_message_hook, create_settings | android_utils, jclass | — |
| Palette Generator | `ppg` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.widget, android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui, org.telegram.ui.Ac | get_send_messages_helper |
| Paranoia | `paranoia` | 2 | add_on_send_message_hook | android_utils | — |
| Pause Voices | `pause_voices` | 2 | create_settings | android.util, jclass | — |
| Pill Stats.FM | `pill_stats_fm` | 2 | create_settings | android_utils, dalvik.system, find_class | — |
| Ping | `ping` | 2 | add_on_send_message_hook | android.os | — |
| Ping-Pong | `ping_pong` | 2 | add_menu_item, create_settings | android.content, android_utils, dynamic_proxy, find_class | — |
| PixelArt | `pixel_art` | 2 | add_on_send_message_hook | android_utils, dynamic_proxy, find_class | — |
| Playlist Downloader | `playlist_downloader` | 2 | add_menu_item, create_settings | android_utils, dynamic_proxy, find_class | get_file_loader, get_notification_center |
| Plugin Commands Scanner | `plugins_command_scanner` | 2 | create_settings | dynamic_proxy, jclass | — |
| Plugin Share | `plugin_share` | 2 | create_settings | android.os, android_utils, dynamic_proxy, jclass | send_document |
| Plugins Manager | `qmrrchh_plugins_manager` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android_utils, com.exteragram.messenger.plugins, dynamic_proxy, org.telegram.ui.ActionBar | get_file_loader |
| Plugins Tab | `plugstonav` | 2 | — | jclass | — |
| Pokédex | `pokedex` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| Post Assistant | `post_assistant` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui, find_class | — |
| Protect Filter | `protect_filter` | 2 | add_hook, create_settings, on_update_hook | android.app, android.content, android.net, android.os, android.view, android.widget, android_utils, dynamic_proxy | — |
| Python Interpreter | `python_interpreter` | 2 | add_on_send_message_hook, create_settings | android.os, android_utils | — |
| QR Generator | `qrcode` | 2 | add_on_send_message_hook, create_settings | android_utils, org.telegram.ui.ActionBar | get_send_messages_helper |
| QuoteReply | `quoteReply` | 2 | add_on_send_message_hook, create_settings | jclass, org.telegram.ui | — |
| Radio Station | `radio_station` | 2 | add_on_send_message_hook, create_settings | android.media, android_utils | — |
| re:extera v2 | `re_extera_dex` | 2 | create_settings | android.app, dalvik.system, find_class, org.telegram.ui | — |
| Read All | `readall` | 2 | add_menu_item | — | get_messages_storage |
| Real Metadata | `real_metadata` | 2 | add_on_send_message_hook, create_settings | android_utils, jclass | get_file_loader |
| rekvplug | `requisites_sender` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui | — |
| Remind | `remind` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.util, android.widget, android_utils, jclass | — |
| Replacing Characters | `ReplacingCharacters` | 2 | add_on_send_message_hook, create_settings | android.content, android_utils | — |
| RescueCall | `rescue_call` | 2 | add_menu_item | android.app, android.graphics, android.graphics.drawable, android.hardware, android.media, android.os, android.view, and | — |
| RolePlay Commands | `roleplay_plugin` | 2 | add_hook, add_on_send_message_hook, create_settings, on_update_hook, on_updates_hook | android_utils | get_messages_storage |
| Sans Fight | `sans_fight` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.graphics, android.media, android.view, android_utils, dynamic_proxy, find_class | — |
| Saved Cleaner | `saved_cleaner_ultimate` | 2 | add_menu_item | android.app, android.graphics, android.graphics.drawable, android.os, android.view, android.widget, android_utils, org.t | — |
| Shazam (по аудио) | `shazam_by_audio_pg` | 2 | add_on_send_message_hook, create_settings | android.graphics, android_utils | — |
| Sherlock Menu Integration | `sherlock_menu_integration` | 2 | add_menu_item | android_utils | — |
| Shortcuts | `shortcuts` | 2 | add_menu_item, create_settings | android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui, dynamic_proxy, jclass | — |
| Simple photo link | `shareui_x0` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| SlashVoice — быстрые голосовые | `slashvoice` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.widget, android_utils | get_file_loader, send_audio |
| Smart Downloader | `smartdowloader_plugin` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.content, android.media, android.os, android.provider, android_utils | send_video |
| SmartNotifs | `SmartNotifs` | 2 | add_on_send_message_hook, create_settings, on_update_hook | android.app, android.content, android_utils, find_class | — |
| Spam Collapse | `spam_collapse` | 2 | create_settings | dalvik.system | — |
| SpeedTest | `speedtest` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| SQL Viewer | `sql_viewer` | 2 | add_on_send_message_hook, create_settings | android_utils | get_file_loader |
| Steam | `steam` | 2 | add_on_send_message_hook, create_settings | android.app, android.content, android.graphics, android.os, android_utils, org.telegram.ui.ActionBar | get_send_messages_helper |
| Sudoku | `Sudoku` | 2 | add_menu_item | android_utils, dynamic_proxy, find_class | — |
| Text Animation | `text_animation` | 2 | create_settings | android_utils, dynamic_proxy, jclass | Custom, SimpleSettingFactory |
| Text Animation (fork) | `text_animation_private_let` | 2 | create_settings | android_utils, dynamic_proxy, jclass | Custom |
| Text Transformer | `text_transformer` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| TG LinkKit | `tg_linkkit` | 2 | add_menu_item, create_settings | android.graphics.drawable, android.util, android.view, android.widget, android_utils, jclass, org.telegram.ui.ActionBar | — |
| TheLooker | `TheLooker` | 2 | — | dalvik.system, jclass | — |
| Tic-Tac-Toe | `tictactoe` | 2 | add_menu_item | android_utils, dynamic_proxy, find_class | — |
| Tiktokframe | `tiktokframe` | 2 | add_on_send_message_hook, create_settings | android_utils | get_send_messages_helper, send_photo |
| Time Nickname | `time_nickname` | 2 | create_settings | android_utils | — |
| Tomato bom | `tomato_bom` | 2 | add_menu_item, create_settings | android_utils, dynamic_proxy, find_class | — |
| Top Reaction Finder | `reaction_finder` | 2 | add_menu_item, create_settings | android.app, android.graphics.drawable, android.os, android.text, android.view, android.widget, android_utils, org.teleg | — |
| Undo Send | `undo_send` | 2 | add_on_send_message_hook, create_settings | android.text, android_utils, org.telegram.ui.Components | — |
| UserName-In-Name | `uname-in-name` | 2 | create_settings | android.util, android.webkit, android_utils, dalvik.system, dynamic_proxy, org.telegram.ui.ActionBar | — |
| Voice Collector | `voice_collector` | 2 | add_on_send_message_hook, create_settings | android.content, android.media, android.net, android.os, android.view, android.widget, android_utils, com.exteragram.mes | send_audio |
| Weather | `weather` | 2 | add_on_send_message_hook, create_settings | android_utils, org.telegram.ui.ActionBar | — |
| Wide Posts | `wide_posts` | 2 | — | jclass | — |
| Wikipedia Search | `wiki_search` | 2 | add_on_send_message_hook, create_settings | android_utils | get_send_messages_helper |
| Xiaomi Fastboot ROM fetcher | `xiaomiotaprober` | 2 | add_on_send_message_hook | android_utils | — |
| Анализ локальной БД | `local_db_analysis` | 2 | add_on_send_message_hook, create_settings | android_utils | get_messages_storage, send_document |
| Гадание на картах | `card_reading` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android.app, android.graphics, android.graphics.drawable, android.view, android.webkit, android.widget, android_utils | — |
| Демотиватор | `demotivator_ar34` | 2 | add_on_send_message_hook, create_settings | android_utils, org.telegram.ui.ActionBar | get_send_messages_helper |
| Дневник Микото | `mikoto_nikki` | 2 | add_menu_item | android.graphics, android.os, android.view, android.widget, android_utils, dynamic_proxy, find_class | — |
| Няшности | `nyashnosti` | 2 | add_on_send_message_hook, create_settings | android.view, android_utils, dynamic_proxy, org.telegram.ui.ActionBar | send_photo, send_video |
| Плагины в меню | `plugin_drawer` | 2 | add_menu_item, create_settings | android.widget, android_utils, com.exteragram.messenger.plugins | — |
| Продвинутый ластик | `remover` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui, find_class | — |
| Прослушать сообщение | `listen_message_tts` | 2 | add_menu_item | android_utils, dynamic_proxy, find_class | — |
| Статистика аккаунта | `account_stats` | 2 | add_on_send_message_hook, create_settings | android_utils | — |
| Статистика чата | `chat_stats` | 2 | add_menu_item | android.app, android.graphics, android.view, android.widget, android_utils, org.telegram.ui | — |
| Тест ВПМ | `wpm_test` | 2 | create_settings | android.graphics, android.graphics.drawable, android.text, android.text.style, android.util, android.view, android.widge | — |
| Штрихкодовый язык | `BarcodeLang` | 2 | add_menu_item, add_on_send_message_hook, create_settings | android_utils, org.telegram.ui | — |
| 𝖳𝖺𝖻 𝖢𝗎𝗌𝗍𝗈𝗆𝗂𝗓𝖾 | `tabCustom` | 2 | add_on_send_message_hook | android_utils, jclass | — |
| 16 Accounts | `accounts_limit_16` | 3 | — | MethodHook, hook_all_methods, find_class | — |
| 3D Cubes | `kubicki` | 3 | add_menu_item | MethodHook, hook_method, android.content, android.graphics, android.graphics.drawable, android.os, android.view, android | — |
| [FORK] Quotify+ | `quotify_plus` | 3 | add_menu_item, add_on_send_message_hook, create_settings | MethodHook, hook_method, android.animation, android.app, android.content, android.graphics, android.graphics.drawable, a | get_send_messages_helper |
| aartzz's re:extera | `re_extera_loader` | 3 | create_settings | MethodHook, android.app, dalvik.system, dynamic_proxy, find_class, org.telegram.ui | — |
| Account Unread Badge | `shareui_accountunread` | 3 | — | MethodHook, hook_all_methods, android.graphics, android.graphics.drawable, android.view, android.widget, android_utils,  | — |
| AdBlock | `AdBlock` | 3 | add_hook, pre_request_hook | MethodHook, hook_method, android_utils, find_class | — |
| Advanced Calculator | `shareui_advcalc` | 3 | add_menu_item, add_on_send_message_hook, create_settings | MethodHook, hook_method, android.content, android.net, android_utils, com.exteragram.messenger.plugins, com.exteragram.m | — |
| Altushka Clicker | `altushka_clicker_pg` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.app, android.content, android.graphics, android.graphics.drawable, android.util, androi | — |
| Always tabs forums | `always-tabs-forums` | 3 | — | MethodHook, MethodReplacement, hook_method, find_class | — |
| AlwaysShowDownloadManager | `alwaysShowDownloadManager` | 3 | — | hook_method, android_utils, jclass | — |
| Animated Messages | `animated_new_messages` | 3 | create_settings | MethodHook, hook_method, android.animation, android.view, android.view.animation, android_utils, org.telegram.ui.Cells | — |
| ArticleViewerFix | `articleViewerFix` | 3 | — | hook_method, android.view, android_utils, jclass | — |
| ASB | `asb` | 3 | create_settings | MethodHook, MethodReplacement, hook_all_methods, android.view, android_utils, find_class | — |
| AtmosFX | `AtmosFX` | 3 | create_settings | MethodHook, hook_all_methods, android.graphics, android.util, android.view, android.widget, android_utils, find_class, o | — |
| Auto Marquee | `auto_marquee` | 3 | create_settings | MethodHook, hook_all_constructors, hook_all_methods, android_utils, find_class, jclass | — |
| Better Previews | `better_previews` | 3 | — | MethodHook, hook_method, android.net, android_utils, find_class | — |
| Better Search | `shareui_bettersearch` | 3 | create_settings | MethodHook, hook_all_methods, hook_method, android.content, android.net, android.os, android_utils, com.exteragram.messe | — |
| Big Reactions | `big_reactions` | 3 | — | MethodHook, hook_all_methods, find_class | — |
| BooruSearch | `rule34_search` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_method, android.util, android.view, android.widget, android_utils, com.exteragram.messenger.plugins.mod | — |
| Cactus Export | `cactus_export` | 3 | add_menu_item, add_on_send_message_hook, create_settings | MethodHook, hook_method, android.graphics.PorterDuff, android.graphics.PorterDuffColorFilter, android_utils, androidx.co | send_document |
| Caption Fix | `caption_fix` | 3 | — | MethodHook, hook_all_methods, find_class | — |
| Centered header | `centered_header` | 3 | — | MethodHook, MethodReplacement, hook_all_constructors, hook_all_methods, find_class | — |
| Channel Post Auto-Read | `channel_autoread` | 3 | add_hook, add_menu_item, create_settings, on_update_hook, on_updates_hook | MethodHook, hook_method, android_utils | — |
| Chat Glide | `chat_glide` | 3 | create_settings | MethodHook, hook_method, android.graphics, android.graphics.drawable, android.os, android.text, android.util, android.vi | — |
| Chat Gradient/Blur Remover | `tbg` | 3 | — | MethodHook, hook_method, find_class | — |
| CherryHeader | `cherry_header` | 3 | — | hook_method, android.os, android.view, android.widget, android_utils, dynamic_proxy, find_class, jclass, org.telegram.ui | — |
| Combined Custom Banner | `Combined_Custom_Banner` | 3 | add_menu_item, create_settings | MethodHook, hook_all_constructors, hook_all_methods, hook_method, android.app, android.content, android.graphics, androi | — |
| Comfort Lyrics++ | `femboy_lyricsPP_plugin` | 3 | create_settings | MethodHook, hook_method, android.app, android.graphics, android.graphics.drawable, android.text, android.view, android.w | get_media_controller |
| Contact Self Name | `contact_self_name` | 3 | create_settings | MethodHook, hook_all_methods, android.view, android_utils, dynamic_proxy, find_class | — |
| Contact Time | `contact_time` | 3 | add_menu_item, create_settings | MethodHook, hook_all_methods, android.view, android.widget, android_utils, dynamic_proxy, find_class, org.telegram.ui.Ac | — |
| Copy Like TDesktop | `tdesktop_copy` | 3 | create_settings | MethodHook, hook_all_methods, find_class | — |
| Culprit Detector | `culprit_detector` | 3 | create_settings | MethodHook, MethodReplacement, hook_method, android_utils, com.exteragram.messenger.plugins, dynamic_proxy, find_class,  | — |
| Custom Crash | `customcrash` | 3 | create_settings | MethodHook, hook_method, android.content, android.graphics, android.os, android.text, android.util, android.view, androi | Custom |
| Custom FAB | `custom_fab` | 3 | add_hook, create_settings | hook_method, android.os, android.view, android_utils, com.exteragram.messenger.plugins.ui, find_class, org.telegram.ui | — |
| Custom Header | `custom_chats_title` | 3 | create_settings | MethodHook, hook_all_methods, android.content, android.net, android.text, android_utils, find_class, org.telegram.ui | — |
| Custom Profile | `custom_profile` | 3 | create_settings | MethodHook, hook_all_methods, android.app, android.content, android.graphics, android.graphics.drawable, android.net, an | Custom, SimpleSettingFactory |
| CuteMessages | `cutemessagesenhanced` | 3 | add_hook, add_menu_item, add_on_send_message_hook, create_settings, on_update_hook, post_request_hook | MethodHook, hook_all_methods, hook_method, android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plu | get_send_messages_helper |
| Delete From Gallery | `delete_from_gallery` | 3 | — | MethodHook, hook_method, android.content, android.os, android.provider, android_utils, org.telegram.ui.Components | — |
| disable profile playlist autoplay | `no_profile_autoplay` | 3 | — | MethodHook, hook_method, find_class | — |
| Doc Viewer | `doc_viewer` | 3 | create_settings | MethodHook, hook_method, android_utils, dynamic_proxy, find_class, jclass | — |
| Docky | `docky` | 3 | add_menu_item, add_on_send_message_hook, create_settings | MethodHook, hook_all_methods, hook_method, android.animation, android.graphics, android.graphics.drawable, android.text, | — |
| Don't kill the download![DKTA] | `shareui_dkta` | 3 | — | hook_all_methods, find_class | — |
| DragnDrop Send | `direct_drop_send` | 3 | — | MethodHook, hook_all_methods, android.view, android_utils, dynamic_proxy, find_class | — |
| Dynamic Backgrounds | `dynamic_backgrounds` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_all_methods, hook_method, android.content, android.graphics, android.graphics.drawable, android.locatio | — |
| Easy Shortcuts | `EasyShortcuts` | 3 | create_settings | MethodHook, hook_all_constructors, hook_method, android.content, android.content.res, android.os, android.widget, androi | — |
| Emoji Downloader | `emoji_downloader` | 3 | — | MethodHook, hook_method, android_utils, dynamic_proxy, find_class, org.telegram.ui.ActionBar | get_file_loader |
| EndlessFoldersScroll | `endlessFoldersScroll` | 3 | create_settings | MethodReplacement, hook_method, android_utils, jclass | — |
| Enhanced Text Toolbar | `enhanced_text_toolbar` | 3 | create_settings | MethodHook, hook_method, android, android.content, android.graphics, android.graphics.drawable, android.os, android.util | — |
| exitFy | `exitfy` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.content, android.net, android.os, android.widget, android_utils, find_class, jclass, or | — |
| exteraDoom | `extera_doom_native` | 3 | create_settings | MethodHook, hook_method, android_utils, dynamic_proxy, find_class | — |
| exteraGram SupportDevelopment | `custom_support` | 3 | create_settings | MethodHook, hook_all_constructors, hook_all_methods, android.graphics, android.view, android.widget, android_utils, dyna | — |
| Fake Username | `fake_username` | 3 | create_settings | MethodHook, hook_method, android.text, android.view, android.widget, android_utils, find_class, org.telegram.ui | — |
| Feel Rich | `feel_rich` | 3 | create_settings | MethodReplacement, hook_method, android_utils, find_class, org.telegram.ui.Stars | — |
| Floating Rounds | `floating_rounds` | 3 | create_settings | MethodHook, hook_method, android.content, android.net, android.os, android.provider, android.view, com.exteragram.messen | Custom |
| Folder Control | `folder_control` | 3 | create_settings | MethodHook, hook_method, android.graphics, android.graphics.drawable, android_utils, find_class, org.telegram.ui.ActionB | — |
| ForceEdge2Edge | `forceedge2edge` | 3 | — | MethodReplacement, hook_method, find_class | — |
| Foreground service | `shareui_fservice` | 3 | create_settings | MethodHook, hook_all_methods, hook_method, android.animation, android.app, android.content, android.graphics, android.gr | get_connections_manager |
| Forward Date | `forward_date` | 3 | — | MethodHook, hook_all_methods, android_utils, find_class | — |
| Forward Pro | `forward_pro` | 3 | create_settings | MethodHook, hook_all_methods, hook_method, android_utils, dynamic_proxy, find_class, jclass | send_document, send_photo, send_video |
| Genius extension for Reach Text | `lyrics_genius` | 3 | — | MethodHook, android_utils, org.telegram.ui | — |
| Gift ID | `gift_id` | 3 | — | MethodHook, hook_method, android.content, android.view, android_utils, dynamic_proxy, jclass, org.telegram.ui.Components | — |
| Global Fonts | `mnd_global_sf_font` | 3 | create_settings | MethodHook, hook_all_methods, android.app, android.content, android_utils, dalvik.system, dynamic_proxy, find_class, jcl | — |
| Google Фото picker | `google_photo_picker` | 3 | — | MethodHook, hook_all_methods, hook_method, android.app, android.content, android.os, android_utils, find_class, jclass | — |
| HashTagsFix | `hashTagsFix` | 3 | — | hook_method, android.view, android_utils, org.telegram.ui | — |
| Hidden Forward Name Copy | `HiddenForwardNameCopy` | 3 | — | MethodHook, hook_all_methods, android_utils, find_class | — |
| Hide Paid Reactions | `hide_paid_reactions` | 3 | create_settings | MethodHook, hook_all_methods, find_class | — |
| Hide Recent Reactions | `hide_recent_reactions` | 3 | create_settings | MethodHook, hook_all_methods, hook_method, android.text, android.text.method, android.view, android.widget, find_class,  | — |
| Hide System Notifications | `hide_system_notifications` | 3 | create_settings | MethodHook, hook_all_methods, find_class | — |
| Hide the chat | `hidethechat` | 3 | add_menu_item, add_on_send_message_hook, create_settings | hook_method, android.widget, android_utils | — |
| Hook Inspector | `hook_inspector` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android_utils, dynamic_proxy, find_class | — |
| ImageFX Ultimate | `image_fx_fork` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.util, android_utils, com.exteragram.messenger.plugins, dynamic_proxy, find_class, jclas | get_send_messages_helper |
| In-App Notifications | `in_app_notifications` | 3 | create_settings | MethodHook, MethodReplacement, hook_all_methods, hook_method, android.graphics.drawable, android.os, android.text, andro | get_messages_storage |
| Input Line | `chatInputLines` | 3 | create_settings | hook_method, find_class | — |
| Invisible TikTok | `itt` | 3 | add_hook, add_on_send_message_hook, create_settings, on_update_hook, on_updates_hook | MethodHook, hook_all_methods, hook_method, android.net, android_utils, dynamic_proxy, find_class | — |
| IOS-like selection | `ios_like_selection` | 3 | create_settings | MethodHook, hook_method, android.animation, android.graphics, android.graphics.drawable, android.os, android.view, andro | get_media_controller |
| IPhonePeek | `IPhonePeek` | 3 | create_settings | MethodHook, hook_all_methods, find_class, jclass, org.telegram.ui | — |
| Keyword Message Filter | `KWFilter` | 3 | create_settings | MethodHook, hook_all_methods, android.content, android.text, android.widget, android_utils, find_class | — |
| KillEx | `killex` | 3 | add_hook, add_menu_item, add_on_send_message_hook, create_settings, on_update_hook, on_updates_hook, post_request_hook, pre_request_hook | MethodHook, hook_all_methods, android.graphics, android.graphics.drawable, android.text, android.view, android.widget, a | — |
| LaTeX | `latex_plugin` | 3 | create_settings | MethodHook, hook_all_constructors, hook_method, android.graphics, android.graphics.drawable, android.view, android.widge | — |
| Link Guard | `link_guard` | 3 | add_hook, add_menu_item, add_on_send_message_hook, create_settings, on_update_hook, on_updates_hook | MethodHook, hook_all_methods, android_utils, com.exteragram.messenger.plugins, find_class | — |
| Liquid Glass [Fork] | `liquid_glass` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.graphics, android.os, android.view, android_utils, com.exteragram.messenger.plugins, co | — |
| LiteGram | `litegram` | 3 | add_hook, create_settings, on_update_hook, on_updates_hook, post_request_hook | MethodHook, MethodReplacement, hook_all_constructors, hook_all_methods, hook_method, android.util, android.view, android | — |
| LiveWallpaper | `live_wallpaper` | 3 | create_settings | MethodHook, hook_all_methods, android.content, android_utils, dalvik.system, dynamic_proxy, find_class, jclass | — |
| Local Edictor | `LocalEdictor` | 3 | add_menu_item | MethodHook, hook_method, android_utils, find_class, org.telegram.ui.ActionBar, org.telegram.ui.Cells | — |
| Local Time Shift | `local_time_shift` | 3 | create_settings | MethodHook, hook_method, find_class, jclass | — |
| LocalPremium | `localPremium` | 3 | — | hook_method, android_utils, jclass | — |
| Log Overlay | `log_overlay` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.graphics, android.view, android_utils, com.exteragram.messenger.plugins, dynamic_proxy, | — |
| Log Quote | `log_quote` | 3 | create_settings | MethodHook, hook_method, android.view, android.widget, android_utils, dynamic_proxy, find_class, jclass, org.telegram.ui | — |
| LyricsPlus | `whyfantiq_lyricsplus_plugin` | 3 | create_settings | MethodHook, hook_method, android.animation, android.app, android.content, android.graphics, android.graphics.drawable, a | get_media_controller |
| MAX Tab | `etg_max` | 3 | — | MethodHook, hook_all_methods, hook_method, android_utils, jclass | — |
| Media Folders | `media_folders` | 3 | create_settings | MethodHook, hook_method, android.content, android.content.res, android.graphics, android.graphics.drawable, android.text | send_document |
| Media Glow | `media_glow` | 3 | create_settings | MethodHook, hook_method, android.graphics, android.view, android_utils, find_class | — |
| Media Transformer | `media_transformer_ecubz` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_method, android.graphics, android.media, android.widget, android_utils, com.exteragram.messenger.plugin | get_send_messages_helper |
| Meme Library | `meme_library` | 3 | add_menu_item, create_settings | hook_method, android.animation, android.content, android.graphics, android.graphics.drawable, android.media, android.net | get_media_data_controller, send_document, send_photo |
| Mention Blocker | `mention_blocker` | 3 | create_settings | MethodHook, hook_method, android.content, android.text, android.view, android.widget, jclass | — |
| Meow Reply | `meow_reply` | 3 | add_on_send_message_hook, create_settings | hook_method, android_utils, find_class, jclass | — |
| MiniApp DevTools | `miniapp_devtools` | 3 | create_settings | MethodHook, hook_all_constructors, hook_all_methods, android.webkit, android_utils | — |
| MiniApp Injector | `miniapp_injector` | 3 | create_settings | MethodHook, hook_all_methods, android.content, android.net, android.webkit, androidx.core.content, dynamic_proxy, find_c | — |
| MoreFeatures | `more_features` | 3 | create_settings | MethodHook, hook_method, android.app, android.content, android.media, android.os, android.view, android.widget, android_ | — |
| Music Player | `fullscreen_music_player` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.app, android_utils, com.exteragram.messenger.plugins, dalvik.system, find_class, org.te | — |
| Mute Person | `mute_person` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.graphics, android.os, android.view, android.widget, android_utils, dynamic_proxy, org.t | — |
| n0transcriber | `n0transcriber` | 3 | create_settings | MethodHook, MethodReplacement, hook_method, android.content, android.net, android_utils, find_class | — |
| Nagram XF Centered Header | `nxfch` | 3 | create_settings | MethodHook, MethodReplacement, hook_all_constructors, hook_all_methods, hook_method, find_class | — |
| NesEMU | `nes_emulator` | 3 | — | MethodHook, hook_method, android_utils, dynamic_proxy, find_class, jclass | — |
| Neural Typing | `neural_typing` | 3 | create_settings | hook_all_methods, android_utils, jclass | — |
| No Auto Play | `no_auto_play` | 3 | create_settings | MethodHook, hook_all_methods, find_class | — |
| No Ayu Rofls | `no_ayu_rofls` | 3 | — | MethodReplacement, hook_all_methods, find_class | — |
| No Call Confirmation | `NoCallConfirmation` | 3 | — | hook_method, android.app, android_utils, org.telegram.ui.Components.voip | — |
| No Calls | `no_calls` | 3 | add_hook, create_settings, on_update_hook, on_updates_hook, post_request_hook, pre_request_hook | MethodReplacement, hook_all_methods, android_utils, find_class | — |
| No Color Button | `NoColorButton` | 3 | — | hook_method, android_utils | — |
| Notch Fix | `fix_endpoint_gooey` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_all_methods, hook_method, android_utils, find_class | send_document |
| Notification Center | `notification_center` | 3 | add_menu_item, create_settings | MethodHook, hook_all_methods, hook_method, android.content, android.graphics, android.net, android.os, android.text, and | — |
| nowMedia | `nowMediaRn` | 3 | add_menu_item, add_on_send_message_hook, create_settings | MethodHook, hook_method, android.app, android.content, android.media, android.net, android.view, android_utils, com.exte | get_send_messages_helper |
| Overlay Disabler | `overlay_disabler` | 3 | — | hook_method, find_class | — |
| Pac-Man Archive Chance | `pacman_archive_chance` | 3 | create_settings | MethodHook, hook_all_methods, dynamic_proxy, find_class, jclass | SimpleSettingFactory |
| Panic Passcode Pro | `panic_passcode_pro` | 3 | create_settings | MethodHook, hook_method, android.content, android.os, android.text, android.text.method, android.view, android.widget, j | — |
| Participants Channels | `participants_channels` | 3 | create_settings | MethodHook, hook_all_methods, hook_method, android.os, android_utils, dynamic_proxy, find_class, jclass | — |
| Persistent Attach Button | `persistent_attach_button` | 3 | — | MethodHook, hook_all_methods, android_utils, find_class | — |
| Pill Stack to Header | `pill_stack_to_header` | 3 | create_settings | MethodHook, hook_method, android.view, android.widget, android_utils, org.telegram.ui.ActionBar | — |
| PinColor | `pincolor_plugin` | 3 | create_settings | MethodHook, hook_method, android_utils, find_class | — |
| Plugin Verifier | `plugin_verifier` | 3 | create_settings | MethodHook, hook_all_methods, hook_method, android.content, android.graphics, android.graphics.drawable, android.net, an | — |
| Premium Dialog Cards | `PremiumDialogCards` | 3 | create_settings | MethodHook, hook_method, android.graphics, android.graphics.drawable, android_utils, find_class | — |
| Profile Customizer | `ProfileCustomizer` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.app, android.content, android.graphics, android.graphics.drawable, android.net, android | — |
| Profile Forge | `ProfileForge` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.app, android.content, android.graphics, android.net, android.text, android.view, androi | — |
| Profile Number | `number_in_profile_randomizer_rn` | 3 | create_settings | MethodHook, hook_all_methods, android_utils, find_class | — |
| Proxy name editor | `proxy_name_editor` | 3 | — | MethodHook, hook_method, android_utils, find_class | — |
| Proxy Sub | `proxy_sub` | 3 | — | MethodHook, hook_method, android_utils, dynamic_proxy, jclass | — |
| PSTranslate | `plugin_settings_translate` | 3 | create_settings | MethodHook, hook_method, android.content.res, android.graphics, android.graphics.drawable, android.text, android.util, a | — |
| QR Gallery | `qr_gallery` | 3 | create_settings | MethodHook, hook_all_methods, android_utils, dynamic_proxy, find_class, jclass | — |
| QuantaHut | `quantahut` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.content, android.graphics.drawable, android.net, android.os, android.util, android.view | get_send_messages_helper |
| Quick Note | `quick_note2` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android_utils, find_class | — |
| Quick Select | `quick_select` | 3 | create_settings | MethodHook, MethodReplacement, hook_all_methods, android_utils, find_class, jclass | — |
| QuickCloseButton | `QuickCloseButton` | 3 | add_menu_item, create_settings | MethodHook, hook_all_methods, android.content, android.os, android.util, android.view, android_utils, dynamic_proxy | — |
| QuickSettings | `quick_settings_menu` | 3 | add_menu_item, create_settings | hook_method, android.content, android_utils, androidx.core.content, com.exteragram.messenger.plugins, com.exteragram.mes | — |
| Quote | `quotecreate` | 3 | create_settings | MethodHook, hook_method, android.content, android.graphics, android.view, android.widget, android_utils, androidx.core.c | — |
| RAM-Info Pill | `ram_info_pill` | 3 | create_settings | MethodHook, hook_all_methods, android.content, android_utils, com.exteragram.messenger.plugins, dynamic_proxy, find_clas | — |
| Reach Text | `lyrics` | 3 | — | MethodHook, hook_method, android.graphics, android_utils, dalvik.system, dynamic_proxy, find_class, org.telegram.ui.Acti | get_media_controller |
| Record Blocker | `record_blocker` | 3 | create_settings | MethodHook, hook_all_methods, android_utils, find_class | — |
| ReMandre Lib | `ReMandre` | 3 | create_settings | MethodHook, MethodReplacement, hook_method, android.animation, android.graphics, android.os, android.text, android.view, | Custom |
| Remove Flag Secure | `RFS` | 3 | — | MethodReplacement, hook_all_methods, hook_method, android.view, android_utils, find_class | — |
| Rename Sessions | `rename_sessions` | 3 | — | hook_method, android.content.res, android.graphics, android.graphics.drawable, android.text, android_utils, find_class,  | — |
| Replacing the text style | `TextReplacement` | 3 | create_settings | MethodHook, hook_method, android_utils, org.telegram.ui.Components | — |
| reSwaga | `reswag` | 3 | add_hook, add_menu_item, add_on_send_message_hook, create_settings, post_request_hook | MethodHook, hook_method, android.content, android.graphics, android.net, android.view, android.widget, android_utils, co | get_messages_storage, get_send_messages_helper |
| Ripple Touch | `ripple_touch` | 3 | create_settings | MethodHook, hook_method, android_utils, find_class | — |
| Round Enchancer | `reworked_camera_enhancer` | 3 | create_settings | MethodHook, hook_method, find_class | — |
| Round Seekbar Pause Fix | `roundseekbarpausefix` | 3 | — | MethodHook, hook_all_methods, android.view, android_utils, find_class | — |
| Round Videos Configurator | `Round_Videos_Configurator` | 3 | create_settings | hook_method, find_class | — |
| Rounder | `rounder` | 3 | — | MethodHook, hook_all_constructors, hook_method, android.app, android.view, android_utils, dynamic_proxy, find_class, org | get_send_messages_helper, send_video |
| RVCE | `camera_enhancer` | 3 | create_settings | MethodHook, hook_all_methods, hook_method, dalvik.system, dynamic_proxy, find_class, jclass | — |
| Search Bar Control | `search_bar_control` | 3 | create_settings | MethodHook, hook_all_methods, android.graphics, android.graphics.drawable, android.net, find_class | — |
| Search+ | `search_plus` | 3 | add_menu_item | MethodHook, hook_method, android.os, android.widget, android_utils, jclass, org.telegram.ui, org.telegram.ui.ActionBar,  | — |
| SearchInHere | `searchinhere` | 3 | — | MethodHook, hook_all_methods, hook_method, android.graphics, android.graphics.drawable, android.view, android.view.input | — |
| Send as Round Video | `send_as_round_video` | 3 | create_settings | MethodHook, hook_method, android_utils, find_class, jclass | — |
| SendSound | `send_sound_on_message` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_method, android.app, android.content, android.graphics, android.media, android.net, android.view, andro | — |
| Sessions Manager | `sessions_manager` | 3 | add_hook, create_settings, post_request_hook | MethodHook, hook_method, android.graphics, android.graphics.drawable, android.view, android.widget, android_utils, find_ | — |
| Shadow Ban | `shadow_ban` | 3 | add_hook, add_menu_item, create_settings, on_update_hook | MethodHook, hook_all_methods, android.widget, android_utils, find_class | — |
| ShareUI | `shareui_shareui` | 3 | create_settings | MethodHook, hook_all_methods, android_utils, dynamic_proxy, find_class, jclass | — |
| Shimeji | `shimeji` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_method, android.content, android.graphics, android.graphics.drawable, android.net, android.provider, an | — |
| Smart Sender | `smart_sender` | 3 | create_settings | MethodHook, hook_method, android.graphics, android.os, android.view, android.widget, android_utils, dynamic_proxy, org.t | — |
| Sorter+ | `sorter_plus` | 3 | — | MethodHook, hook_method, android.graphics, android.graphics.drawable, android.text, android.text.method, android.text.st | — |
| Square Liquid Glass | `square_liquid_glass` | 3 | create_settings | MethodHook, hook_method, android_utils, find_class | — |
| Status Adder | `status_adder` | 3 | add_menu_item, create_settings | hook_all_methods, android.graphics, android.util, android.view, android.widget, android_utils, find_class, jclass, org.t | get_connections_manager, get_notification_center |
| Stella | `stella` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_all_methods, android.content, android.graphics, android.net, android.view, android.widget, android_util | — |
| Sticker Hints | `sticker_hints_ecubz` | 3 | add_menu_item, add_on_send_message_hook, create_settings | MethodHook, hook_all_methods, android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui, dyna | — |
| Streaks | `tg-streaks` | 3 | add_menu_item, create_settings | MethodHook, hook_all_methods, android.content, android.graphics, android.net, android.os, android.util, android.webkit,  | — |
| Subfolders | `subfolders` | 3 | create_settings | MethodHook, hook_method, android.graphics.drawable, android.util, android.view, android.widget, android_utils, find_clas | — |
| SwagSafe | `mnd_swagsafe` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_method, android.os, android_utils, dynamic_proxy, find_class | — |
| TempSub | `temp_sub` | 3 | add_menu_item, create_settings | MethodHook, hook_all_methods, android.graphics.drawable, android.view, android.widget, android_utils, find_class, org.te | — |
| Text Toolbar | `text_toolbar` | 3 | create_settings | MethodHook, hook_method, android.content, android.graphics, android.text, android.util, android.view, android.widget, an | — |
| Todo List | `todo_list` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.content.res, android.graphics, android.graphics.drawable, android.text, android.text.st | — |
| Transcriber | `whisper_transcribe` | 3 | create_settings | MethodHook, MethodReplacement, hook_method, android.content, android.net, android_utils, find_class | — |
| Translatica | `translatica` | 3 | add_menu_item, add_on_send_message_hook, create_settings | MethodHook, MethodReplacement, hook_all_methods, hook_method, android.content, android.content.res, android.graphics.dra | get_send_messages_helper |
| TranslatorPlus | `translatorplus` | 3 | add_on_send_message_hook, create_settings | MethodHook, MethodReplacement, hook_all_methods, hook_method, android_utils, jclass | — |
| UiTweaks | `ui_tweaks` | 3 | add_hook, add_on_send_message_hook, create_settings, pre_request_hook | MethodHook, MethodReplacement, hook_all_methods, hook_method, android.content, android.graphics, android.graphics.drawab | Custom, get_connections_manager, get_messages_storage, get_notification_center, get_send_messages_helper |
| Unlim favorite stickers | `favstickers` | 3 | — | MethodHook, hook_method, android_utils, find_class, jclass | — |
| Unlimited GIFs | `Unlimited_GIFs` | 3 | — | MethodHook, MethodReplacement, hook_all_constructors, hook_method, android_utils, find_class, jclass | — |
| Unlimited Pins | `misha_unlimited_pins` | 3 | add_hook, create_settings, on_update_hook, post_request_hook, pre_request_hook | MethodHook, hook_method, android_utils, com.exteragram.messenger.plugins, jclass | — |
| Unread Summary | `unread_summary` | 3 | create_settings | hook_method, android.content, android.content.res, android.graphics, android.graphics.drawable, android.net, android.tex | — |
| UserInfoSaver | `user_info_saver` | 3 | — | MethodHook, MethodReplacement, jclass | — |
| UtilitiesPro | `utilities_pro` | 3 | add_hook, create_settings, pre_request_hook | MethodHook, MethodReplacement, hook_method, android.content, android.os, android.view, android_utils, androidx.core.cont | get_file_loader |
| Vanguard | `vanguard` | 3 | add_hook, add_menu_item, add_on_send_message_hook, create_settings, on_update_hook | MethodHook, hook_method, android.animation, android.content, android.graphics, android.graphics.drawable, android.text,  | — |
| Vanilla Music Player | `shareui_vanillamusicplayer` | 3 | — | MethodReplacement, hook_method, find_class | — |
| Voice Changer (Rust DSP) | `voice_changer_rust` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android_utils, dynamic_proxy, find_class, jclass | — |
| Voice Changer Pro | `voice_changer_pro` | 3 | add_menu_item, create_settings | MethodHook, hook_all_methods, hook_method, android_utils, dynamic_proxy, find_class, jclass | — |
| Voice Changer RT | `voice_changer_rt` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android_utils, dynamic_proxy, find_class, jclass | — |
| Voice Relay | `voice_relay` | 3 | create_settings | MethodHook, hook_all_methods, android.content, android_utils, find_class, jclass | — |
| Voice Search Pro v3 | `voice_search_pro_v3` | 3 | — | MethodHook, hook_all_methods, android_utils, dynamic_proxy, find_class, jclass | get_media_data_controller, get_notification_center |
| Voice Timing | `voice_timing` | 3 | add_on_send_message_hook, create_settings | hook_method, android_utils, dynamic_proxy, find_class, jclass | — |
| VoiceChanger | `voice_changer` | 3 | add_menu_item, create_settings | hook_method, android_utils, com.exteragram.messenger.plugins, com.exteragram.messenger.plugins.ui, find_class | — |
| Volume Scroll | `volume_scroll` | 3 | create_settings | MethodHook, hook_all_methods, android_utils, find_class, jclass | — |
| WS-Bypass | `wsbypass` | 3 | add_menu_item, create_settings | MethodHook, hook_all_methods, android.content, android.net, android_utils, dynamic_proxy, find_class, jclass, org.telegr | — |
| X-Assist | `x_assist` | 3 | add_menu_item, add_on_send_message_hook, create_settings, on_update_hook | MethodHook, MethodReplacement, hook_method, android.content, android.graphics, android.graphics.drawable, android.net, a | send_audio, send_document, send_photo |
| ZwyLib | `zwylib` | 3 | add_on_send_message_hook, create_settings | MethodHook, MethodReplacement, android.content, android.os, android.text, android.util, android.view, android.widget, an | Custom, get_file_loader, get_media_data_controller, get_notification_center |
| Анимированные касания | `animtou` | 3 | add_menu_item, create_settings | MethodHook, hook_method, android.graphics, android.os, android.view, android_utils, com.exteragram.messenger.preferences | Custom |
| Анти-бот-Инлайн 🥷 | `anti_via_bot` | 3 | — | MethodHook, hook_method, android_utils, dynamic_proxy, find_class | — |
| День недели | `etg_weekday` | 3 | create_settings | MethodHook, hook_all_methods, jclass | — |
| Латинский русский | `LatRussLang` | 3 | add_menu_item, add_on_send_message_hook, create_settings | MethodHook, android_utils, find_class, org.telegram.ui, org.telegram.ui.ActionBar, org.telegram.ui.Cells | — |
| Лист реквизитов | `list_of_rekv` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_method, android.content, android_utils, com.exteragram.messenger.plugins, find_class | — |
| Меню доступных команд | `list_of_commands` | 3 | add_on_send_message_hook, create_settings | MethodHook, hook_method, android_utils, find_class | — |
| Мут в ЛС | `mute_ls` | 3 | add_hook, add_menu_item, add_on_send_message_hook, create_settings, on_update_hook | MethodHook, hook_method, android_utils, dynamic_proxy, find_class | — |
| Редактор кружков | `rounds_manager` | 3 | create_settings | MethodHook, MethodReplacement, hook_method, android_utils, find_class, jclass | — |
| Смещение кнопок в кружках | `VidMsgBtnOfst` | 3 | create_settings | MethodHook, hook_method, android_utils, find_class | — |
| Таймер голосовых: прошедшее/общее | `second_voice` | 3 | create_settings | hook_method, android.text, android_utils, find_class, org.telegram.ui.ActionBar | — |
| 𝖲𝖾𝗍𝗍𝗂𝗇𝗀𝗌 𝖫𝗂𝗊𝗎𝗂𝖽 𝖦𝗅𝖺𝗌𝗌 | `setliquid_glass` | 3 | create_settings | MethodHook, hook_method, android.graphics, android.os, android_utils, find_class | — |
| 🗂 Auto Sort Chats | `auto_sort_chats_ecubz` | 3 | create_settings | MethodHook, hook_method, android_utils, com.exteragram.messenger.plugins, find_class | — |
