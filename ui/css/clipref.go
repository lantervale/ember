package css

import (
	"encoding/xml"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/outline"
	"github.com/lantervale/ember/ui/internal/style"
)

// reference is clip-path: url(), its address kept. One to a clipPath of
// an svg element of the page, by its fragment, clips by that clipPath's
// shapes as a path() in the box's space (clipPathUnits userSpaceOnUse);
// one to nothing, to anything else or to a clipPath of objectBoundingBox
// units, which ember does not draw, clips nothing.
func (r shapeReader) reference(u Component) style.ClipPath {
	address := urlText(u)
	c := style.ClipPath{Ref: address}
	id, local := strings.CutPrefix(address, "#")
	if r.x == nil || r.x.node == nil || !local || id == "" {
		return c
	}
	markup, ok := clipPathMarkup(r.x.node, id)
	if !ok {
		return c
	}
	d, evenOdd, userSpace := clipPathData(markup)
	if !userSpace {
		return c
	}
	_, data, parsed := outline.Parse(d)
	if !parsed || data == "" {
		return c
	}
	c.Shape = style.ShapePath
	c.Path = data
	c.EvenOdd = evenOdd
	return c
}

func urlText(u Component) string {
	if u.Kind == URL {
		return u.Text
	}
	args := items(u.Args)
	if len(args) == 0 {
		return ""
	}
	return args[0].Text
}

// clipPathMarkup is the markup of the clipPath of id in the svg elements
// of n's document, false where there is none.
func clipPathMarkup(n *dom.Node, id string) (string, bool) {
	root := n
	for root.Parent() != nil {
		root = root.Parent()
	}
	var found string
	var walk func(*dom.Node) bool
	walk = func(e *dom.Node) bool {
		if e.Tag() == dom.Svg {
			if markup, ok := clipPathIn(e.Markup(), id); ok {
				found = markup
				return true
			}
		}
		for _, child := range e.Children() {
			if walk(child) {
				return true
			}
		}
		return false
	}
	return found, walk(root)
}

// clipPathIn is the clipPath of id in an svg element's markup, as the
// markup of its own children, with its clip-rule first.
func clipPathIn(markup, id string) (string, bool) {
	if !strings.Contains(markup, id) {
		return "", false
	}
	//nolint:gosec,nolintlint // the page's own svg markup, which encoding/xml reads without external entities; G709 flags it on some runs only
	dec := xml.NewDecoder(strings.NewReader("<svg>" + markup + "</svg>"))
	dec.Strict = false
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", false
		}
		start, ok := tok.(xml.StartElement)
		if !ok || !strings.EqualFold(start.Name.Local, "clipPath") || attrOf(start, "id") != id {
			continue
		}
		var b strings.Builder
		enc := xml.NewEncoder(&b)
		_ = enc.EncodeToken(xml.StartElement{Name: xml.Name{Local: "g"}, Attr: start.Attr})
		if copyInner(dec, enc) != nil {
			return "", false
		}
		_ = enc.EncodeToken(xml.EndElement{Name: xml.Name{Local: "g"}})
		_ = enc.Flush()
		return b.String(), true
	}
}

// copyInner copies what stands in the element dec has just opened, up to
// its end.
func copyInner(dec *xml.Decoder, enc *xml.Encoder) error {
	depth := 1
	for depth > 0 {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		switch tok.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		}
		if depth == 0 {
			break
		}
		if encodeErr := enc.EncodeToken(xml.CopyToken(tok)); encodeErr != nil {
			return encodeErr
		}
	}
	return nil
}

// clipPathData is the path data of the shapes a clipPath holds (path,
// rect, circle, ellipse, polygon), one after the other, whether its
// clip-rule, a shape's own or the clipPath's, is evenodd, and whether its
// units are those of the user's space.
func clipPathData(markup string) (string, bool, bool) {
	dec := xml.NewDecoder(strings.NewReader(markup))
	dec.Strict = false
	var parts []string
	evenOdd := false
	userSpace := true
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if attrOf(start, "clip-rule") == "evenodd" {
			evenOdd = true
		}
		if attrOf(start, "clipPathUnits") == "objectBoundingBox" {
			userSpace = false
		}
		if d := shapeData(start); d != "" {
			parts = append(parts, d)
		}
	}
	return strings.Join(parts, " "), evenOdd, userSpace
}

// shapeData is an SVG shape element as path data, "" for any other.
func shapeData(e xml.StartElement) string {
	num := func(name string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(attrOf(e, name), "px"), 64)
		return v
	}
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	switch e.Name.Local {
	case fnPath:
		return attrOf(e, "d")
	case kwRect:
		x, y, w, h := num("x"), num("y"), num("width"), num("height")
		if w <= 0 || h <= 0 {
			return ""
		}
		return "M" + f(x) + "," + f(y) + "h" + f(w) + "v" + f(h) + "h" + f(-w) + "z"
	case kwCircle, kwEllipse:
		cx, cy := num("cx"), num("cy")
		rx, ry := num("rx"), num("ry")
		if e.Name.Local == kwCircle {
			rx, ry = num("r"), num("r")
		}
		if rx <= 0 || ry <= 0 {
			return ""
		}
		arc := "A" + f(rx) + "," + f(ry) + " 0 1 0 "
		return "M" + f(cx-rx) + "," + f(cy) + arc + f(cx+rx) + "," + f(cy) + arc + f(cx-rx) + "," + f(cy) + "z"
	case fnPolygon:
		points := strings.TrimSpace(attrOf(e, "points"))
		if points == "" {
			return ""
		}
		return "M" + points + "z"
	}
	return ""
}

func attrOf(e xml.StartElement, name string) string {
	for _, a := range e.Attr {
		if a.Name.Local == name {
			return strings.TrimSpace(a.Value)
		}
	}
	return ""
}
