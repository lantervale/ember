package platform

import (
	"github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/world"
)

// AppIcon is the program's icon where the system lists running programs:
// on macOS its Dock icon, with a badge, a bounce to ask for the user's
// attention, and a menu of the program's own above the system's on a
// right click. It is an entity, one for the program:
//
//	icon := platform.NewAppIcon(platform.AppIconMenu(items))
//	w.AddEntity(icon)
//	icon.SetBadge("3")
//
// Only macOS shows them for now; nothing changes in a hidden run or a
// capture.
type AppIcon struct {
	*world.BasicEntity
	badge     string
	menu      *menu.Menu
	attention bool
}

// AppIconOption sets an AppIcon up as NewAppIcon makes it.
type AppIconOption func(*AppIcon)

// AppIconed is any entity that is the program's icon.
type AppIconed interface {
	world.BasicFace
	GetAppIcon() *AppIcon
}

// NewAppIcon is the program's icon set up by opts.
func NewAppIcon(opts ...AppIconOption) *AppIcon {
	a := &AppIcon{BasicEntity: world.NewBasic()}
	for _, opt := range opts {
		opt(a)
	}

	return a
}

// Badge is a short text over the icon, as a count: "" for none.
func Badge(text string) AppIconOption { return func(a *AppIcon) { a.badge = text } }

// AppIconMenu is the program's menu on the icon, above the system's own.
func AppIconMenu(m *menu.Menu) AppIconOption { return func(a *AppIcon) { a.menu = m } }

func (a *AppIcon) GetAppIcon() *AppIcon { return a }

func (a *AppIcon) Badge() string        { return a.badge }
func (a *AppIcon) SetBadge(text string) { a.badge = text }

func (a *AppIcon) Menu() *menu.Menu { return a.menu }

// SetMenu puts m in the place of the icon's menu; nil takes it away.
func (a *AppIcon) SetMenu(m *menu.Menu) { a.menu = m }

// RequestAttention asks for the user's attention as the next frame
// begins: on macOS the Dock icon bounces once, while the program isn't
// the one in front.
func (a *AppIcon) RequestAttention() { a.attention = true }

// TakeAttention reports, once, that the program asked for attention.
// Called by platform implementations, and by tests in their place.
func (a *AppIcon) TakeAttention() bool {
	asked := a.attention
	a.attention = false

	return asked
}
