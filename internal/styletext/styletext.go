// Package styletext is the one place where the CSS language plugs in its
// reading of the CSS text HTML holds: an img's sizes and a source's media
// now, a copy's styles and the style attribute next (ember#867, step 8).
// The language plugs itself in at its init; without it a Document has
// HTML without CSS, and that text is ignored.
package styletext

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// Language reads the CSS text HTML holds for a Document.
type Language interface {
	// SlotWidth is the width the sizes text gives a picture's slot in m, in
	// CSS pixels; auto is the width the img was laid out at, negative
	// before its layout, which skips the entries that say auto.
	SlotWidth(sizes string, m conditions.Media, auto float32) float32
	// MediaHolds reports whether a source's media text holds in m; an
	// empty text does, a malformed one never.
	MediaHolds(media string, m conditions.Media) bool
	// WrappingStyle is the text styles an element of the computed style st
	// shows its text in, as a copy writes them round what it wraps,
	// background the nearest background it stands on (none clear): an
	// opaque value for CopiedStyle and WrappedTextStyle, nil for none.
	WrappingStyle(st *computed.Computed, background color.Color) any
	// CopiedStyle is an element's style attribute as a copy writes it.
	CopiedStyle(c Copied) string
	// WrappedTextStyle is the style of the span a copy puts round a text
	// standing beside the highest node written: wrapping, shown inline.
	WrappedTextStyle(wrapping any) string
	// Redeclared is the text of a style attribute with property set to
	// value, as a script's style.setProperty: in place of its first
	// declaration, else at the end; false where no language reads the text.
	Redeclared(text, property, value string) (string, bool)
	// RefusedText is the value of d, a declaration written in Go whose property
	// does not take it, in the words of CSS, for the warning of it; "" for one
	// with no text.
	RefusedText(d *rules.Declaration) string
}

// Copied is an element a copy writes the style attribute of: the element,
// its computed style, what its rules and style attribute declare and what
// its parent's do, the wrapping styles (WrappingStyle) where it wraps,
// beside the highest node written, and whether its float is kept.
type Copied struct {
	Element   *dom.Node
	Style     *computed.Computed
	Own       Declared
	Parent    Declared
	Wrapping  any
	Wraps     bool
	KeepFloat bool
}

// Declared is what the rules that match an element declare, then what
// its style attribute declares: each property once, the sides of a
// shorthand apart.
type Declared struct {
	Rules, Inline []Declaration
}

// Declaration is one property an element's rules or style attribute
// declare, its value as CSS text.
type Declaration struct {
	Name, Value string
	Important   bool
	// Percent is set on a value that is one percentage, which a copy
	// writes as the element's computed value.
	Percent bool
}

// Plug sets the language every Document reads that text with; nil puts
// back HTML without CSS. It is called at init only, by the language
// (css) and by a test binary: it is not locked, and a Document reads
// Current on its own frame.
func Plug(l Language) {
	if l == nil {
		l = none{}
	}
	current = l
}

// Current is the language plugged in, HTML without CSS until one is.
func Current() Language {
	return current
}

//nolint:gochecknoglobals // the one language of a process, set at init
var current Language = none{}

// none is HTML without CSS: a slot is as wide as the viewport and every
// source's media holds.
type none struct{}

func (none) SlotWidth(_ string, m conditions.Media, _ float32) float32 {
	return m.Width
}

func (none) MediaHolds(string, conditions.Media) bool {
	return true
}

func (none) WrappingStyle(*computed.Computed, color.Color) any {
	return nil
}

func (none) CopiedStyle(Copied) string {
	return ""
}

func (none) WrappedTextStyle(any) string {
	return ""
}

func (none) Redeclared(string, string, string) (string, bool) {
	return "", false
}

func (none) RefusedText(*rules.Declaration) string {
	return ""
}
