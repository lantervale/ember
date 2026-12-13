package platform

import (
	"image"

	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/world"
)

// Tray is the program's icon among the system's, near the clock: on
// macOS an item of the menu bar's right side, which opens its menu when
// clicked. It is an entity: added to the World it shows, removed it goes.
//
//	tray := platform.NewTray(platform.TrayIcon(img), platform.TrayTemplate(), platform.TrayMenu(items))
//	w.AddEntity(tray)
//
// Only macOS shows one for now; nothing shows in a hidden run or a
// capture.
type Tray struct {
	*world.BasicEntity
	icon     image.Image
	template bool
	title    string
	tooltip  string
	menu     *menu.Menu
	version  uint64
}

// TrayOption sets a Tray up as NewTray makes it.
type TrayOption func(*Tray)

// Trayed is any entity that is a tray icon.
type Trayed interface {
	world.BasicFace
	GetTray() *Tray
}

// NewTray is a tray icon set up by opts.
func NewTray(opts ...TrayOption) *Tray {
	t := &Tray{BasicEntity: world.NewBasic()}
	for _, opt := range opts {
		opt(t)
	}

	return t
}

// TrayIcon is the picture the tray shows, scaled to the bar's height.
func TrayIcon(img image.Image) TrayOption { return func(t *Tray) { t.icon = img } }

// TrayTemplate draws the icon by its alpha alone, in the bar's own colour,
// light or dark as the system is: what macOS asks of a menu bar icon.
func TrayTemplate() TrayOption { return func(t *Tray) { t.template = true } }

// TrayTitle is text the tray shows beside its icon, or alone without one.
func TrayTitle(title string) TrayOption { return func(t *Tray) { t.title = title } }

// TrayTooltip is what the tray says when the pointer rests on it.
func TrayTooltip(tip string) TrayOption { return func(t *Tray) { t.tooltip = tip } }

// TrayMenu is the menu a click on the tray opens.
func TrayMenu(m *menu.Menu) TrayOption { return func(t *Tray) { t.menu = m } }

func (t *Tray) GetTray() *Tray { return t }

func (t *Tray) Icon() image.Image { return t.icon }
func (t *Tray) Template() bool    { return t.template }
func (t *Tray) Title() string     { return t.title }
func (t *Tray) Tooltip() string   { return t.tooltip }
func (t *Tray) Menu() *menu.Menu  { return t.menu }

// SetIcon changes the picture; a picture changed in place needs SetIcon
// again to show.
func (t *Tray) SetIcon(img image.Image) {
	t.icon = img
	t.version++
}

func (t *Tray) SetTitle(title string) {
	if t.title == title {
		return
	}
	t.title = title
	t.version++
}

func (t *Tray) SetTooltip(tip string) {
	if t.tooltip == tip {
		return
	}
	t.tooltip = tip
	t.version++
}

// SetMenu puts m in the place of the tray's menu; nil takes it away.
// The old menu's version stays counted in the tray's, so the version
// keeps rising whatever the new menu has counted.
func (t *Tray) SetMenu(m *menu.Menu) {
	if t.menu != nil {
		t.version += t.menu.Version()
	}
	t.menu = m
	t.version++
}

// Version rises whenever the tray's look or its menu changes: the
// platform shows it again when it isn't the version it showed.
func (t *Tray) Version() uint64 {
	v := t.version
	if t.menu != nil {
		v += t.menu.Version()
	}

	return v
}
