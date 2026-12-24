//ember:token-free
package css

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// The clipPath an element's clip-path: url(#id) refers to, read from the
// markup of an svg element of its document when the clip is resolved. Its
// shapes become one path, as path data; the other attributes the engine
// needs, clip-rule and clipPathUnits, are read beside them. The markup is
// read raw, by its local names, as a page's own svg needs no namespaces.

// The SVG elements a clipPath may hold, and their attributes.
const (
	svgClipPath      = "clipPath"
	svgPath          = "path"
	svgRect          = "rect"
	svgCircle        = "circle"
	svgEllipse       = "ellipse"
	svgPolygon       = "polygon"
	svgEvenOdd       = "evenodd"
	svgObjectBounds  = "objectBoundingBox"
	svgClipRule      = "clip-rule"
	svgClipPathUnits = "clipPathUnits"
)

// clipPathIn is the clipPath of id in an svg element's markup, as the
// markup of its own children under a g holding its attributes, false
// where the markup has none.
func clipPathIn(markup, id string) (string, bool) {
	if !strings.Contains(markup, id) {
		return "", false
	}
	//nolint:gosec,nolintlint // the page's own svg; G709 fires on some runs only
	dec := xml.NewDecoder(strings.NewReader("<svg>" + markup + "</svg>"))
	dec.Strict = false
	for {
		tok, err := dec.RawToken()
		if err != nil {
			return "", false
		}
		start, ok := tok.(xml.StartElement)
		if !ok || !strings.EqualFold(start.Name.Local, svgClipPath) || attrOf(start, "id") != id {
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
		tok, err := dec.RawToken()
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
		tok, err := dec.RawToken()
		if err != nil {
			break
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if attrOf(start, svgClipRule) == svgEvenOdd {
			evenOdd = true
		}
		if attrOf(start, svgClipPathUnits) == svgObjectBounds {
			userSpace = false
		}
		if d := shapeData(start); d != "" {
			parts = append(parts, d)
		}
	}

	return strings.Join(parts, " "), evenOdd, userSpace
}

// shapeData is an SVG shape element as path data, "" for any other or
// one of no size. A length attribute is a number, in px or bare.
func shapeData(e xml.StartElement) string {
	num := func(name string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(attrOf(e, name), "px"), 64)

		return v
	}
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

	switch e.Name.Local {
	case svgPath:
		return attrOf(e, "d")
	case svgRect:
		x, y, w, h := num("x"), num("y"), num("width"), num("height")
		if w <= 0 || h <= 0 {
			return ""
		}

		return "M" + f(x) + "," + f(y) + "h" + f(w) + "v" + f(h) + "h" + f(-w) + "z"
	case svgCircle, svgEllipse:
		cx, cy := num("cx"), num("cy")
		rx, ry := num("rx"), num("ry")
		if e.Name.Local == svgCircle {
			rx, ry = num("r"), num("r")
		}
		if rx <= 0 || ry <= 0 {
			return ""
		}
		arc := "A" + f(rx) + "," + f(ry) + " 0 1 0 "

		return "M" + f(cx-rx) + "," + f(cy) + arc + f(cx+rx) + "," + f(cy) + arc + f(cx-rx) + "," + f(cy) + "z"
	case svgPolygon:
		points := strings.TrimSpace(attrOf(e, "points"))
		if points == "" {
			return ""
		}

		return "M" + points + "z"
	}

	return ""
}

// attrOf is the value of e's attribute name, trimmed, "" for none.
func attrOf(e xml.StartElement, name string) string {
	for _, a := range e.Attr {
		if a.Name.Local == name {
			return strings.TrimSpace(a.Value)
		}
	}

	return ""
}
