package computed

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/lantervale/ember/color"
)

// SvgInk is what an svg element hands to the shapes of its picture, as SVG names it: the inherited
// properties of a style that nothing but a picture of shapes reads. A style that none of them was
// given holds no SvgInk (Text.Svg).
type SvgInk struct {
	SvgLines

	// Dashes are stroke-dasharray's lengths, none for an unbroken line.
	Dashes []Length
}

// SvgLines is an SvgInk but for the list in it, to be compared at once.
type SvgLines struct {
	Fill, Stroke               SvgPaint
	FillOpacity, StrokeOpacity float32
	// StrokeWidth may be a percentage, of the room the picture is shown in, as DashOffset may.
	StrokeWidth, DashOffset Length
	MiterLimit              float32
	Anchor                  TextAnchor
	Cap                     LineCap
	Join                    LineJoin
	FillRule, ClipRule      WindingRule
	PaintOrder              PaintOrder
}

// LineCap is stroke-linecap: how an open line ends.
type LineCap uint8

const (
	CapButt LineCap = iota
	CapRound
	CapSquare
)

func (c LineCap) String() string { return [...]string{"butt", wordRound, "square"}[c] }

// LineJoin is stroke-linejoin: how two parts of a line meet.
type LineJoin uint8

const (
	JoinMiter LineJoin = iota
	JoinRound
	JoinBevel
)

func (j LineJoin) String() string { return [...]string{"miter", wordRound, "bevel"}[j] }

// WindingRule is fill-rule or clip-rule: what of a path that crosses itself is in it.
type WindingRule uint8

const (
	WindingNonzero WindingRule = iota
	WindingEvenOdd
)

func (r WindingRule) String() string { return [...]string{"nonzero", "evenodd"}[r] }

// PaintOrder is paint-order: what of a shape is painted first, as few words as say it.
type PaintOrder uint8

const (
	PaintNormal PaintOrder = iota
	PaintFill
	PaintFillMarkers
	PaintStroke
	PaintMarkers
	PaintStrokeMarkers
	PaintMarkersStroke
)

func (o PaintOrder) String() string {
	return [...]string{"normal", PropFill, "fill markers", PropStroke, wordMarkers, "stroke markers", "markers stroke"}[o]
}

// SvgPaint is fill or stroke: none, a colour, the element's own (currentcolor), or what Server
// names, a gradient or a pattern, "" for none, with what stands in for it where it is missing.
type SvgPaint struct {
	Server string
	Kind   SvgPaintKind
	Color  color.Color
}

// SvgPaintKind is what a paint is, or falls back to.
type SvgPaintKind uint8

const (
	// PaintUnsaid is a server with nothing given to stand in for it.
	PaintUnsaid SvgPaintKind = iota
	PaintNone
	PaintColor
	PaintCurrent
)

// The words of text-align and of text-anchor for the ends of a line.
const (
	wordStart = "start"
	wordEnd   = "end"
)

const (
	wordRound   = "round"
	wordMarkers = "markers"
)

// TextAnchor is text-anchor: which end of a text of SVG stands at its place.
type TextAnchor uint8

const (
	AnchorTextStart TextAnchor = iota
	AnchorTextMiddle
	AnchorTextEnd
)

func (a TextAnchor) String() string {
	return [...]string{wordStart, "middle", wordEnd}[a]
}

// initialInk is the ink of a style that was given none.
func initialInk() SvgInk {
	return SvgInk{SvgLines: SvgLines{
		Fill:          SvgPaint{Kind: PaintColor, Color: color.Black},
		Stroke:        SvgPaint{Kind: PaintNone},
		FillOpacity:   1,
		StrokeOpacity: 1,
		StrokeWidth:   Px(1),
		DashOffset:    Px(0),
		MiterLimit:    4,
	}}
}

// Ink is t's, the initial one for a text that was given none.
func (t *Text) Ink() SvgInk {
	if t.Svg == nil {
		return initialInk()
	}

	return *t.Svg
}

// SetInk gives t the ink with what change does to a copy of its own, which other texts may share.
func (t *Text) SetInk(change func(ink *SvgInk)) {
	ink := t.Ink()
	change(&ink)
	t.Svg = &ink
}

// SameInk reports whether a and b are the same ink, one that was given and one that was not told
// apart: an attribute of the element shows through the second.
func SameInk(a, b *SvgInk) bool {
	return a == b || a != nil && b != nil && a.SvgLines == b.SvgLines && slices.Equal(a.Dashes, b.Dashes)
}

// Declarations is k as the style of a picture's root element, which its shapes inherit from: what is
// not initial, or every one of them for a root that may say otherwise by itself.
func (k *SvgInk) Declarations(every bool) string {
	initial := initialInk()
	var said []string
	for _, name := range inkProperties {
		value := k.value(name)
		if every || value != initial.value(name) {
			said = append(said, name+": "+value)
		}
	}

	return strings.Join(said, "; ")
}

