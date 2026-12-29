package cascade

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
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
