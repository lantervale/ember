# 0271. A notification is a notifier's, and macOS shows it from a bundle

- Status: Accepted
- Date: 2026-12-12
- Area: api
- Owner: engine

## Context

A program on ember could not tell the user something while it was in the background (ember#500). macOS shows a program's notifications only when it runs from an app bundle with an identifier, and its notification centre throws for a bare binary, as `go run` makes.

## Decision

- `platform.Notifier` is an entity, plain Go: `Notify(platform.Notification{ID, Title, Text})` shows one as the next frame begins, and the first asks the user's permission (`Ask` asks earlier). The World emits `platform.NotifyPermissionChanged` and `platform.NotificationClicked` as a frame begins, as the preferences' events (decision 0108).
- macOS shows them through UserNotifications, in front of the program too. Without a bundle identifier the platform never touches it and answers `platform.NotifyUnavailable`; a refusal is `NotifyDenied`. A notification the system won't show is dropped.
- The system answers on the main queue, which GLFW's polling never drains: while a notifier is in the World, the platform turns the main run loop once a frame, or no banner shows in front and no click is heard.
- Other systems answer `NotifyUnavailable` until each has a backend. A test, a hidden run and a capture ask and show nothing.

## Alternatives

- The older NSUserNotificationCenter: deprecated since macOS 11, and it also needs a bundle.
- `osascript display notification`: works from a bare binary, but runs a process for each, shows the notification as Script Editor's and never hears the click.
- A function call in place of an entity: the answers and the clicks arrive off the frame, and an entity's events are how the platform's other answers reach the program.

## Consequences

A packaged game notifies on macOS and hears the clicks; `go run` says it cannot. A click that launches a program not running yet isn't heard, as the platform starts the notification centre with the first notifier, after launch.
