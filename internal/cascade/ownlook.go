package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// frameLonghands are the places of the longhands that take a control's own look away once
// the page sets one, as measured in Chrome 158: every border's and every background's but
// background-repeat.
//
//nolint:gochecknoglobals // lookup table
var frameLonghands = placesOf(
	"border", "border-radius", "border-image",
	"background-color", "background-image",
	"background-position-x", "background-position-y", "background-size",
	"background-attachment", "background-origin", "background-clip",
)

//nolint:gochecknoglobals // lookup table
var cornerLonghands = placesOf("border-radius")

//nolint:gochecknoglobals // lookup table
var shadowLonghand = properties.Index["box-shadow"]

func placesOf(names ...string) []int {
	var places []int
	for _, name := range names {
		for _, longhand := range properties.Longhands(name) {
			places = append(places, properties.Index[longhand])
		}
	}

	return places
}

// controlFrame is what draws a control's own border and background, by what takes it away.
type controlFrame uint8

const (
	// noFrame is an element whose own look, if it has one, always stays: a checkbox, a
	// radio, a range, a file.
	noFrame controlFrame = iota
	// buttonFrame goes once the page sets a border or a background.
	buttonFrame
	// fieldFrame goes with a shadow too.
	fieldFrame
)

func frameOf(n *dom.Node) controlFrame {
	switch dom.TagOf(n) { //nolint:exhaustive // the others have no frame of the engine's
	case dom.Button:
		return buttonFrame
	case dom.Select, dom.Textarea:
		return fieldFrame
	case dom.Input:
		kind, _ := n.Attr("type")

		return inputFrame(strings.ToLower(kind))
	default:
		return noFrame
	}
}

func inputFrame(kind string) controlFrame {
	switch kind {
	case "checkbox", "radio", "range", "file", "image", "hidden":
		return noFrame
	case "button", "submit", "reset", "color":
		return buttonFrame
	default:
		return fieldFrame
	}
}

// reframed reports whether the page gives x's element n, a control, a border or a
// background, casc being the cascade the matcher made last: Chrome then leaves its own.
func (r *restyler) reframed(x *ctx, n *dom.Node, casc cascaded) bool {
	drawn := frameOf(n)
	if drawn == noFrame {
		return false
	}

	for _, place := range frameLonghands {
		if r.m.fromPage(place) {
			return true
		}
	}

	return drawn == fieldFrame && r.m.fromPage(shadowLonghand) && x.shadowed(casc)
}

// ofMenulistButton reports whether n is a select that drops down, of appearance
// menulist-button: Chrome draws its border and its background from the sheet, as it does
// once the page sets one.
func ofMenulistButton(n *dom.Node, appearance computed.Appearance) bool {
	return appearance == computed.AppearanceMenulistButton && dom.TagOf(n) == dom.Select && !dom.ListBox(n)
}

// withoutOwnCorners takes from casc, the cascade the matcher made last, the corners that the
// frame of the control n gives, for a value to be read: Chrome paints them apart from the
// style, and answers that there are none.
func (m *matcher) withoutOwnCorners(n *dom.Node, casc cascaded) {
	if frameOf(n) == noFrame {
		return
	}

	for _, place := range cornerLonghands {
		if casc.longhands[place] != nil && casc.list[m.at[place]].look == rules.PlainLook {
			casc.longhands[place] = nil
		}
	}
}

// fromPage reports whether the page's own styles gave the longhand at place its value in
// the last cascade, not the default's sheets nor a base style.
func (m *matcher) fromPage(place int) bool {
	if m.long[place] == nil {
		return false
	}
	won := m.out[m.at[place]].level

	return won == authorNormal || won == authorImportant
}

// shadowed reports whether casc gives x's element a shadow, read before the rest.
func (x *ctx) shadowed(casc cascaded) bool {
	c := computed.Starting(initial, x.parent)
	y := *x
	y.c = c
	y.customs(casc)
	y.apply(&longhands[shadowLonghand], casc.longhands[shadowLonghand])

	return len(c.Shadows) > 0
}

// matchedAgain has each control that lost its look matched a second time, for the tests that
// hold leaveOut to it.
//
//nolint:gochecknoglobals // a test's switch
var matchedAgain bool

// leaveOut is casc, the cascade made last, without the declarations of the looks m leaves
// out by now. They are those it would have matched, as none but these ask for a look: only
// a rule that matched by selectors of two looks may weigh otherwise without one (mixed).
func (m *matcher) leaveOut(casc cascaded, parent *computed.Computed) cascaded {
	won := false
	for i, d := range m.long {
		won = won || d != nil && m.leavesOut(m.out[m.at[i]].look)
	}
	for _, a := range m.out {
		won = won || m.leavesOut(a.look) && strings.HasPrefix(a.Decl.Name(), "--")
	}

	m.out = slices.DeleteFunc(m.out, func(a applied) bool { return m.leavesOut(a.look) })
	if won {
		return m.cascade(m.out, parent)
	}
	casc.list = m.out

	return casc
}
