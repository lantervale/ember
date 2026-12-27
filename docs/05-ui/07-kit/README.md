# Kit

The kit (`ember/kit`) is ember's own components, so a screen needs no stylesheet of its own: buttons, fields, forms, tables, menus, windows and dialogs. Each component is a ui element with a `kit-…` class, or a small composite where HTML has none, and `kit.Theme()` styles them all.

```go
doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	kit.Theme(),
)
doc.Body().Append(kit.Button("Save", kit.Primary()))
```

- A component takes `ui.Arg`s like any element, and kit's own options are `Arg`s too: `kit.Button("Save", kit.Primary(), ui.ID("save"))`.
- Everything the kit builds is an element of its own, `kit-box`, `kit-press`, `kit-line` for a field, `kit-tick` for a check, `kit-table-row`…, not a `div`, a `button`, an `input` or a `tr`. `kit.Theme()` lays them out, and [behaviours](../12-behaviours.md) make them work. Restyle one by its class: a rule for `button` leaves `kit.Button` as it is, and a rule for `.kit-button` reaches it. [An exported page](../08-chrome.md) writes each control under the HTML tag that does the same.
- Each page shows the component in every state, its options, its events, the classes a sheet restyles, and how automation records it.
- Each page also says how close it is to Chrome drawing the same page; [Matches Chrome](../08-chrome.md) has them all.

## Colours and text size

The kit draws from 13 variables. Give one another value with `style.Set`, on a class, on one element (`ui.Styled`) or on the whole page, and every component below follows:

```go
frost := style.Rule(
	selector.Class("frost"),
	style.Set(kit.PanelColor, style.RGBA(26, 43, 69, 0.96)),
	style.Set(kit.AccentColor, style.Hex("#8cc7f2")),
)

doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	kit.Theme(),
	ui.Styles(style.Sheet("frost", frost)),
)
doc.Body().Append(kit.Panel(ui.Class("frost"), kit.Button("Save")))
```

| Go | In a sheet | What it draws |
|---|---|---|
| `kit.PanelColor` | `--panel-color` | a panel's background |
| `kit.BorderColor` | `--border-color` | borders |
| `kit.LightTextColor` | `--light-text` | text |
| `kit.MutedColor` | `--muted-color` | quieter text, and a disabled control's |
| `kit.AccentColor` | `--accent-color` | what is chosen, in focus or under the pointer |
| `kit.HoverColor` | `--hover-color` | a control's background under the pointer |
| `kit.ActiveColor` | `--active-color` | a control's background held down |
| `kit.WindowColor` | `--window-color` | a window's background, those of fields, tables, thumbnails and progress bars, and the shadow of a button's text |
| `kit.WindowBarColor` | `--window-bar` | a window's title bar, and a menu's background |
| `kit.WindowEdgeColor` | `--window-edge` | a window's edge, and the thin lines of tables, dialogs and thumbnails; the tint of a chosen tab and of a row under the pointer |
| `kit.ButtonColor` | `--button-color` | a button's background, a switch's that is off, and that of a place chosen in a sidebar |
| `kit.DisabledColor` | `--disabled-color` | a disabled control's background |
| `kit.FontSize` | `--font-size` | the size of the text |

- **Set the text's size on the page's root,** `selector.Any().Root()`: on a class, `kit.FontSize` reaches only choices, menus and tooltips. `kit.LightTextColor` on a class reaches the components that draw their own text, such as buttons; a plain label keeps the root's.
- **A light palette** gives all of them: dark `kit.LightTextColor`, which is the text's whatever its name says, on light backgrounds, and a dark, nearly clear `kit.WindowEdgeColor`. A pop-up's chevron, a search field's magnifier and a slider's track keep their colours.
- **`style.AccentColor` is not `kit.AccentColor`:** the first sets the `accent-color` property, the second is a variable that holds a colour. `style.AccentColor(style.Var(kit.AccentColor))` gives the property the kit's colour. `BorderColor` and `FontSize` are in both packages too, and one taken for the other does not compile.

## Text and pictures

| Component | Example |
|---|---|
| [Label](01-label.md) | `kit.Label("Health: 100")` |
| [Rich text](02-rich-text.md) | `kit.RichText("Reward: [color=#ffce76]250 gold[/color], [b]Ember Blade[/b]")` |
| [Icons](03-icons.md) | `set, err := kit.LoadIcons(files, "lucide.ttf", "codepoints.json")` |
| [Image](04-image.md) | `kit.Image("panel.png", kit.KeepAspectCentered())` |
| [Separator](05-separator.md) | `kit.Column(open, save, kit.Separator(), quit)` |

