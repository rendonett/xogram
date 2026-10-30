# Платформы

## niri

tdesktop на Qt6 работает под Wayland нативно (`qt6-wayland`), поэтому на niri
клиент работает нормально. Есть нюансы, которые относятся к самому окружению, а не к клиенту:

| Что | Что нужно на niri |
|---|---|
| Иконка в трее | StatusNotifier-хост: панель с треем (waybar, ironbar, DMS/noctalia и т.п.) |
| Уведомления | демон уведомлений (mako, swaync, dunst, fnott) |
| Демонстрация экрана в звонках | `xdg-desktop-portal-gnome` (это рекомендованный порталом для niri) + PipeWire |
| Диалоги открытия файлов | `xdg-desktop-portal-gtk` или `-gnome` |
| Рамка окна | у tdesktop своя рамка; в настройках можно включить системную. niri сам не рисует декорации — можно оставить встроенную или отключить через `prefer-no-csd` в конфиге niri |
| Глобальные хоткеи | в Wayland ограничены (протокол global shortcuts через портал) |

## KDE Plasma

Лучший вариант из возможных: Qt-приложение в Qt-окружении. Трей, уведомления,
портал (`xdg-desktop-portal-kde`), демонстрация экрана, тема — всё работает
из коробки. Работает и под Wayland, и под X11.

## Windows (на будущее)

tdesktop/AyuGram — кроссплатформенный проект, Windows у них основная платформа.
Сборка под Windows документирована (`client/docs/building-win.md`): Visual Studio
2022, скрипт `Telegram/build/prepare/win.bat`, который сам собирает все
зависимости. Это долго (несколько часов в первый раз), но обходится без особых
танцев с бубном.

Чтобы портирование потом было безболезненным, придерживаемся правил с первого дня:
- Код xogram пишем на Qt/стандартном C++ без Linux-специфичных API
  (если нужно что-то системное — только через `platform/`-слой, как в tdesktop).
- Пути к данным и плагинам берём через существующие функции tdesktop (`cWorkingDir()`
  и т.п.), а не жёстко прописанные `~/.local/share`.
- Встроенный Python: на Linux — системный CPython; на Windows — официальный
  *embeddable* дистрибутив Python рядом с `.exe`. Код загрузчика не меняется, меняется
  только поставка (CMake).
- Плагины не должны полагаться на POSIX-вещи; в слое совместимости используем
  `pathlib`/`os.path`.
- Когда дойдём до CI (этап 9), можно добавить Windows-сборку в GitHub Actions,
  даже если сам ты ей не пользуешься. Так поломки под Windows будут видны сразу.

### Что уже учтено для Windows в коде xogram

- C++ часть плагинов — только Qt/STL + pybind11, без Linux-API.
- Поиск Python-рантайма: `XOGRAM_PYTHON_DIR` → `<папка exe>/python` (портативная раскладка) →
  `<exe>/../share/xogram/python` → `/usr/share/...` → исходники (dev-сборка).
- pip для `__requirements__`: берётся `python.exe` из встроенного дистрибутива или из PATH.
- Данные плагинов — в `cWorkingDir()/xogram/`, как и остальные данные клиента.

### План Windows-сборки (не проверялся)

1. Сборка tdesktop по `client/docs/building-win.md` (VS 2022, `prepare/win.bat`).
2. Для сборки: CPython 3.12+ x64 (заголовки и `pythonXY.lib`), `pip install pybind11` —
   `find_package(Python3 … Development.Embed)` и `find_package(pybind11 CONFIG)` найдут их,
   если передать `-Dpybind11_DIR=$(python -m pybind11 --cmakedir)`.
3. Поставка рядом с `xogram.exe`:
   - `pythonXY.dll` и `pythonXY.zip` из *embeddable* дистрибутива python.org;
   - `pythonXY._pth` со строками `pythonXY.zip`, `.`, `python`, `import site`;
   - папка `python/` = `client/Telegram/SourceFiles/xogram/python` + `api.tl` в `python/xogram_runtime/`.
4. CMake-правило установки для этого пока не написано — добавить, когда дойдём до реальной сборки.
