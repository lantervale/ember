package cascade

import (
	"math"
	"strings"
	"unique"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

// measures are what lengths are measured against besides font sizes:
// the fonts, the viewport and the root's style.
type measures struct {
	// initial is the initial style with the Document's own initial
	// font-family, nil for CSS's.
	initial *computed.Computed
	font    func(computed.Font) conditions.FontUnits
	// ink is where a text's glyphs draw along its line in a font, of a
	// text-orientation: from past the pen's start, length long; ok false
	// for none.
	ink           func(f computed.Font, text string, o computed.TextOrientation) (computed.Ink, bool)
	width, height float32
	root          *dom.Node
	// used are the relative units read since the tree was last styled whole.
	used uint32
	// dppx is the device pixels a point the widths snap to.
	dppx float32
	// dark is whether the Document prefers the dark scheme, and
	// prefersRead whether an element took its scheme from it since then.
	dark, prefersRead bool
	// browser is whether the sheets are read as a browser's, and exactNames whether the page is
	// an XML document (Transitions.ExactNames).
	browser, exactNames bool
	// inactive is whether the Document's window is inactive, and
	// inactiveRead whether a :window-inactive was matched since the tree
	// was last styled whole.
	inactive, inactiveRead bool
	// containers are the elements styled as size containers, sizes the
	// content boxes of those laid out, read those a container unit
	// measured, and requery those whose descendants the next Compute
	// restyles (Transitions.Requery).
	containers, read, requery map[*dom.Node]bool
	sizes                     map[*dom.Node][2]float32
	// scroll is the state of the scroll-state containers
	// (Transitions.RequeryScroll).
	scroll map[*dom.Node]conditions.ScrollState
	// titleBar is the env(titlebar-area-*) values, and titleBarRead
	// whether one was read since the tree was last styled whole.
	titleBar     conditions.TitleBarArea
	titleBarRead bool
	// safe is the env(safe-area-inset-*) values and the keyboard's height, and safeRead whether one
	// was read since the tree was last styled whole.
	safe     conditions.SafeArea
	safeRead bool
	// props are the registered custom properties and the custom
	// functions, and media what if()'s media() queries are answered for.
	props RegisteredProperties
	// variables are the variables of Go the Document knows, nil outside one.
	variables *learnedVariables
	media     conditions.Media
	// mediaRead is set once an if() or a custom function answered a
	// media query since the tree was last styled whole.
	mediaRead bool
	// apartRead is set once a value asked what moves without the element's
	// style: its place among its siblings, an attribute, the size of a
	// container or of the viewport. The animations read it round the keyframes
	// they work out.
	apartRead bool
	// paintInherited are the longhands that only paint and that some element took from its
	// parent by inherit, as Computed.PaintInherited has them.
	paintInherited uint16
	// viewportReaders are the elements whose style read a unit of the
	// viewport since the tree was last styled whole, restyled alone when
	// it resizes; viewportUnplaced is set when one was read for no
	// element, which restyles the whole tree.
	viewportReaders  map[*dom.Node]bool
	viewportUnplaced bool
	// bars is the room of the viewport's bars the root always shows, which its units
	// leave out.
	bars computed.Size[float32]
}

// readViewport notes that the style of n read a unit of the viewport.
func (m *measures) readViewport(n *dom.Node) {
	m.apartRead = true
	if n == nil {
		m.viewportUnplaced = true
		return
	}
	if m.viewportReaders == nil {
		m.viewportReaders = map[*dom.Node]bool{}
	}
	m.viewportReaders[n] = true
}

// zeroEnv are the environment variables Chrome defines as 0px on a
// desktop, with no keyboard on the screen, and ember everywhere: of that
// keyboard it knows the height alone.
//
//nolint:gochecknoglobals // a read-only table
var zeroEnv = map[string]bool{
	"keyboard-inset-top":    true,
	"keyboard-inset-right":  true,
	"keyboard-inset-bottom": true,
	"keyboard-inset-left":   true,
	"keyboard-inset-width":  true,
}

// variable is the value of env(name) in pixels, false when it is undefined:
// names are case-sensitive, as custom properties.
func (m *measures) variable(name string) (float32, bool) {
	if zeroEnv[name] {
		return 0, true
	}
	if name == keyboardHeight || strings.HasPrefix(name, "safe-area-inset-") {
		return m.safeInset(name)
	}
	at, ok := strings.CutPrefix(name, "titlebar-area-")
	if !ok || m == nil {
		return 0, false
	}
	m.titleBarRead = true
	a := m.titleBar
	if a.Height <= 0 {
		return 0, false
	}
	switch at {
	case "x":
		return a.X, true
	case "y":
		return a.Y, true
	case computed.PropWidth:
		return a.Width, true
	case computed.PropHeight:
		return a.Height, true
	}

	return 0, false
}

// keyboardHeight is the environment variable for the height of a phone's keyboard.
const keyboardHeight = "keyboard-inset-height"

// safeInset is the value of env(name), one of safe-area-inset-* or keyboardHeight: 0px
// outside a phone.
func (m *measures) safeInset(name string) (float32, bool) {
	var area conditions.SafeArea
	if m != nil {
		m.safeRead = true
		area = m.safe
	}

	switch name {
	case "safe-area-inset-top":
		return area.Top, true
	case "safe-area-inset-right":
		return area.Right, true
	case "safe-area-inset-bottom":
		return area.Bottom, true
	case "safe-area-inset-left":
		return area.Left, true
	case keyboardHeight:
		return area.Keyboard, true
	}

	return 0, false
}

// fontUnits are f's, or what CSS has for a font that says nothing: half
// an em for ex and ch, an em for cap and ic, and lines 1.2 em apart.
func (m *measures) fontUnits(f computed.Font) conditions.FontUnits {
	if m == nil || m.font == nil {
		return conditions.FontUnits{
			Ex:      f.Size / 2,
			Ch:      f.Size / 2,
			Cap:     f.Size,
			Ic:      f.Size,
			Line:    1.2 * f.Size,
			Ascent:  f.Size,
			Descent: 0.2 * f.Size,
		}
	}
	return m.font(f)
}

// snap is v towards zero to a whole device pixel, a whole point on a
// display of fewer; a width under one is one when least is set, as
// Chrome snaps border widths.
func (m *measures) snap(v float32, least bool) float32 {
	d := float32(1)
	if m != nil {
		d = max(m.dppx, 1)
	}

	return computed.Snapped(d, v, least)
}

// layoutUnits is v down to a 64th of a device pixel, a 64th of a point
// on a display of fewer: the precision Chrome keeps border-spacing at.
func (m *measures) layoutUnits(v float32) float32 {
	d := float32(1)
	if m != nil {
		d = max(m.dppx, 1)
	}
	units := math.Floor(float64(v * d * 64))

	return float32(units) / 64 / d
}

// viewport is the size n reads the viewport's units of: without the bars the root always
// shows, but the whole of it for the root itself, whose style says which it shows.
func (m *measures) viewport(n *dom.Node) (float32, float32) {
	if m == nil {
		return 0, 0
	}
	if n != nil && n == m.root {
		return m.width, m.height
	}

	return max(m.width-m.bars.Width, 0), max(m.height-m.bars.Height, 0)
}

// showsBars takes the bars the root's style root always shows, and reports whether they
// moved.
func (m *measures) showsBars(root *computed.Computed) bool {
	bars := alwaysShown(root)
	moved := bars != m.bars
	m.bars = bars

	return moved
}

// alwaysShown is the room of the bars a viewport takes from the root's style root whether
// its content overflows or not: those of overflow: scroll, none that lie over the content.
func alwaysShown(root *computed.Computed) computed.Size[float32] {
	view := root.Viewport
	if view == nil {
		return computed.Size[float32]{}
	}
	width, height := view.ScrollbarWidth, view.ScrollbarHeight
	if styled := root.ViewportBars; styled != nil {
		width, height = styled.Width, styled.Height
	}

	var room computed.Size[float32]
	if view.Overflow.Height == computed.Scroll {
		room.Width = width
	}
	if view.Overflow.Width == computed.Scroll {
		room.Height = height
	}

	return room
}

func (m *measures) rootStyle() *computed.Computed {
	if m == nil || m.root == nil {
		return nil
	}
	return dom.Data(m.root).Style
}

// calcOf is d, absolute and with terms left, as layout reads it.
func calcOf(d values.Dim) unique.Handle[computed.Calc] {
	return unique.Make(computed.NewCalc(d.Steps(nil)))
}

// initialStyle is the initial style, with the Document's own initial
// font-family once SetInitialFamily gave one.
func (m *measures) initialStyle() *computed.Computed {
	if m.initial != nil {
		return m.initial
	}
	return initial
}

// ownInitial is the initial style of SetInitialFamily, nil without one.
func (m *measures) ownInitial() *computed.Computed { return m.initial }
