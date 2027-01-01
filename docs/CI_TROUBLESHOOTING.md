# CI, кроссплатформенная сборка и грабли GitHub Actions (`xogram`)

Этот документ фиксирует все реальные грабли, с которыми мы столкнулись при выводе `xogram v7.5.3` на автоматическую сборку **Windows x64 Portable (`.zip`)** и **Linux Universal AppImage (`x86_64`)** в GitHub Actions — чтобы при будущих апдейтах базы (`tdesktop 7.6+`) и новых фичах **никогда не наступать на них повторно**.

---

## 1. Windows MSVC / MSBuild (`windows-latest`)

### 1.1. `win.bat skip-release` пропускает Release-библиотеки
- **Симптом:** `prepare.py` с флагом `skip-release` собирает только Debug-версии `Qt6`, `OpenSSL`, `FFmpeg`, `tg_angle` и т.д. — дальнейшая сборка `--config Release` обречена.
- **Правило:** для релизов всегда вызывать `win.bat silent` (без `skip-release`).

### 1.2. `os.path.realpath` в `prepare.py` ломает junction и кэш
- **Симптом:** `prepare.py` делает `os.chdir(os.path.realpath(__file__) + '/../../../..')`. Если подсунуть `client` через `mklink /d`, `realpath` разворачивает симлинк, и `ThirdParty` + `Libraries\win64` пишутся в родительскую папку реального `client` (мимо папки `actions/cache`).
- **Правило:** никаких junction для `client` — задавать `TBUILD=%GITHUB_WORKSPACE%\xogram-src` и `LibrariesPath=%GITHUB_WORKSPACE%\xogram-src\Libraries\win64` напрямую.

### 1.3. `breakpad/dump_syms` падает без ATL (`atlbase.h`)
- **Симптом:** на этапе `[27/39] Libraries/breakpad` MSBuild падает с `C1083: Cannot open include file: 'atlbase.h'`.
- **Причина:** `dump_syms.vcxproj` нужен только для загрузки краш-символов Telegram, а у нас `-DDESKTOP_APP_DISABLE_CRASH_REPORTS=ON`. В самом `xogram` ATL нигде не используется.
- **Правило:** всегда ставить `set SKIP_DUMPSYMS=1` перед `win.bat silent`.

### 1.4. Конфликт тулсета MSVC (`v145` vs `-T v143` в `run_cmake.py`)
- **Симптом:** `Qt6Core.lib` / `Qt6Gui.lib` / `tg_angle.lib` при линковке `codegen_*` падают с `LNK2019` по векторным символам STL (`__std_rotate`, `__std_minmax_element_2u`, `__std_replace_copy_1`).
- **Причина:** `Eden-CI/msvc-dev-cmd` на `windows-latest` (VS 18 / 2026) собирает все 39 библиотек тулсетом `v145` (`14.52.x`), а `client/cmake/run_cmake.py` по умолчанию подставляет `-T v143` (VS 2022), если не передан явный `-T`.
- **Правило:** всегда передавать `-T host=x64` в `configure.bat` — это отключает подмену на `v143` и использует родной 64-битный тулсет `v145`.

### 1.5. Статический CRT `/MT` vs динамический `/MD` в `whisper.cpp` (`CMP0091`)
- **Симптом:** на финальной линковке `xogram.exe` вылетают десятки `LNK2005` (`msvcprt.lib(MSVCP140.dll) already defined in ayu_settings.obj`) и `LNK2019` (`__imp_erff`, `__imp_expm1f` в `ggml-cpu.lib`).
- **Причина:** `tdesktop` на Windows компилируется со статическим CRT (`/MT`), а `whisper.cpp` держит `cmake_minimum_required(3.14)` — из-за чего CMake **молча игнорирует** `-DCMAKE_MSVC_RUNTIME_LIBRARY=MultiThreaded` без политики `CMP0091=NEW`!
- **Правило:**
  1. Всегда передавать **оба** флага: `-DCMAKE_POLICY_DEFAULT_CMP0091=NEW -DCMAKE_MSVC_RUNTIME_LIBRARY=MultiThreaded`.
  2. Сразу после `cmake --install` прогонять 1-секундный fail-fast чек через `dumpbin /directives` по `whisper.lib`, `ggml.lib`, `ggml-cpu.lib`, `ggml-base.lib` — если найдено `DEFAULTLIB:MSVC(P)RT`, падать сразу на 8-й минуте, а не через 3 часа.

