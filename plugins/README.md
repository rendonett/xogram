# Коллекция плагинов xogram (101 шт.)

Все плагины самодостаточные (только стандартная библиотека Python 3 + API xogram/exteraGram), не требуют внешних зависимостей и проверены автотестом `python3 -I tests/test_plugins_pack.py`.

## Как установить

- В клиенте: **Меню → Plugins → Install from file** и выбери нужные `.plugin`-файлы.
- Или скопируй нужные файлы в `<папка профиля>/xogram/plugins/` (например `~/.local/share/xogram/xogram/plugins/`).

## Фильтры xogram Studio (10)

| Файл | Название | ID | Описание |
|---|---|---|---|
| `studio_chromatic_aberration.plugin` | **Studio: Chromatic Aberration** | `xogram_studio_chromatic` | Fast RGB chromatic aberration glitch filter shifting Red left and Blue right per row. |
| `studio_duotone.plugin` | **Studio: Duotone** | `xogram_studio_duotone` | Duotone color-ramp filter with presets (Cyber Cyan/Magenta, Sunset Purple/Gold, Emerald/Midnight, Crimson/Cream). |
| `studio_grayscale.plugin` | **Studio: Grayscale** | `xogram_studio_grayscale` | Fast Rec.709 luminance grayscale filter with configurable intensity (100% / 75% / 50%). |
| `studio_invert.plugin` | **Studio: Invert Colors** | `xogram_studio_invert` | Instant negative / color invert filter via 256-byte LUT (preserves alpha). |
| `studio_pixelate.plugin` | **Studio: Pixelate** | `xogram_studio_pixelate` | Fast mosaic / pixelate filter with configurable block size (4px / 8px / 16px / 32px). |
| `studio_posterize.plugin` | **Studio: Posterize** | `xogram_studio_posterize` | Ultra-fast LUT color posterization filter (2 / 4 / 6 / 8 levels per channel). |
| `studio_scanlines.plugin` | **Studio: CRT Scanlines** | `xogram_studio_scanlines` | Retro CRT horizontal scanlines filter darkening every Nth row with fast LUT slices. |
| `studio_sepia.plugin` | **Studio: Sepia** | `xogram_studio_sepia` | Warm vintage sepia tone filter using fast precomputed channel LUTs. |
| `studio_threshold.plugin` | **Studio: Ink Threshold** | `xogram_studio_threshold` | High-contrast black & white ink threshold filter (configurable 96 / 128 / 160 / 192). |
| `studio_vignette.plugin` | **Studio: Radial Vignette** | `xogram_studio_vignette` | Smooth radial vignette darkening filter (Subtle / Medium / Strong) with fast analytical row LUTs. |

## Расширения Заметок (xogram Notes) (8)

