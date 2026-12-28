package main

import (
	"log"
	"testing/fstest"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

// builder makes one part of the kit with args, as a program would.
type builder func(args ...ui.Arg) *ui.Node

// given is n with args, for a part whose function takes none.
func given(n *ui.Node, args []ui.Arg) *ui.Node {
	for _, arg := range args {
		arg.Apply(n)
	}

	return n
}

// holding is a builder of a part that holds a label and a button before args.
func holding(part builder) builder {
	return func(args ...ui.Arg) *ui.Node {
		held := []ui.Arg{kit.Label("one"), kit.Button("two")}

		return part(append(held, args...)...)
	}
}

func parts() map[string]builder {
	all := map[string]builder{}
	kinds := []map[string]builder{
		textParts(),
		containerParts(),
		controlParts(),
		listParts(),
		dialogParts(),
		menuParts(),
	}
	for _, some := range kinds {
		for name, part := range some {
			all[name] = part
		}
	}

	return all
}

func textParts() map[string]builder {
	files := fstest.MapFS{
		"icons.ttf":  {Data: goregular.TTF},
		"names.json": {Data: []byte(`{"letter": "61"}`)},
	}
	icons, err := kit.LoadIcons(files, "icons.ttf", "names.json")
	if err != nil {
		log.Fatal(err)
	}

	return map[string]builder{
		"Label":    func(args ...ui.Arg) *ui.Node { return kit.Label("text", args...) },
		"RichText": func(args ...ui.Arg) *ui.Node { return kit.RichText("[b]text[/b]", args...) },
		"Icon":     func(args ...ui.Arg) *ui.Node { return kit.NewIcon(icons, "letter", args...) },
		"icon before": func(args ...ui.Arg) *ui.Node {
			return given(kit.Label("text", kit.Icon(icons, "letter")), args)
		},
		"Image":     func(args ...ui.Arg) *ui.Node { return kit.Image("x.png", args...) },
		"TileImage": func(args ...ui.Arg) *ui.Node { return kit.TileImage("x.png", args...) },
		"Separator": kit.Separator,
		"Hint": func(args ...ui.Arg) *ui.Node {
			texts := []ui.Arg{kit.KeyboardHint("key"), kit.MouseHint("mouse")}

			return kit.Hint(append(texts, args...)...)
		},
	}
}

func containerParts() map[string]builder {
	return map[string]builder{
		"Row":     holding(kit.Row),
		"Column":  holding(kit.Column),
		"Toolbar": holding(kit.Toolbar),
		"Footer":  holding(kit.Footer),
		"Panel":   holding(kit.Panel),
		"Card":    holding(kit.Card),
		"Scroll":  holding(kit.Scroll),
		"Grid":    holding(func(args ...ui.Arg) *ui.Node { return kit.Grid(2, args...) }),
		"NinePatch": holding(func(args ...ui.Arg) *ui.Node {
			return kit.NinePatch("x.png", 2, 2, 2, 2, args...)
		}),
		"CollapsiblePanel": func(args ...ui.Arg) *ui.Node { return kit.CollapsiblePanel("title", true, args...) },
		"closed CollapsiblePanel": func(args ...ui.Arg) *ui.Node {
			return kit.CollapsiblePanel("title", false, args...)
		},
		"Form": func(args ...ui.Arg) *ui.Node {
			field := kit.Field("label", kit.TextInput("value"))

			return given(kit.Form(field), args)
		},
		"Tabs": func(args ...ui.Arg) *ui.Node {
			tab := kit.Tab("title", kit.Label("page"))

			return given(kit.Tabs(tab), args)
		},
	}
}

func controlParts() map[string]builder {
	return map[string]builder{
		"Button":      func(args ...ui.Arg) *ui.Node { return kit.Button("text", args...) },
		"Check":       func(args ...ui.Arg) *ui.Node { return kit.Check("text", args...) },
		"Switch":      func(args ...ui.Arg) *ui.Node { return kit.Switch("text", args...) },
		"Slider":      func(args ...ui.Arg) *ui.Node { return kit.Slider(40, args...) },
		"Progress":    func(args ...ui.Arg) *ui.Node { return kit.Progress(40, args...) },
		"TextInput":   func(args ...ui.Arg) *ui.Node { return kit.TextInput("text", args...) },
		"SearchField": func(args ...ui.Arg) *ui.Node { return given(kit.SearchField("text"), args) },
		"TextArea":    func(args ...ui.Arg) *ui.Node { return kit.TextArea("text", args...) },
		"NumberField": func(args ...ui.Arg) *ui.Node { return kit.NumberField(4, args...) },
		"PopUp":       func(args ...ui.Arg) *ui.Node { return kit.PopUp(0, []string{"item"}, args...) },
		"PathPopUp":   func(args ...ui.Arg) *ui.Node { return kit.PathPopUp("/one/two", args...) },
		"ChoiceItem":  func(args ...ui.Arg) *ui.Node { return kit.ChoiceItem(kit.Label("item"), args...) },
		"ShortcodeField": func(args ...ui.Arg) *ui.Node {
			return given(kit.ShortcodeField(kit.TextInput("text")), args)
		},
		"Choice": func(args ...ui.Arg) *ui.Node {
			items := []*ui.Node{kit.Label("one"), kit.Label("two")}

			return kit.Choice(0, items, args...)
		},
	}
}

func listParts() map[string]builder {
	return map[string]builder{
		"SidebarItem": func(args ...ui.Arg) *ui.Node { return kit.SidebarItem("item", args...) },
		"Thumbnail":   func(args ...ui.Arg) *ui.Node { return kit.Thumbnail("name", "", args...) },
		"StatusBar":   func(args ...ui.Arg) *ui.Node { return kit.StatusBar("text", args...) },
		"Sidebar": func(args ...ui.Arg) *ui.Node {
			section := kit.SidebarSection("title", kit.SidebarItem("item"))

			return given(kit.Sidebar(section), args)
		},
		"Thumbnails": func(args ...ui.Arg) *ui.Node {
			cells := []ui.Arg{kit.Thumbnail("name", "")}

			return kit.Thumbnails(append(cells, args...)...)
		},
		"Table": func(args ...ui.Arg) *ui.Node {
			columns := []*ui.Node{kit.TableColumn("title")}
			rows := []*ui.Node{kit.TableRow("cell")}

			return kit.Table(columns, rows, args...)
		},
		"sorted Table": func(args ...ui.Arg) *ui.Node {
			columns := []*ui.Node{
				kit.TableColumn("up", ui.Attr("aria-sort", "ascending")),
				kit.TableColumn("none", kit.Sortable()),
			}
			chosen := kit.TableRow("one", "two")
			chosen.SetAttr("aria-selected", "true")
			dimmed := kit.TableRow("three", "four")
			dimmed.SetAttr("aria-disabled", "true")

			return kit.Table(columns, []*ui.Node{chosen, dimmed}, args...)
		},
	}
}

func dialogParts() map[string]builder {
	return map[string]builder{
		"Window": func(args ...ui.Arg) *ui.Node {
			held := []ui.Arg{kit.Toolbar(kit.Button("tool")), kit.Label("body"), kit.Footer(kit.Button("close"))}

			return kit.Window("title", append(held, args...)...)
		},
		"unified Window": func(args ...ui.Arg) *ui.Node {
			held := []ui.Arg{kit.UnifiedToolbar(), kit.Toolbar(kit.Button("tool")), kit.Label("body")}

			return kit.Window("title", append(held, args...)...)
		},
		"FileDialog": func(args ...ui.Arg) *ui.Node {
			files := fstest.MapFS{"folder/file.txt": {Data: []byte("text")}}
			dialog := kit.NewFileDialog(usual.Document(), files)

			return given(dialog.Node(), args)
		},
		"Alert": func(args ...ui.Arg) *ui.Node {
			alert := kit.Alert("title", "message", kit.Button("yes"), kit.Button("no", kit.Destructive()))

			return given(alert, args)
		},
	}
}

func menuParts() map[string]builder {
	return map[string]builder{
		"MenuItem":      func(args ...ui.Arg) *ui.Node { return kit.MenuItem("item", args...) },
		"CheckMenuItem": func(args ...ui.Arg) *ui.Node { return kit.CheckMenuItem("item", true, args...) },
		"RadioMenuItem": func(args ...ui.Arg) *ui.Node { return kit.RadioMenuItem("item", false, args...) },
		"Menu":          func(args ...ui.Arg) *ui.Node { return given(opened(kit.MenuItem("item")), args) },
		"MenuButton": func(args ...ui.Arg) *ui.Node {
			return kit.MenuButton("text", opened(kit.MenuItem("item")), args...)
		},
		"MenuBar": func(args ...ui.Arg) *ui.Node {
			file := kit.MenuBarItem("File", opened(kit.CheckMenuItem("item", true), kit.Separator()))

			return given(kit.MenuBar(file), args)
		},
	}
}

// opened is an open menu of items.
func opened(items ...*ui.Node) *ui.Node {
	menu := kit.Menu(items...)
	menu.SetAttr("open", "")

	return menu
}