### 1.6. `Qt6Network.lib` (`QDnsLookup`) требует `dnsapi.lib`
- **Симптом:** `LNK2019: unresolved external symbol DnsFree / DnsQuery_W / DnsWriteQuestionToBuffer_W / DnsExtractRecordsFromMessage_W`.
- **Правило:** в `client/Telegram/CMakeLists.txt` линковать `$<$<BOOL:${WIN32}>:dnsapi>` к `Telegram`.

### 1.7. `LINK : fatal error LNK1102: out of memory` при генерации Release PDB
- **Симптом:** на 16 ГБ RAM раннера `link.exe` падает по OOM, пытаясь сгенерировать гигантский ~3.5 ГБ `.pdb` из 3009 `/Z7` `.obj`-файлов.
- **Ловушка CMake:** `common_options` (`INTERFACE`) дописывает `/DEBUG` **после** `target_link_options(Telegram PRIVATE /DEBUG:NONE)`, поэтому `PRIVATE /DEBUG:NONE` перетирается. Переменная `_LINK_` также читается **до** аргументов командной строки.
- **Правило:** между `configure.bat` и `cmake --build` патчить `client/out/Telegram/Telegram.vcxproj` (`<GenerateDebugInformation>false</GenerateDebugInformation>` + замена `/DEBUG` → `/DEBUG:NONE`) — это **не трогает флаги `cl.exe`** (0% сброса `ccache`!) и роняет пиковое потребление RAM линкера с ~18 ГБ до ~2.5 ГБ.

### 1.8. «Система не обнаружила `python312.dll`» на Windows (`/DEPENDENTLOADFLAG:0x800` и `SetDefaultDllDirectories`)
- **Симптом:** при запуске `xogram.exe` на Windows вылетает системная ошибка *«система не обнаружила python312.dll»*, хотя `python312.dll` лежит буквально рядом с `xogram.exe`! (К наличию официального Telegram на ПК это отношения не имеет.)
- **Причина (2 уровня):**
  1. `client/cmake/options_win.cmake` передаёт линкеру `/DEPENDENTLOADFLAG:0x800` (`LOAD_LIBRARY_SEARCH_SYSTEM32`), из-за чего Windows PE Loader ищет все статически прилинкованные DLL **только** в `C:\Windows\System32` и игнорирует папку рядом с `xogram.exe`.
  2. После старта `base_windows_safe_library.cpp` вызывает `SetDefaultDllDirectories(LOAD_LIBRARY_SEARCH_SYSTEM32)`, что ломает подгрузку `.pyd`-расширений Python (`_ssl.pyd` → `libssl-3.dll`, `cryptography`, `PIL`, `lxml`).
- **Правило:**
  1. В `release.yml` патчить `/DEPENDENTLOADFLAG:0x800` → `/DEPENDENTLOADFLAG:0xA00` (`APPLICATION_DIR | SYSTEM32`, CWD-hijack остаётся заблокированным!) и проверять через `dumpbin /loadconfig`.
  2. В `xogram_plugins.cpp` перед `py::initialize_interpreter` разрешать `LOAD_LIBRARY_SEARCH_DEFAULT_DIRS` + `AddDllDirectory` и `os.add_dll_directory` для `cExeDir()`, `python_home/` и `python_home/DLLs/`.
  3. Класть VC++ CRT redistributable DLLs (`vcruntime140*.dll`, `msvcp140.dll`) рядом с `xogram.exe` и в `python_home/`, и прогонять smoke-тест импортов Python прямо в CI.

