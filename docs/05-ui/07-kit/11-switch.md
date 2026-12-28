# Switch

![Switches off and on, in each state: default, hover, focus-visible and disabled](switch.png "ember · switch")

<!-- chrome -->
Matches Chrome within 0.29% of its pixels (threshold 0.40%).
<!-- /chrome -->

```go
music := kit.Switch("Music", ui.Checked(true))
```

| Option | Default | |
|---|---|---|
| `ui.Checked(true)` | off | the knob right, the track in the accent colour |
| `ui.Disabled()` | enabled | text greyed out, takes no press |

```go
on := d.Checked(music)
d.SetChecked(music, false)
```

| Event | When |
|---|---|
| `ui.Edited{Node}`, `ui.Changed{Node}` | flipped: a click on the track or its text, Space while focused, the pad's South, or automation; `Node` is `kit.SwitchTrack(music)` |

Enter submits the form it is in, as in a text field. Without a form, the key is the program's.

What a program writes wins over its look: any rule of its sheets, any class, or `ui.Styled`, which among the options goes on the track. To change the switches of a page or a panel, set the variables they are drawn from, there or on anything above:

| Go | In a sheet | What it draws |
|---|---|---|
| `kit.SwitchColor` | `--switch-color` | the track while it is off; on, it is `kit.AccentColor` |
| `kit.SwitchKnobColor` | `--switch-knob-color` | the knob |

| CSS | |
|---|---|
| `.kit-switch` | the label round track and text, with `:hover` and `.kit-disabled` |
| `.kit-switch-track` | the track and knob, with `:checked` and `:focus-visible` |
| `.kit-switch-text` | the text |

Automation: a toggle named by its text (`music`); `press`, `set`.

```
go run ./examples/92-ui-kit -element switch
```
