# Button

![Buttons default, primary and destructive, in each state: default, hover, focus-visible, active and disabled](button.png "ember · button")

<!-- chrome -->
Matches Chrome within 0.43% of its pixels (threshold 0.66%).
<!-- /chrome -->

```go
save := kit.Button("Save", kit.Primary())
```

| Option | Default | |
|---|---|---|
| `kit.Primary()` | plain | the accent colour: the call to action |
| `kit.Destructive()` | plain | red: an action that loses something |
| `ui.Disabled()` | enabled | greyed out, takes no press |

| Event | When |
|---|---|
| `ui.Clicked{Node}` | a click, Enter or Space while focused, the pad's South, or automation's press |

## Its look

What a program writes wins over the button's own look: any rule of its sheets, any class, or `ui.Styled` on the button. A style given to the button can have states of its own:

```go
blue := style.New(
	style.BackgroundColor(style.Hex("#2a4a7a")),
	style.When(
		style.Hovered,
		style.BackgroundColor(style.Hex("#3a5f98")),
	),
)

save := kit.Button("Save", ui.Styled(blue))
```

To change the buttons of a page or a panel, set the variables they are drawn from, there or on anything above:

| Go | In a sheet | What it draws | Until it is set |
|---|---|---|---|
| `kit.ButtonColor` | `--button-color` | the background | a brown of its own |
| `kit.ButtonHoverColor` | `--button-hover-color` | the background under the pointer | `kit.HoverColor` |
| `kit.ButtonActiveColor` | `--button-active-color` | the background held down | `kit.ActiveColor` |
| `kit.ButtonTextColor` | `--button-text-color` | the text | `kit.LightTextColor` |
| `kit.ButtonHoverTextColor` | `--button-hover-text-color` | the text under the pointer | `kit.AccentColor` |
| `kit.ButtonActiveTextColor` | `--button-active-text-color` | the text held down | `kit.AccentColor` |
| `kit.ButtonTextShadowColor` | `--button-text-shadow-color` | the shadow under the text | black, a little clear |

- **`kit.Primary()` and `kit.Destructive()` set these variables on the button,** so a value set above does not reach a button of either role. What such a button holds takes them too, as the plain buttons in the menu of a `kit.MenuButton`.
- **Every kit button has the class `kit-button`,** for a rule of a sheet. `kit.Primary()` and `kit.Destructive()` add `kit-primary` and `kit-destructive`. Those two classes written by hand change nothing.

Automation: its `id`, else the slug of its text (`save`); `press`.

```
go run ./examples/92-ui-kit -element button
```
