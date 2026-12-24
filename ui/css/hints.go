//ember:token-free
package css

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/agent"
)

// hints are the declarations an element's presentational attributes
// stand for, as HTML maps them and Chrome reads them: those already
// typed (agent.Hints), then those still written as CSS text
// (hintSource). No property is set by both on one element. What an
// attribute says that the subset has no declaration for hints nothing.
func hints(n *dom.Node) []*Declaration {
	list := appendTypedHints(nil, n, nil)

	return appendDeclarations(list, writtenHints(n, nil))
}

// writtenHints are the declarations of n's attributes whose hints are
// still CSS text, read once for each text when kept is not nil.
func writtenHints(n *dom.Node, kept *inlineCache) []Declaration {
	src := hintSource(n)
	if src == "" {
		return nil
	}
	if kept == nil {
		declarations, _ := ParseInline(src)

		return declarations
	}
	if known, ok := kept.parsed[src]; ok {
		return known.decls
	}

	declarations, warnings := ParseInline(src)
	kept.keep(src, declarations, warnings)

	return declarations
}

// hintSource is the CSS text of n's presentational attributes that are not
// typed yet, "" for none: a picture's border, hr's size, color and noshade,
// font's size and face, the type of a list and a list item.
func hintSource(n *dom.Node) string {
	var src strings.Builder
	add := func(name, value string) {
		if value != "" {
			src.WriteString(name + ": " + value + ";")
		}
	}
	attr := func(name string) string {
		v, _ := n.Attr(name)
		return v
	}
	switch n.Tag() {
	case dom.Img:
		if v, ok := n.Attr("border"); ok {
			if w, digits := agent.LeadingInteger(v); digits {
				add("border-width", strconv.Itoa(w)+"px")
				add("border-style", kwSolid)
			}
		}
	case dom.Hr:
		ruleHints(n, add)
	case dom.Font:
		add("font-size", hintedFontSize(attr("size")))
		add("font-family", hintedFamily(attr("face")))
	case dom.Ol:
		add(propListStyleType, hintedListType(attr("type"), true, false))
	case dom.Ul:
		add(propListStyleType, hintedListType(attr("type"), false, true))
	case dom.Li:
		add(propListStyleType, hintedListType(attr("type"), true, true))
	case dom.TextTag, dom.HTML, dom.Section, dom.Header, dom.Footer, dom.Nav, dom.Main, dom.Aside, dom.Article,
		dom.Span, dom.Strong, dom.Em, dom.Code, dom.Label, dom.Button, dom.Input, dom.Select, dom.Option, dom.Textarea,
		dom.Details, dom.Summary, dom.Dialog, dom.Progress, dom.Meter, dom.Canvas, dom.Kbd, dom.Samp, dom.Pre,
		dom.Caption, dom.Dl, dom.Dt, dom.Dd, dom.Blockquote, dom.Figure, dom.Figcaption,
		dom.Form, dom.Address, dom.Hgroup, dom.Menu, dom.Search, dom.A, dom.B, dom.I, dom.U, dom.S, dom.Small, dom.Abbr,
		dom.Cite, dom.Mark, dom.Time, dom.Var, dom.Del, dom.Ins, dom.Dfn, dom.Bdi, dom.Bdo, dom.DataElement,
		dom.Ruby, dom.Rb, dom.Rt, dom.Rtc, dom.Rp,
		dom.Center, dom.Big, dom.Sub, dom.Sup, dom.Q, dom.Fieldset, dom.Legend,
		dom.PictureElement, dom.Source, dom.Optgroup, dom.Body, dom.Svg,
		dom.Table, dom.Thead, dom.Tbody, dom.Tfoot, dom.Tr, dom.Colgroup, dom.Col, dom.Td, dom.Th,
		dom.Unknown, dom.Div, dom.P, dom.H1, dom.H2, dom.H3, dom.H4, dom.H5, dom.H6, dom.Iframe, dom.Br:
		return ""
	}
	return src.String()
}

// ruleHints are a rule's: size its thickness, and color or noshade a flat
// colour for its bevel.
func ruleHints(n *dom.Node, add func(name, value string)) {
	attr := func(name string) string {
		v, _ := n.Attr(name)
		return v
	}
	if c := hintedColor(attr("color")); c != "" {
		add("border-style", kwSolid)
		add("border-color", c)
		add("background-color", c)
	} else if _, ok := n.Attr("noshade"); ok {
		add("border-style", kwSolid)
		add("border-color", "#808080")
		add("background-color", "#808080")
	}
	if v, ok := n.Attr("size"); ok {
		if size, _ := agent.LeadingInteger(v); size > 1 {
			add(propHeight, strconv.Itoa(size-2)+"px")
		} else {
			add("border-bottom-width", "0")
		}
	}
}

// fontElementSizes are the font sizes of a font element's size, from 1.
//
//nolint:gochecknoglobals // lookup table
var fontElementSizes = [...]string{"x-small", "small", kwMedium, "large", "x-large", "xx-large", "xxx-large"}

// hintedFontSize is a font element's size: 1 to 7, or a step from 3
// signed, clamped to the seven.
func hintedFontSize(v string) string {
	v = strings.TrimLeft(v, " \t\r\n\f")
	step := 0
	switch {
	case strings.HasPrefix(v, "+"):
		step, v = 1, v[1:]
	case strings.HasPrefix(v, "-"):
		step, v = -1, v[1:]
	}
	n, ok := agent.LeadingInteger(v)
	if !ok || v != strings.TrimLeft(v, " \t\r\n\f") {
		return ""
	}
	if step != 0 {
		n = 3 + step*n
	}
	return fontElementSizes[min(max(n, 1), len(fontElementSizes))-1]
}

// hintedFamily is a font element's face as a font-family: its names as
// they are written, quoted but those of plain words.
func hintedFamily(v string) string {
	var names []string
	for name := range strings.SplitSeq(v, ",") {
		name = strings.Join(strings.Fields(name), " ")
		switch {
		case name == "":
		case plainWords(name):
			names = append(names, name)
		default:
			names = append(names, cssString(name))
		}
	}
	return strings.Join(names, ", ")
}

// plainWords reports whether s is identifiers apart by spaces, a
// family's name CSS reads unquoted.
func plainWords(s string) bool {
	for w := range strings.SplitSeq(s, " ") {
		for i, r := range w {
			letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_' || r == '-' || r >= 0x80
			if !letter && (i == 0 || r < '0' || r > '9') {
				return false
			}
		}
	}
	return true
}

// cssString is s as a CSS string.
func cssString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\a `).Replace(s) + `"`
}

// hintedListType is a list's or a list item's type attribute as the
// list-style-type it stands for: an ol's numbering, its case kept apart,
// a ul's bullet whatever its case, either for an li.
func hintedListType(v string, numbers, bullets bool) string {
	numbering := map[string]string{"1": kwDecimal, "a": "lower-alpha", "A": "upper-alpha", "i": "lower-roman",
		"I": "upper-roman"}
	if t, ok := numbering[v]; ok && numbers {
		return t
	}
	switch l := strings.ToLower(v); l {
	case kwDisc, kwCircle, kwSquare, kwNone:
		if bullets {
			return l
		}
	}
	return ""
}

// hintedColor is a colour attribute as a colour, by HTML's rules for parsing a
// legacy colour value.
func hintedColor(v string) string {
	colour, given := agent.LegacyColour(v)
	if !given {
		return ""
	}

	return fmt.Sprintf("#%06x", colour)
}
