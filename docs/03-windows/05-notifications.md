# Notifications

A program tells the user something while it is in the background with a notification of the system. Click **Notify me**: the forge's notification shows, and the page says what the system answered and which notification was clicked.

## A notifier

The notifier is an entity, `platform.NewNotifier()`, added to the World with the window. `Notify` shows a notification as the next frame begins:

- **ID** names it: the click on it says it, and a notification of the same ID still shown is replaced. Here each one has a new ID, so none replaces the one before.
- **Title** and **Text** are what the user reads.

[forge.go](../../examples/13-notifications/forge.go)

## The permission

The first notification asks the user's permission; `notes.Ask()` asks sooner, at a moment the program chooses. The system asks once, then answers what the user chose, in its settings too.

| `notes.Permission()` | When |
|---|---|
| `platform.NotifyUnknown` | before the system says, and in a test, a hidden run or a capture |
| `platform.NotifyAllowed` | the user let the program notify |
| `platform.NotifyDenied` | the user refused; the program's notifications are dropped |
| `platform.NotifyUnavailable` | the program cannot notify: on macOS outside an app bundle, and on Windows, Linux and the web for now |

The World emits `platform.NotifyPermissionChanged` once per change, the first answer included, and `platform.NotificationClicked` with the ID of each notification the user clicks. Both are emitted as a frame begins ([decision 0271](../99-decisions/0271-a-notification-is-a-notifiers-and-macos-shows-it-from-a-bundle.md)).

A test stands for the system with `notes.SyncPermission(platform.NotifyAllowed)` and `notes.SyncClicked("sword-1")`, and reads what the program asked with `notes.TakeNotifications()`.

## Where it works

| System | Notifications |
|---|---|
| macOS | shown from an app bundle with an identifier |
| Windows, Linux | not yet: the notifier says `NotifyUnavailable` and the program runs on |

A capture or a hidden run shows none either. Every feature by system is in [What each system gives](07-what-each-system-gives.md).

### On macOS

Run by `go run`, the program says `NotifyUnavailable` and runs on; `task package` makes the bundle (`go run github.com/lantervale/ember/tools/package` in a program of your own):

```bash
task package PKG=./examples/13-notifications NAME=notifications
open dist/notifications-darwin-arm64/notifications.app
```

The notification shows in front of the program as well as behind it. A click on one while the program isn't running opens it, but the program doesn't hear that click.

## The World

[main.go](../../examples/13-notifications/main.go)

## Try it

[13-notifications](../../examples/13-notifications)