// value is what k says of one of its properties, as a picture reads it.
func (k *SvgInk) value(name string) string {
	switch name {
	case PropFill:
		return k.Fill.text()
	case PropStroke:
		return k.Stroke.text()
	case PropFillOpacity:
		return decimalText(k.FillOpacity)
	case PropStrokeOpacity:
		return decimalText(k.StrokeOpacity)
	case PropStrokeWidth:
		return k.StrokeWidth.inkText()
	case PropTextAnchor:
		return k.Anchor.String()
	}

	return k.lineValue(name)
}

// lineValue is value for the properties of how a line is drawn, and of what is in a path.
func (k *SvgInk) lineValue(name string) string {
	switch name {
	case PropStrokeLinecap:
		return k.Cap.String()
	case PropStrokeLinejoin:
		return k.Join.String()
	case PropStrokeMiterlimit:
		return decimalText(k.MiterLimit)
	case PropStrokeDasharray:
		return dashesText(k.Dashes)
	case PropStrokeDashoffset:
		return k.DashOffset.inkText()
	case PropFillRule:
		return k.FillRule.String()
	case PropClipRule:
		return k.ClipRule.String()
	case PropPaintOrder:
		return k.PaintOrder.String()
	}

	return ""
}

func dashesText(dashes []Length) string {
	if len(dashes) == 0 {
		return SvgPaint{Kind: PaintNone}.text()
	}

	var parts []string
	for _, dash := range dashes {
		parts = append(parts, dash.inkText())
	}

	return strings.Join(parts, ", ")
}

// inkProperties are those of SvgInk.
//
//nolint:gochecknoglobals // a table, never written
var inkProperties = [...]string{
	PropFill, PropStroke, PropFillOpacity, PropStrokeOpacity, PropStrokeWidth, PropTextAnchor,
	PropStrokeLinecap, PropStrokeLinejoin, PropStrokeMiterlimit, PropStrokeDasharray, PropStrokeDashoffset,
	PropFillRule, PropClipRule, PropPaintOrder,
}

// InkNamed reports a property of SvgInk.
func InkNamed(name string) bool { return slices.Contains(inkProperties[:], name) }

// Declarations is f as the style of a picture's root element, for the texts in it.
func (f Font) Declarations() string {
	var said []string
	for _, name := range [...]string{PropFontSize, PropFontWeight, PropFontStyle, PropFontFamily} {
		if value := f.declared(name); value != "" {
			said = append(said, name+": "+value)
		}
	}

	return strings.Join(said, "; ")
}

// declared is what f says of one of its properties, as a picture reads it. A family whose name would
// need quotes to stand for itself alone is left out: a picture has no such face.
func (f Font) declared(name string) string {
	switch name {
	case PropFontSize:
		return decimalText(f.Size) + "px"
	case PropFontWeight:
		return decimalText(f.Weight)
	case PropFontStyle:
		if f.Italic {
			return "italic"
		}

		return "normal"
	}

	var families []string
	for _, entry := range f.Family {
		if family, _ := FamilyName(entry); plainFamily(family) {
			families = append(families, family)
		}
	}

	return strings.Join(families, ", ")
}

func plainFamily(name string) bool {
	other := func(r rune) bool {
		return r != ' ' && r != '-' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}

	return name != "" && !strings.ContainsFunc(name, other)
}

// text is p as a picture reads it. The reader of pictures knows no escape in an address: one that
// would need it is told as one that names nothing.
func (p SvgPaint) text() string {
	var parts []string
	plain := !strings.ContainsAny(p.Server, "()'\"\\; \t\n\f\r")
	switch {
	case p.Server == "":
	case !plain && p.Kind == PaintUnsaid:
		return SvgPaint{Kind: PaintNone}.text()
	case plain:
		parts = append(parts, "url("+p.Server+")")
	}

	switch p.Kind {
	case PaintUnsaid:
	case PaintNone:
		parts = append(parts, "none")
	case PaintCurrent:
		parts = append(parts, "currentColor")
	case PaintColor:
		parts = append(parts, RGBAText(p.Color))
	}

	return strings.Join(parts, " ")
}

func (l Length) inkText() string {
	if l.IsPercent {
		return decimalText(l.Percent) + "%"
	}

	return decimalText(l.Px) + "px"
}

// RGBAText is c as a picture of shapes is told a colour.
func RGBAText(c color.Color) string {
	rgb := c.SRGB()
	channel := func(v float32) string { return strconv.Itoa(int(math.Round(float64(v) * 255))) }

	return "rgba(" + channel(rgb[0]) + "," + channel(rgb[1]) + "," + channel(rgb[2]) + "," + decimalText(c.A) + ")"
}

func decimalText(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) }
