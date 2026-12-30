package dom

import (
	"html"
	"net/url"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
)

// SetMarkup gives an svg element other SVG to show, drawn from the next
// frame, while it holds nothing in the tree.
func SetMarkup(n *Node, markup string) {
	if n.pipe.Markup() != markup {
		n.pipe.SetMarkup(markup)
		n.mark(DirtyLayout)
	}
}

// Picture is the address of the picture an element shows: an img's
// src, or the one Choose gave it, and for an svg element its markup as
// a data URL, drawn in the colour of the element's text; the picture its
// content property names in place of all of these (ContentPicture). ok
// is false for an element that names none.
func Picture(n *Node) (string, bool) {
	if src, ok := ContentPicture(n); ok {
		return src, true
	}
	if n.tag != Svg {
		if url, chose := Chosen(n); chose {
			return url, url != ""
		}
		return n.Attr("src")
	}

	n.pipe.keepsPicture(true)
	kept := n.pipe.rare.picture
	look := n.svgLook(kept.look.writes)
	if kept.url == "" || !kept.look.same(look) || n.borrowsElsewhere() {
		lent := n.lent()
		if n.count > 0 {
			n.drawing().lentElements = elementsIn(lent)
		}
		markup := lent + MarkupOf(n)
		look = n.svgLook(strings.Contains(markup, "<text"))
		kept.url = "data:image/svg+xml," + url.PathEscape(n.svg(look, markup))
		kept.look = look
	}

	return kept.url, true
}

// ContentPicture is the picture an element's content property replaces
// it by, as Chrome replaces it: a content of one url() alone on an
// element that isn't a form control, a frame or a canvas. ok is false
// for any other element, and for a pseudo-element's box.
func ContentPicture(n *Node) (string, bool) {
	st := n.pipe.Style
	if st == nil || st.Content.Kind != computed.ContentItems || len(st.Content.Items) != 1 ||
		st.Content.Items[0].Kind != computed.ContentImage || n.gen != NoPseudo {
		return "", false
	}
	switch n.tag { //nolint:exhaustive // the elements ui draws whole
	case Input, Textarea, Select, Progress, Meter, Canvas, Iframe, Svg, TextTag, HTML:
		return "", false
	}
	return st.Content.Items[0].Text, true
}

// Choose has the img n show url in place of its src, "" for no
// picture, a picture of density device pixels a point, chosen by the
// source element source, or nil: n is laid out again when that changes,
// and styled again when the source does, whose width and height may
// hint its size (DimensionSource). It reports whether the source did.
func Choose(n *Node, url string, density float32, source *Node) bool {
	n.pipe.keepsPicture(true)
	kept := n.pipe.rare.picture
	if !kept.choosing || kept.chosen != url || kept.density != density {
		kept.chosen, kept.density, kept.choosing = url, density, true
		n.mark(DirtyLayout)
	}
	if kept.source == source {
		return false
	}

	kept.source = source
	n.mark(DirtyStyle | DirtyLayout)
	return true
}

// Unchoose has n show its src again.
func Unchoose(n *Node) {
	if _, chose := Chosen(n); chose {
		kept := n.pipe.rare.picture
		kept.chosen, kept.density, kept.choosing, kept.source = "", 0, false, nil
		n.mark(DirtyStyle | DirtyLayout)
	}
}

// ChosenSource is the source element the img n chose its picture by,
// nil when none.
func ChosenSource(n *Node) *Node {
	if n.pipe.rare == nil || n.pipe.rare.picture == nil {
		return nil
	}

	return n.pipe.rare.picture.source
}

// DimensionSource is the element whose width and height attributes size
// the img n, as Chrome's: the source element it chose its picture by
// when that has either, else n.
func DimensionSource(n *Node) *Node {
	if s := ChosenSource(n); s != nil {
		if _, ok := s.Attr("width"); ok {
			return s
		}
		if _, ok := s.Attr("height"); ok {
			return s
		}
	}
	return n
}

// Chosen is the picture Choose last gave n, false while it shows its
// src.
func Chosen(n *Node) (string, bool) {
	if n.pipe.rare == nil || n.pipe.rare.picture == nil {
		return "", false
	}

	return n.pipe.rare.picture.chosen, n.pipe.rare.picture.choosing
}

// AutoSizes reports whether the sizes of the img n start with auto,
// which has it sized as Chrome's sheet sizes it, with
// contain-intrinsic-size: 300px 150px.
func AutoSizes(n *Node) bool {
	s, _ := n.Attr("sizes")
	return len(s) >= 4 && strings.EqualFold(s[:4], "auto") && (len(s) == 4 || s[4] == ',')
}

// Density is the device pixels a point of the picture n shows: its content
// property's where that replaces it, else what Choose gave it, else 1.
func Density(n *Node) float32 {
	if _, ok := ContentPicture(n); ok {
		return n.pipe.Style.Content.Items[0].Scale()
	}
	if _, chose := Chosen(n); chose && n.pipe.rare.picture.density > 0 {
		return n.pipe.rare.picture.density
	}
	return 1
}

// svgLook is what the style of an svg element says of its picture.
type svgLook struct {
	color color.Color
	// ink is nil for a style that none of it was given: the attributes stand then.
	ink *computed.SvgInk
	// writes is set for a picture that holds a text, whose font is then the element's.
	writes bool
	font   computed.Font
}

func (n *Node) svgLook(writes bool) svgLook {
	st := n.pipe.Style
	if st == nil {
		return svgLook{color: color.Black}
	}

	look := svgLook{color: st.Color, ink: st.Svg, writes: writes}
	if writes {
		look.font = st.Font
	}

	return look
}

func (l svgLook) same(o svgLook) bool {
	return l.color == o.color && l.writes == o.writes && computed.SameInk(l.ink, o.ink) && l.font.Equal(o.font)
}

// style is l as the style of the picture's root, "" for one that says nothing, every property of its
// ink said for an element with a style of its own.
func (l svgLook) style(styled bool) string {
	var said []string
	if l.writes {
		said = append(said, l.font.Declarations())
	}
	if l.ink != nil {
		if ink := l.ink.Declarations(styled); ink != "" {
			said = append(said, ink)
		}
	}

	return strings.Join(said, "; ")
}

// svg is the element as an SVG file that holds markup: its attributes but the size, which is the
// element's own, and over them what its style says (look).
func (n *Node) svg(look svgLook, markup string) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"`)
	b.WriteString(` color="` + computed.RGBAText(look.color) + `"`)
	for _, a := range n.attrs {
		switch a.Name {
		case idAttr, classAttr, styleAttr, "width", "height", "xmlns", "xmlns:xlink", "color":
			continue
		}
		if look.ink != nil && computed.InkNamed(a.Name) {
			continue // the style says it, or what a rule says over it
		}
		b.WriteString(" " + a.Name + `="` + html.EscapeString(a.Value) + `"`)
	}
	style := StyleText(n)
	if said := look.style(style != ""); said != "" {
		style = strings.TrimSuffix(strings.TrimSpace(style), ";")
		style = strings.TrimPrefix(style+"; "+said, "; ")
	}
	if style != "" {
		b.WriteString(` style="` + html.EscapeString(style) + `"`)
	}
	b.WriteString(">" + markup + "</svg>")
	return b.String()
}