### 1.9. Код-стайл C++, который прощает GCC, но ломает MSVC (`/WX` / `C2220`)
При написании нового кода в `client/Telegram/SourceFiles/xogram/` помнить 5 правил для MSVC:
1. **Никогда не называть переменные `near` или `far`** — `<Windows.h>` делает `#define near` / `#define far` (ломает `const auto near = ...`).
2. **Не использовать вложенные `[=]`-лямбды внутри внешних лямбд без `this`** (`[weak, ...]`) — MSVC падает с `C3493: 'this' cannot be implicitly captured`. Всегда писать явный список захвата `[weak, reply, ...]` и `QObject::connect(...)` + `ClassName::staticHelper(...)`.
3. **Избегать Most Vexing Parse:** `std::mt19937 rng{ uint32_t(expr()) };` вместо `rng(uint32_t(expr()))`.
4. **Не отбрасывать `[[nodiscard]]` без `(void)`** — MSVC с `/WX` валит `C4834` (GCC в нашем профиле молчал).
5. **Соблюдать порядок инициализации полей класса** в списке инициализации конструктора (`C5038` с `/WX`). Для `sqlite_orm.h` держать `_SILENCE_CXX17_CODECVT_HEADER_DEPRECATION_WARNING` на `WIN32`.

---

## 2. Ускорение CI через `ccache` (с 5 часов → до 27 минут!)

### 2.1. Почему `ccache 4.9.1` давал 11% hit, а `ccache 4.14.4` дал **99.20% Direct hit**
- **Ловушка:** на `windows-latest` в `PATH` лежит старый **`ccache 4.9.1`** из Strawberry Perl. Поддержка MSVC precompiled headers (`/Yc` + `/Yu`) появилась только в **`ccache 4.10+`**. Из-за этого `4.9.1` помечал все 13 PCH как `Uncacheable`, на каждом билде `stdafx.pch` получал новый timestamp/GUID, и все ~2650 `.cpp` давали `miss`!
- **Правило:**
  1. Перед `hendrikmuhs/ccache-action@v1.2` всегда скачивать свежий официальный `ccache` (`4.14.4+`) и класть его в начало `GITHUB_PATH`.
  2. Лимит кэша держать **`max-size: 4.5G`** (все 3009 `.obj` сжато занимают ~3.7 ГБ; при `1.5G–2.5G` кэш сам вытесняет ранние `.obj`).
  3. Для MSBuild использовать официальную обёртку `CLToolExe=cl.exe;CLToolPath=<wrapDir>;UseMultiToolTask=true;TrackFileAccess=false` (где `<wrapDir>\cl.exe` — копия `ccache.exe`, причём `<wrapDir>` **НЕ** добавляется в `PATH`) + `CCACHE_SLOPPINESS=pch_defines,time_macros,include_file_mtime,include_file_ctime` + `CCACHE_BASEDIR` + `CCACHE_NOHASHDIR=true`.
  4. На шаг сборки вешать `timeout-minutes: 285` (4 ч 45 мин) — если холодный прогрев не успевает до 6-часового килла GitHub, `post:` шаг `ccache-action` всё равно успевает сохранить накопленный кэш.
  5. В `cmd` после `cmake --build` сохранять `set BUILD_RC=%errorlevel%` до вызова `ccache -s`, иначе `ccache -s` затрёт код возврата на `0`!

### 2.2. Linux `ccache` внутри `centos_env`
- В конце `centos_env/Dockerfile` апстрим прописывает `ENV CCACHE_DISABLE=true` — нужно явно переопределять `-e CCACHE_DISABLE=0 -e CCACHE_DIR=/src/.ccache-linux` + `CCACHE_PCH_EXTSUM=true` + `CCACHE_SLOPPINESS=...` и после `docker run -u 0` возвращать права `sudo chown -R "$(id -u):$(id -g)" .ccache-linux`.

---

## 3. Linux AppImage (`centos_env` / Rocky Linux 8)

### 3.1. Патч `qtbase_6.12.1/0005-fix-race-in-windows-timers.patch`
- **Симптом:** сборка базового Docker-образа `centos_env` падает на Qt 6.12.1 с `error: patch failed: src/corelib/kernel/qeventdispatcher_win.cpp:624`.
- **Причина:** в `desktop-app/patches` коммит `9fe617ab` ломал применение `0005` без `qt6_windows7`; апстрим поправил это в `9750a8774dc61e734a665b9679d80efc82ee1294`.
- **Правило:** при обновлении `tdesktop` сверять пин `desktop-app/patches` в обоих файлах (`centos_env/Dockerfile` и `prepare.py`).