| Файл | Название | ID | Описание |
|---|---|---|---|
| `notes_daily_journal.plugin` | **Notes: Daily Journal** | `xogram_notes_daily` | Create (if missing) and open Daily/YYYY-MM-DD.md with a structured Daily Journal template. |
| `notes_frontmatter.plugin` | **Notes: YAML Frontmatter** | `xogram_notes_frontmatter` | Insert or update YAML frontmatter (title, created, updated, tags) at the top of the open note. |
| `notes_link_extractor.plugin` | **Notes: Link Extractor** | `xogram_notes_links` | Extract all URLs, emails, and [[wikilinks]] into an Extracted Links section or a dedicated note. |
| `notes_meeting_template.plugin` | **Notes: Meeting Template** | `xogram_notes_meeting` | Insert a clean Meeting Notes Markdown template at cursor (Date, Attendees, Agenda, Decisions, Action Items). |
| `notes_stats.plugin` | **Notes: Statistics** | `xogram_notes_stats` | Display word count, chars, headings, open/done tasks, #tags, [[wikilinks]], and reading time. |
| `notes_table_formatter.plugin` | **Notes: Table Formatter** | `xogram_notes_table_fmt` | Format and column-align Markdown pipe tables (\| ... \|) in the selection or entire note. |
| `notes_task_sorter.plugin` | **Notes: Task Sorter** | `xogram_notes_task_sorter` | Sort consecutive Markdown task blocks so unchecked (- [ ]) tasks come before completed (- [x]) tasks. |
| `notes_toc_generator.plugin` | **Notes: TOC Generator** | `xogram_notes_toc` | Parse headings (# to ####) and insert or update a Markdown Table of Contents (<!-- TOC -->). |

## Форматирование текста и типографика (25)

| Файл | Название | ID | Описание |
|---|---|---|---|
| `acronym_expander.plugin` | **Acronym & Snippet Expander** | `xogram_acronym_expander` | Expands ;shrug, ;lenny, ;check, ;warn, and user-defined custom rules in outgoing messages. |
| `ascii_table.plugin` | **ASCII Table** | `xogram_ascii_table` | Formats pipe-separated or CSV lines with .table into aligned Unicode tables in monospace. |
| `auto_capitalize.plugin` | **Auto Capitalize** | `xogram_auto_capitalize` | Automatically capitalizes sentence starts (skipping URLs, commands, and code) with optional trailing period. |
| `bullet_formatter.plugin` | **Bullet Formatter** | `xogram_bullet_formatter` | Formats .list a; b; c into bullet lists and .num a; b; c into numbered lists. |
| `case_switcher.plugin` | **Case Switcher** | `xogram_case_switcher` | Transforms text before sending with .upper, .lower, .title, .swap, .camel, .snake, and .kebab. |
| `emoji_letters.plugin` | **Emoji Letters** | `xogram_emoji_letters` | Converts A-Z and 0-9 into regional indicator and keycap emojis with .regional <text>. |
| `find_replace_cmd.plugin` | **Find & Replace (.sed)** | `xogram_find_replace` | Performs regex or literal replacement before sending with .sed /pattern/replacement/ text. |
| `keyboard_layout_fix.plugin` | **Keyboard Layout Fix** | `xogram_keyboard_layout_fix` | Converts EN/RU QWERTY/JCUKEN keyboard layout with .fix <text> or optional auto-detect. |
| `line_sorter.plugin` | **Line Sorter** | `xogram_line_sorter` | Processes multiline messages with .sort, .rsort, .uniq, and .shuffle. |
| `lorem_ipsum.plugin` | **Lorem Ipsum Generator** | `xogram_lorem_ipsum` | Generates N placeholder sentences with .lorem [count] or paragraphs with .loremp [count]. |
| `markdown_stripper.plugin` | **Markdown Stripper** | `xogram_md_stripper` | Strips Markdown & entities with .plain <text> and adds a message context menu plain-text preview. |
| `mock_case.plugin` | **Mock Case** | `xogram_mock_case` | Alternates letter case with .mock <text> (supports English, Russian, and Unicode letters). |
| `monospace_banner.plugin` | **Monospace Banner** | `xogram_banner` | Wraps .banner <text> inside Unicode box borders (Single, Double, Rounded, Heavy) in monospace. |
| `progress_bar.plugin` | **Progress Bar** | `xogram_progress_bar` | Renders Unicode progress bars from percentages or fractions (.bar 75, .bar 3/4 Label). |
| `quote_card.plugin` | **Quote Card** | `xogram_quote_card` | Formats .quote Author \| Quote text into a clean attributed Telegram blockquote. |
| `small_caps.plugin` | **Small Caps** | `xogram_small_caps` | Converts Latin and Cyrillic text to Unicode small caps via .sc <text> or always-on mode. |
| `smart_typographer.plugin` | **Smart Typographer** | `xogram_smart_typographer` | Replaces --, ..., (c)/(r)/(tm), arrows, and optional smart quotes while skipping code blocks. |
| `strikethrough_quick.plugin` | **Quick Strike & Spoiler** | `xogram_strikethrough_quick` | Converts inline ~~strike~~ and \|\|spoiler\|\| markers into Telegram formatting entities. |
| `superscript_subscript.plugin` | **Superscript & Subscript** | `xogram_super_sub` | Converts .sup / .sub commands or inline ^word / _word into Unicode superscripts and subscripts. |
| `text_reverser.plugin` | **Text Reverser** | `xogram_text_reverser` | Reverses characters with .rev <text> and reverses word order with .revw <text>. |
| `transliterate.plugin` | **Transliterate RU/EN** | `xogram_transliterate` | Transliterates Cyrillic <-> Latin with .tr (auto), .tren (RU->EN), and .trru (EN->RU). |
| `upside_down.plugin` | **Upside Down Text** | `xogram_upside_down` | Flips text upside-down in Unicode and reverses character order with .flip <text>. |
| `vaporwave_text.plugin` | **Vaporwave Text** | `xogram_vaporwave` | Converts ASCII text into fullwidth aesthetic text (ｖａｐｏｒｗａｖｅ) with .vw <text>. |
| `word_stats_inspector.plugin` | **Word & Stats Inspector** | `xogram_word_stats` | Adds a message context menu item showing chars, UTF-16 units, words, lines, and reading time. |
| `zalgo_text.plugin` | **Zalgo Text** | `xogram_zalgo` | Adds Unicode combining diacritics with .zalgo <text> at Low, Medium, or High intensity. |

## Продуктивность, приватность и анти-спам (26)

| Файл | Название | ID | Описание |
|---|---|---|---|
| `anti_spoiler.plugin` | **Anti-Spoiler** | `xogram_anti_spoiler` | Shows spoilers right away: removes spoiler formatting from text and the blur from media. xogram-only (uses on_incoming_message_hook). |
| `auto_signature.plugin` | **Auto Signature** | `xogram_auto_signature` | Append a customizable signature to outgoing messages (skips ! and / commands). |
| `bookmark_to_notes.plugin` | **Bookmark to Notes** | `xogram_bookmark_to_notes` | Append any Telegram message (with timestamp and peer info) to a Markdown note in xogram Notes. |
| `caps_softener.plugin` | **Caps Softener** | `xogram_caps_softener` | Automatically convert ALL-CAPS incoming shouting into readable sentence case. |
| `character_limit_guard.plugin` | **Character Limit Guard** | `xogram_char_limit_guard` | Guard outgoing messages against a configurable character limit with toast warning, cancel, or clean truncation. |
| `checklist_maker.plugin` | **Checklist Maker** | `xogram_checklist_maker` | Format '.todo item1; item2; *item3' into a Unicode checklist (prefix with * for already checked). |
| `code_block_wrapper.plugin` | **Code Block Wrapper** | `xogram_code_wrapper` | Format '.code <lang> <code>' into a native Telegram syntax-highlighted code block. |
| `countdown_builder.plugin` | **Countdown Builder** | `xogram_countdown` | Replace '.cd YYYY-MM-DD [HH:MM] [label]' with a formatted countdown like '⏳ Launch: 12d 4h 30m'. |
| `delayed_schedule.plugin` | **Quick Schedule** | `xogram_quick_schedule` | Schedule outgoing messages using '.in 15m <text>', '.in 2h30m <text>', '.in 1d <text>', or '.at HH:MM <text>'. |
| `domain_safety_check.plugin` | **Domain Safety Check** | `xogram_domain_safety` | Context menu inspector that checks message links for punycode, raw IPs, @ credentials, and masked URLs. |
| `duplicate_guard.plugin` | **Duplicate Guard** | `xogram_duplicate_guard` | Block accidental duplicate sends of the exact same message to the same chat within a cooldown. |
| `invisible_char_detector.plugin` | **Invisible Char Detector** | `xogram_invisible_detector` | Context menu tool to detect zero-width chars, BiDi overrides, and mixed Cyrillic/Latin homoglyphs. |
| `keyword_mute_filter.plugin` | **Keyword Mute Filter** | `xogram_keyword_mute` | Hide or replace incoming messages containing user-configured keywords. |
| `link_tracker_stripper.plugin` | **Link Tracker Stripper** | `xogram_link_tracker_stripper` | Strip utm_*, fbclid, gclid, yclid, si, igshid, and other tracking params from URLs. |
| `mention_all_cleaner.plugin` | **Mention & Highlight Guard** | `xogram_mention_guard` | Suppress noisy @all/@everyone/@here pings and show a toast alert for custom highlight words. |
| `message_diff_inspector.plugin` | **Message Diff Inspector** | `xogram_msg_diff` | Compare any two messages via context menu ('Set as Diff Base' & 'Compare with Diff Base'). |
| `outgoing_link_markdown.plugin` | **Markdown Links** | `xogram_md_links` | Convert Markdown [label](https://url) links in outgoing messages into native Telegram text links. |
| `pomodoro_timer.plugin` | **Pomodoro Timer** | `xogram_pomodoro` | Start background Pomodoro focus/break sessions with '.pomo [minutes]' or from the drawer menu. |
| `quick_snippets.plugin` | **Quick Snippets** | `xogram_quick_snippets` | Expand .1 to .5 shortcuts (or a custom prefix) into configurable quick-reply templates. |
| `quote_reply_copy.plugin` | **Quote to Active Note** | `xogram_quote_copy` | Context menu action to format a message as a Markdown quote and insert it into the active xogram Note. |
| `reading_time_tag.plugin` | **Reading Time Tag** | `xogram_reading_time` | Prepend [~N min read] to long outgoing messages and estimate reading time from the message context menu. |
| `regex_incoming_filter.plugin` | **Regex Incoming Filter** | `xogram_regex_filter` | Hide or redact incoming messages matching user-configured regular expression patterns. |
| `sensitive_spoiler.plugin` | **Sensitive Data Spoiler** | `xogram_sensitive_spoiler` | Automatically wrap credit cards, emails, phone numbers, and API tokens in Telegram spoilers before sending. |
| `silent_mode_toggle.plugin` | **Silent Mode Toggle** | `xogram_silent_mode` | Send silent messages with '.s <text>' or enable Always Silent mode in settings. |
| `spoiler_all_cmd.plugin` | **Spoiler Command (.sp)** | `xogram_spoiler_cmd` | Wrap an entire outgoing message in a Telegram spoiler using '.sp <text>'. |
| `zero_width_cleaner.plugin` | **Zero-Width Cleaner** | `xogram_zero_width_cleaner` | Strip invisible zero-width and BiDi control characters from outgoing and/or incoming messages. |

## Конвертеры, калькуляторы и Dev-инструменты (25)

| Файл | Название | ID | Описание |
|---|---|---|---|
| `aspect_ratio_calc.plugin` | **Aspect Ratio Calc** | `xogram_aspect_calc` | Computes aspect ratio, megapixels, and scaled dimensions via .aspect |
| `base64_tool.plugin` | **Base64 Tool** | `xogram_base64` | Encodes (.b64), decodes (.b64d), and adds a 'Decode Base64' message context menu |
| `base_converter.plugin` | **Base Converter** | `xogram_base_conv` | Converts numbers across decimal, hex, binary, and octal (.base/.hex/.bin/.oct) |
| `bitrate_filesize.plugin` | **Bitrate & Filesize Calc** | `xogram_bitrate_calc` | Calculates media file size from bitrate or target bitrate from size (.media) |
| `chmod_calc.plugin` | **Chmod Calculator** | `xogram_chmod_calc` | Converts Unix chmod modes between octal (755) and symbolic (rwxr-xr-x) (.chmod) |
| `cidr_subnet_calc.plugin` | **CIDR Subnet Calculator** | `xogram_cidr_calc` | Computes IPv4/IPv6 network, broadcast, netmask, host range, and counts (.cidr) |
| `color_converter.plugin` | **Color Converter** | `xogram_color_conv` | Converts HEX/RGB/HSL colors to HEX, RGB, HSL, HSV, CMYK + WCAG contrast (.color) |
| `cron_explainer.plugin` | **Cron Explainer** | `xogram_cron_explain` | Translates 5-field cron expressions into human-readable schedules (.cron) |
| `hash_generator.plugin` | **Hash Generator** | `xogram_hash_gen` | Computes md5, sha1, sha256, sha512, or blake2b digests via .hash |
| `http_status_lookup.plugin` | **HTTP Status Lookup** | `xogram_http_status` | Looks up or searches HTTP status codes with descriptions via .http |
| `inline_calculator.plugin` | **Inline Calculator** | `xogram_calc` | Evaluates math expressions safely with .calc <expr> |
| `json_formatter.plugin` | **JSON Formatter** | `xogram_json_fmt` | Validates, pretty-prints (.json), and minifies (.jsonmin) JSON in code blocks |
| `jwt_decoder.plugin` | **JWT Decoder** | `xogram_jwt_decoder` | Safely decodes JWT header/payload and inspects exp/iat claims (.jwt + context menu) |
| `morse_code.plugin` | **Morse Code** | `xogram_morse` | Encodes/decodes Morse code (Latin, Cyrillic, digits, punctuation) via .morse / .unmorse |
| `nato_phonetic.plugin` | **NATO Phonetic** | `xogram_nato` | Spells text in the ICAO/NATO phonetic alphabet with .nato <text> |
| `password_generator.plugin` | **Password Generator** | `xogram_passgen` | Generates cryptographic passwords (.pass) and passphrases (.passphrase) with optional spoiler |
| `percentage_calc.plugin` | **Percentage Calculator** | `xogram_pct_calc` | Calculates percentages, deltas, ratios, and +/- percent via .pct |
| `regex_tester.plugin` | **Regex Tester** | `xogram_regex_test` | Tests regular expressions against text and lists matches/groups (.re /pat/flags text) |
| `roman_numerals.plugin` | **Roman Numerals** | `xogram_roman` | Converts between Arabic integers (1–3999) and Roman numerals via .roman |
| `sql_formatter.plugin` | **SQL Formatter** | `xogram_sql_fmt` | Uppercases SQL keywords and formats clauses inside a SQL code block (.sql) |
| `timezone_converter.plugin` | **Timezone Converter** | `xogram_tz_conv` | Converts times between timezones with .tz now or .tz HH:MM FROM TO |
| `unit_converter.plugin` | **Unit Converter** | `xogram_unit_conv` | Converts units across length, mass, temperature, data, speed, and time via .conv |
| `unix_timestamp.plugin` | **Unix Timestamp** | `xogram_timestamp` | Converts between Unix epochs and human-readable dates via .ts |
| `url_encoder.plugin` | **URL Codec & Parser** | `xogram_url_codec` | Percent-encodes (.urlencode), decodes (.urldecode), and dissects URLs (.urlparse) |
| `uuid_generator.plugin` | **UUID & Token Generator** | `xogram_uuid_gen` | Generates UUIDv4 (.uuid), Crockford Base32 ULIDs (.ulid), and tokens (.token) |

## Игры, социалка и анализ текста (7)

| Файл | Название | ID | Описание |
|---|---|---|---|
| `ascii_sparkline.plugin` | **ASCII Sparkline** | `xogram_sparkline` | Draw inline Unicode sparklines (.spark 1 4 2 8 5 7 3 -> ▁▄▂█▅▇▃) with min/max/avg summary. |
| `dice_roller.plugin` | **Dice Roller** | `xogram_dice_roller` | Roll RPG dice (.roll 2d20+5, .roll d100), flip coins (.coin), and pick random numbers (.rand min max). |
| `kaomoji_picker.plugin` | **Kaomoji Picker** | `xogram_kaomoji` | Insert Unicode kaomoji with .kao <name> (shrug, lenny, tableflip, cat, hug, dance, list, and more). |
| `magic_8ball.plugin` | **Magic 8-Ball** | `xogram_magic_8ball` | Ask a yes/no question with .8ball <question> for a classic EN or RU Magic 8-Ball answer. |
| `random_picker.plugin` | **Random Picker** | `xogram_random_picker` | Pick a random option with .choose a \| b \| c (supports weights like a:3 \| b:1). |
| `text_scrambler.plugin` | **Text Scrambler** | `xogram_scrambler` | Scramble interior letters of each word while keeping first and last letters intact (.scramble <text>, EN + RU). |
| `word_frequency.plugin` | **Word Frequency** | `xogram_word_freq` | Analyze top frequent words and vocabulary richness via .freq <text> or message context menu. |
