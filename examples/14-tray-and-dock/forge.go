package main

import (
	"fmt"
	"strconv"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// page puts what the body holds in the middle of the window.
func page() style.Stylesheet {
	whole := style.Rule(
		selector.Tag("html"),
		style.Height(style.Percent(100)),
	).Also(selector.Tag("body"))

	centred := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	return style.Sheet("page", whole, centred)
}

// callDelay is how long Call me waits before asking for attention, in
// seconds.
const callDelay = 3

// Forge counts the swords struck from its menus, shows the count on the
// page and on the Dock icon's badge, and asks for attention when called.
type Forge struct {
	page   *ui.Document
	tray   *platform.Tray
	icon   *platform.AppIcon
	swords *ui.Node
	struck int
	// calling is how long until the forge asks for attention, 0 for not.
	calling float32
	quit    bool
}

// newForge is the forge: its page, its tray icon and its Dock icon, both
// menus made from one model.
func newForge() *Forge {
	f := &Forge{swords: kit.Label("No sword yet")}
	strike := menu.NewItem("Strike a sword", menu.Action(f.Strike))
	quit := menu.NewItem("Quit", menu.Action(func() { f.quit = true }))

	f.tray = platform.NewTray(
		platform.TrayIcon(anvil()),
		platform.TrayTemplate(),
		platform.TrayTooltip("The forge"),
		platform.TrayMenu(menu.New("", strike, menu.Separator(), quit)),
	)
	f.icon = platform.NewAppIcon(
		platform.AppIconMenu(menu.New("", strike)),
	)

	f.page = ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(page()),
	)
	call := kit.Button("Call me", ui.ID("call"), ui.OnClick(f.Call))
	column := kit.Column(kit.Gap(12), f.swords, call)
	f.page.Body().Append(kit.Panel(kit.Padding(20), column))

	return f
}

// Strike strikes a sword: the page, the tray's title and the badge count
// it.
func (f *Forge) Strike() {
	f.struck++
	count := strconv.Itoa(f.struck)
	f.swords.SetText(fmt.Sprintf("Swords: %d", f.struck))
	f.tray.SetTitle(count)
	f.icon.SetBadge(count)
}

// Call asks for attention callDelay seconds from now.
func (f *Forge) Call() { f.calling = callDelay }

// Update counts down to the call, and ends the program when Quit was
// chosen.
func (f *Forge) Update(frame world.Frame) {
	if f.quit {
		frame.Quit()
		return
	}

	if f.calling <= 0 {
		return
	}

	f.calling -= frame.DT
	if f.calling <= 0 {
		f.icon.RequestAttention()
	}
}