### 3.2. `FindPython3` в Rocky Linux 8 хватает `python3.12` без `-devel`
- **Симптом:** `Could NOT find Python3 (missing: Development.Embed) (found version "3.12.16")`, хотя `python3.11-devel` и `pybind11` стоят.
- **Правило:** явно передавать `-DPython3_EXECUTABLE="$(readlink -f /usr/bin/python3)" -DPython3_FIND_STRATEGY=LOCATION`.

### 3.3. Rocky Linux 8 ставит `whisper.cpp` в `lib64/` вместо `lib/`
- **Симптом:** без флага `-DCMAKE_INSTALL_LIBDIR=lib` `libwhisper.a` попадает в `/src/deps/whisper-install/lib64/`, и `CMakeLists.txt` (ищущий `/lib/libwhisper.a`) тихо собирает AppImage **без офлайн Whisper**.
- **Правило:** всегда передавать `-DCMAKE_INSTALL_LIBDIR=lib` при сборке `whisper.cpp` на Linux.

### 3.4. `docker/build-push-action@v6` ломает `download-artifact@v4`
- **Симптом:** `Publish GitHub Release` падает на `Unable to download artifact(s)` из-за автоматически созданного не-zip артефакта `*.dockerbuild`.
- **Правило:** выставлять `DOCKER_BUILD_RECORD_UPLOAD: false` на `docker/build-push-action` **и** задавать `pattern: "{windows-portable,linux-appimage}"` в `actions/download-artifact`.

### 3.5. Осторожно с апострофами внутри `docker run ... bash -lc '...'`
- Любой апостроф (даже в комментарии вроде `# Rocky's lib64`) закрывает одинарные кавычки. Переменные снаружи прокидывать через `-e VAR="$VAR"`, а не `'"$VAR"'`, и прогонять `bash -n` локально перед пушем.

### 3.6. `ccache` в контейнере `centos_env`: `invalid boolean environment variable value "0"/"false"`
- **Симптом:** после сборки `centos_env` первый вызов `cmake` (`whisper.cpp`) падает за 5 секунд с `ccache: error: invalid boolean environment variable value "0"` (или `"false"`).
- **Причина:** `centos_env/Dockerfile` выставляет `ENV CCACHE_DISABLE=true`, а в `ccache` булевы переменные **нельзя** выключать через `=0` или `=false` — для включения/переопределения нужно либо `unset CCACHE_DISABLE` внутри контейнера, либо `CCACHE_NODISABLE=1`.
- **Правило:** не передавать `-e CCACHE_DISABLE=...` в `docker run`, а делать `unset CCACHE_DISABLE` первой строкой внутри `bash -lc`, и для включения флагов писать `=1` (`CCACHE_COMPRESS=1`, `CCACHE_NOHASHDIR=1`, `CCACHE_PCH_EXTSUM=1`). Плюс `cache-to: type=gha,mode=min` для Docker Buildx, чтобы вместе с Windows укладываться в 10 ГБ кэша репозитория.

---

## 4. Репозитории, сабмодули и квоты GitHub Actions

1. **Все модифицированные сабмодули обязаны быть запушены в форки** (`rendonett/xogram-codegen`, `rendonett/xogram-lib_spellcheck`, `rendonett/xogram-lib_ui`) и прописаны в `client/.gitmodules`, а сам `client` — привязан как сабмодуль в `.gitmodules` корневого `rendonett/xogram`.
2. **Приватная репа = лимит 2000 минут/мес (Windows ×2)** — публичный `rendonett/xogram` даёт безлимитный бесплатный GitHub Actions и позволяет работать однострочнику `curl -fsSL https://raw.githubusercontent.com/rendonett/xogram/main/scripts/install.sh | bash`.
3. **Кэш GitHub Actions ограничен 10 ГБ на репо** — после апгрейда ключей кэша (как при переходе `ccache 4.9.1 → 4.14.4`) старые гигабайтные кэши нужно удалять через `gh cache delete <id>`, чтобы не упираться в лимит.