## Layout

| Component | Example |
|---|---|
| [Row and Column](06-row-and-column.md) | `kit.Footer(kit.JustifyEnd(), cancel, apply)` |
| [Grid](07-grid.md) | `kit.Grid(2, kit.Columns(style.TrackOf(style.MaxContent), style.Fr(1)), name, grass, solid, no)` |
| [Panel](08-panel.md) | `kit.Panel(kit.Title("Settings"), content)` |
| [Scroll](21-scroll.md) | `kit.Scroll(short, lines...)`, `short` being `ui.Styled(style.Height(style.Px(200)))` |

## Controls

| Component | Example |
|---|---|
| [Button](09-button.md) | `kit.Button("Save", kit.Primary())` |
| [Check](10-check.md) | `kit.Check("Show grid", ui.Checked(true))` |
| [Switch](11-switch.md) | `kit.Switch("Music", ui.Checked(true))` |
| [Slider](12-slider.md) | `kit.Slider(70, ui.ID("music"))` |
| [Progress](13-progress.md) | `kit.Progress(65)` |
| [Text input](14-text-input.md) | `kit.TextInput("", ui.Placeholder("Hero name"), kit.MaxLength(16))` |
| [Text area](15-text-area.md) | `kit.TextArea("", ui.ID("quest-notes"), ui.Placeholder("Quest notes"), kit.Rows(6))` |
| [Number field](16-number-field.md) | `kit.NumberField(32, kit.Range(1, 256), ui.ID("width"))` |
| [Choice](17-choice.md) | `kit.Choice(0, []*ui.Node{kit.Label("Tiles"), kit.Label("Objects"), kit.Label("Lights")})` |
| [Pop-up](18-pop-up.md) | `kit.PopUp(0, []string{"Windowed", "Borderless", "Fullscreen"})` |
| [Path pop-up](19-path-pop-up.md) | `kit.PathPopUp("/Users/ada/assets/survivors/crypt")` |
| [Tooltip](20-tooltip.md) | `kit.Button("Save", kit.Tooltip(kit.Label("Saves the tileset")))` |
| [Hint](33-hint.md) | `kit.Hint(kit.KeyboardHint("Arrows to look · Enter to choose"), kit.MouseHint(…))` |

## Forms, lists and navigation

| Component | Example |
|---|---|
| [Form](22-form.md) | `kit.Form(kit.Field("Name", kit.TextInput("Ayla")), …)` |
| [Tabs](23-tabs.md) | `kit.Tabs(kit.Tab("Video", videoPage), kit.Tab("Audio", audioPage))` |
| [Table](24-table.md) | `kit.Table([]*ui.Node{kit.TableColumn("Name", kit.Sortable()), …}, …)` |
| [Sidebar](25-sidebar.md) | `kit.Sidebar(kit.SidebarSection("Places", kit.SidebarItem("Home")), …)` |
| [Thumbnails](26-thumbnails.md) | `kit.Thumbnails(kit.Thumbnail("Crypt", "crypt.png"), kit.Thumbnail("Sanctuary", "sanctuary.png"))` |
| [Status bar](27-status-bar.md) | `kit.StatusBar("walls.tsj · 41 tiles · 3 shapes", kit.Label("100%", kit.Caps()))` |

## Menus, windows and dialogs

| Component | Example |
|---|---|
| [Menu](28-menu.md) | `kit.MenuButton("Tile actions", kit.Menu(kit.MenuItem("Duplicate", kit.Shortcut("Cmd+D")), …))` |
| [Menu bar](29-menu-bar.md) | `kit.MenuBar(kit.MenuBarItem("File", kit.Menu(kit.MenuItem("Quit"))), …)` |
| [Window](30-window.md) | `kit.Window("Inspector", kit.Toolbar(kit.Button("Save")), …)` |
| [Alert](31-alert.md) | `kit.Alert("Save the tileset?", "Your changes will be lost.", kit.Button("Cancel"), …)` |
| [File dialog](32-file-dialog.md) | `kit.NewFileDialog(doc, os.DirFS(dir), kit.FileType("Pictures", ".png", ".jpg"))` |
