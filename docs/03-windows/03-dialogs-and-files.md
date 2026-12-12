# Dialogs and files

A program asks the user for a file through the system's own Open and Save dialogs, and the system can hand it files and links to open: a double click in the Finder, a file dropped on its Dock icon, a link clicked in another program. Here a note is opened and saved through the dialogs, and a text file the system hands over opens in it.

![The notes window: a text area, and under it a status line with Open… and Save… buttons](files.png "ember · files")

## Asking for a file

A dialog is a value made with `platform.NewOpenDialog` or `platform.NewSaveDialog` and the options it needs. `win.Ask(dialog)` shows it over the window, as a sheet on macOS.

The program keeps running while the dialog is open: its frames never wait for the user. The answer comes later, as a `platform.DialogAnswered` event, once the user has chosen or cancelled ([decision 0270](../99-decisions/0270-a-file-dialog-answers-in-a-later-frame.md)):

| Field | What it holds |
|---|---|
| `Window` | The window the dialog was asked over. |
| `Dialog` | The dialog itself, so a program that asked several tells them apart, by `Saving()` or by keeping it. |
| `Paths` | The files or folders to open, or the one path to save to. Empty when the user cancelled. |

The options:

| Option | Dialogs | What it does |
|---|---|---|
| `platform.FileTypes("txt", "md")` | both | Only files with these extensions, with or without their dot, in any case. Without it, any file. |
| `platform.Multiple()` | Open | The user can choose several files. |
| `platform.Folders()` | Open | The user chooses folders instead of files. |
| `platform.SuggestedName("notes.txt")` | Save | The name offered, which the user can change. |
| `platform.StartIn(dir)` | both | The folder the dialog opens in. Without it, the system chooses, often the last folder the user went to. |

Each has a getter of the same name on the dialog, and `Saving()` says which kind it is. The buttons ask; the `files` system answers.

[notes.go](../../examples/11-files/notes.go)

## Files and links the system opens

When the system hands the program files, the World emits `platform.FilesOpened` as the next frame begins, with every path handed over since the last frame in `Paths`. A link comes as `platform.LinkOpened`, one per link, with its `URL`. The files and links a program is started with come with its first frame, so it reads them the same way whether it was running or not.

The system only hands a program what it says it opens. On macOS that is the app's `Info.plist`:

- `CFBundleDocumentTypes` lists the kinds of files it opens, by their content types, such as `public.plain-text`;
- `CFBundleURLTypes` lists the link schemes it answers to, such as `ember-notes`.

A program run with `go run` is no app and has no `Info.plist`, so it receives neither; bundled as an app, it does.

## Where it works

| | Dialogs | Files and links opened by the system |
|---|---|---|
| macOS | `NSOpenPanel` and `NSSavePanel`, as a sheet on the window | A double click in the Finder, a drop on the Dock icon, `open`, a link to a declared scheme |
| Windows, Linux, the web | Not yet: a dialog is answered at once with no path | Not yet: never emitted |

A capture or a hidden run shows no dialog and answers each with no path at once, as there is nobody to answer it.

A test answers in the user's place: `dialog.Answer(paths...)` once the program has asked it, or `dialog.Answer()` for a cancel, then a frame; for files and links, it emits `platform.FilesOpened` or `platform.LinkOpened` itself.

Every feature by system is in [What each system gives](07-what-each-system-gives.md).

## The World

[main.go](../../examples/11-files/main.go)

## Try it

[11-files](../../examples/11-files)
