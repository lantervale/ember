# What each system gives

What a program gets from macOS, Windows and Linux, in one table: **yes** where the system gives it, **no** where it doesn't yet (the program runs, and the call changes nothing), **partly** where something less comes. Each row says where the feature is described. It is read from `platform/desktop`, where each system's code lives.

## Window

| What a program gets | macOS | Windows | Linux |
|---|---|---|---|
| Several windows, sizes and limits, fullscreen, close rules, vsync ([A window](01-a-window.md), [Multiple windows](02-multiple-windows.md)) | yes | yes | yes |
| Its own title bar: the content under the system's buttons, `TitleBarArea`, `StartDrag` ([A window](01-a-window.md#drawing-your-own-title-bar)) | yes | no: the system's bar stays above the content | no: the same |
| The window's icon, `platform.Icon` ([A window](01-a-window.md)) | no: a macOS window has none; the app's icon is its bundle's | yes | yes on X11; no on Wayland, which GLFW cannot set it on |
| Always on top, `platform.AlwaysOnTop` | yes | yes | yes on X11; no on Wayland, where GLFW has not implemented it |
| A message box when the program cannot start or crashes ([A window](01-a-window.md#when-it-fails)) | no: the log, and the terminal that started it | yes | no: the same |

## Input

| What a program gets | macOS | Windows | Linux |
|---|---|---|---|
| Keyboard, mouse, text and the cursors, picture cursors too ([Input](../08-input/README.md)) | yes | yes | yes |
| A wheel told from a trackpad's smooth scroll ([Document](../05-ui/01-document.md)) | yes | yes | partly: Wayland tells, X11's wheel is always notches |
| Text inserted whole, from the emoji picker | yes | partly: typed characters | partly: typed characters |
| A locked pointer: hidden, held in the window, read by deltas with no edge ([Pointer lock](../08-input/03-pointer-lock.md)) | yes | no: the pointer stays free | no: the same |
| Gamepads ([Gamepads](../08-input/05-gamepads.md)) | yes | yes | yes |
| Rumble | yes, macOS 11 and later | no | no |
| Trackpad touches and gestures ([Touch](../08-input/06-touch.md), [Gestures](../08-input/07-gestures.md)) | yes | no | no |
| The clipboard's text | yes | yes | yes |
| The clipboard's HTML, a rich copy of a selection ([Document](../05-ui/01-document.md)) | yes | yes | no: the text alone |

## System

| What a program gets | macOS | Windows | Linux |
|---|---|---|---|
| What the user chose: appearance, motion, contrast, selection colours, languages ([Windows](README.md#the-systems-appearance-and-languages)) | yes | yes | yes |
| Forced colours | no: macOS has none | yes | no |
| Menus ([Menus](04-menus.md)) | yes: the top bar | partly: a bar in the window | partly: a bar in the window |
| A menu of the system's own at the pointer, `PopUpMenu` ([Menus](04-menus.md#a-menu-at-the-pointer)) | yes, with its own items on selected text when asked | yes, without icons | no: `PopUpMenu` is false, the program draws its own |
| File dialogs: Open and Save ([Dialogs and files](03-dialogs-and-files.md)) | yes | no: answered at once with no path | no: the same |
| Files and links the system hands the program ([Dialogs and files](03-dialogs-and-files.md#files-and-links-the-system-opens)) | yes, from an app bundle | no | no |
| Notifications ([Notifications](05-notifications.md)) | yes, from an app bundle | no | no |
| Keeping the display awake ([A window](01-a-window.md#keeping-the-display-awake)) | yes | no | no |
| A tray icon, and the Dock icon's badge, bounce and menu ([The tray and the Dock](06-tray-and-dock.md)) | yes | no | no |
| The system's quit and reopen: Quit in the menu, a click on the Dock icon with no window | yes | no | no |

## What a no means

A call that no system answers changes nothing and reports nothing, so a program writes the same code for every system. Where it needs the feature on a system that has none, it draws it itself, as the menus are drawn in the window. The gaps of the UI are in [What is missing in the UI](../05-ui/10-missing.md).
