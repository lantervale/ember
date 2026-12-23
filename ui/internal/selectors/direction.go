package selectors

import (
	"golang.org/x/text/unicode/bidi"

	"github.com/lantervale/ember/ui/internal/dom"
)

const (
	dirLTR = "ltr"
	dirRTL = "rtl"
)

// directionOf is e's direction, ltr or rtl: its dir attribute's or that
// of the nearest element above it with one, auto (and a bdi without one)
// read from its text; a telephone field without one is ltr, as HTML's
// bidi rendering has it.
func directionOf(e *dom.Node) string {
	for p := e; p != nil; p = p.Parent() {
		v, _ := p.Attr("dir")
		if v = ASCIILower(v); v == dirLTR || v == dirRTL {
			return v
		}
		if dir := AutoDirection(p); dir != "" {
			return dir
		}
		if kind, _ := p.Attr("type"); p.Tag() == dom.Input && ASCIILower(kind) == kindTel {
			return dirLTR
		}
	}
	return dirLTR
}

// AutoDirection is the direction of e read from its text when it is of
// dir="auto" or a bdi without a valid dir, "" for another element.
func AutoDirection(e *dom.Node) string {
	v, _ := e.Attr("dir")
	if v = ASCIILower(v); v != "auto" && (e.Tag() != dom.Bdi || v == dirLTR || v == dirRTL) {
		return ""
	}
	if dir := textDirection(e); dir != "" {
		return dir
	}
	return dirLTR
}

// textDirection is the direction of the first strong letter in e's text,
// leaving out the elements that set their own (a bdi, a field, a valid
// dir), a field's that of its value; "" without one.
func textDirection(e *dom.Node) string {
	if e.Tag() == dom.Input || e.Tag() == dom.Textarea {
		if data := dom.Data(e); data.Shadow != nil && !data.Placeholder && textualField(e) {
			return strongDirection(data.Shadow.Text())
		}
		return ""
	}
	for _, c := range e.Children() {
		if c.IsText() {
			if dir := strongDirection(c.Text()); dir != "" {
				return dir
			}
			continue
		}
		v, _ := c.Attr("dir")
		if v = ASCIILower(v); c.Tag() == dom.Bdi || c.Tag() == dom.Textarea || c.Tag() == dom.Input ||
			v == dirLTR || v == dirRTL || v == "auto" {
			continue
		}
		if dir := textDirection(c); dir != "" {
			return dir
		}
	}
	return ""
}

// textualField reports whether a field's value is text with a direction
// of its own: a textarea's, and an input's of the text kinds, the
// buttons and hidden; not a date's, a number's, a checkbox's.
func textualField(e *dom.Node) bool {
	if e.Tag() == dom.Textarea {
		return true
	}
	kind, _ := e.Attr("type")
	switch ASCIILower(kind) {
	case "", "text", "search", kindTel, "url", "email", "password", "submit", "reset", "button", "hidden":
		return true
	}
	return false
}

// kindTel is the type of a telephone field.
const kindTel = "tel"

// strongDirection is the direction of the first letter of s that has
// one, "" for none.
func strongDirection(s string) string {
	for _, r := range s {
		p, _ := bidi.LookupRune(r)
		if c := p.Class(); c == bidi.L {
			return dirLTR
		} else if c == bidi.R || c == bidi.AL {
			return dirRTL
		}
	}
	return ""
}
