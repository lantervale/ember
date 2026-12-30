package css

import (
	"errors"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// checkPaint takes fill and stroke: none, a colour, or the address of a gradient or a pattern, with
// none or a colour after it for where it is missing.
func checkPaint(v []Component) error {
	rest := v
	if len(v) > 0 && urlTerm(v[0]) == nil {
		rest = v[1:]
	}

	switch {
	case len(v) == 0 || len(rest) > 1:
		return errors.New("expected none, a colour, or url() and one of the two")
	case len(rest) == 0 || isWord(rest[0], kwNone):
		return nil
	}

	return colorTerm(rest[0])
}

func readPaint(v []Component) (values.SvgPaint, bool) {
	var paint values.SvgPaint
	if len(v) == 0 {
		return paint, false
	}
	if urlTerm(v[0]) == nil {
		paint.Server, _ = filterURL(v[0])
		v = v[1:]
	}

	switch {
	case len(v) == 0:
		return paint, true
	case isWord(v[0], kwNone):
		paint.Kind = computed.PaintNone
		return paint, true
	}
	colour, ok := readColourValue(false)(v[0])
	paint.Kind, paint.Colour = computed.PaintColor, colour

	return paint, ok
}

// dashesOf are the lengths of a stroke-dasharray, which a comma, a space or both may stand between, and
// whether v has them so.
func dashesOf(v []Component) ([]Component, bool) {
	var dashes []Component
	expects := true
	for i, c := range v {
		if c.Kind != Comma {
			dashes, expects = append(dashes, c), false
			continue
		}
		if expects || i == len(v)-1 {
			return nil, false
		}
		expects = true
	}

	return dashes, len(dashes) > 0
}

func checkDashes(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	dashes, apart := dashesOf(v)
	if !apart {
		return errors.New("expected none, or lengths")
	}

	for _, dash := range dashes {
		if err := either(number, sizeLP)(dash); err != nil {
			return err
		}
	}

	return nil
}

func readDashes(v []Component) ([]values.Size, bool) {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil, true
	}

	dashes, apart := dashesOf(v)
	var sizes []values.Size
	for _, dash := range dashes {
		size, ok := readStrokeWidth(dash)
		if !ok {
			return nil, false
		}
		sizes = append(sizes, size)
	}

	return sizes, apart
}

func checkPaintOrder(v []Component) error {
	if _, ok := readPaintOrder(v); !ok {
		return errors.New("expected normal, or fill, stroke and markers, each once at most")
	}

	return nil
}

var _ = specifiedForm(computed.PropPaintOrder, func(v []Component) string {
	order, read := readPaintOrder(items(v))
	if !read {
		return specifiedText(computed.PropPaintOrder, v)
	}

	return order.String()
})

var _ = specifiedForm(computed.PropStrokeDasharray, func(v []Component) string {
	dashes, _ := dashesOf(items(v))
	var parts []string
	for _, dash := range dashes {
		parts = append(parts, specifiedText(computed.PropStrokeDasharray, []Component{dash}))
	}

	return strings.Join(parts, ", ")
})

// readPaintOrder reads which of fill, stroke and markers comes first, and next: those not named come
// after, in that order.
func readPaintOrder(v []Component) (computed.PaintOrder, bool) {
	if len(v) == 1 && isWord(v[0], kwNormal) {
		return computed.PaintNormal, true
	}

	parts := []string{computed.PropFill, computed.PropStroke, "markers"}
	var named []string
	for _, c := range v {
		at := slices.IndexFunc(parts, func(part string) bool { return isWord(c, part) })
		if at < 0 {
			return computed.PaintNormal, false
		}
		named = append(named, parts[at])
		parts = slices.Delete(parts, at, at+1)
	}
	if len(named) == 0 {
		return computed.PaintNormal, false
	}

	return paintOrders[strings.Join(slices.Concat(named, parts), " ")], true
}

//nolint:gochecknoglobals // lookup table
var paintOrders = map[string]computed.PaintOrder{
	"fill stroke markers": computed.PaintFill,
	"fill markers stroke": computed.PaintFillMarkers,
	"stroke fill markers": computed.PaintStroke,
	"stroke markers fill": computed.PaintStrokeMarkers,
	"markers fill stroke": computed.PaintMarkers,
	"markers stroke fill": computed.PaintMarkersStroke,
}

// readStrokeWidth reads a length, a percentage or a number, which is of pixels.
func readStrokeWidth(c Component) (values.Size, bool) {
	if c.Kind == Number {
		c.Kind, c.Unit = Dimension, "px"
	}

	return readLength(c)
}

//nolint:gochecknoglobals // lookup table
var textAnchors = map[string]computed.TextAnchor{
	kwStart:  computed.AnchorTextStart,
	"middle": computed.AnchorTextMiddle,
	kwEnd:    computed.AnchorTextEnd,
}

//nolint:gochecknoglobals // lookup table
var lineCaps = map[string]computed.LineCap{
	"butt":   computed.CapButt,
	"round":  computed.CapRound,
	"square": computed.CapSquare,
}

//nolint:gochecknoglobals // lookup table
var lineJoins = map[string]computed.LineJoin{
	"miter": computed.JoinMiter,
	"round": computed.JoinRound,
	"bevel": computed.JoinBevel,
}

//nolint:gochecknoglobals // lookup table
var windingRules = map[string]computed.WindingRule{
	"nonzero": computed.WindingNonzero,
	"evenodd": computed.WindingEvenOdd,
}

var _ = writesInk()

// writesInk registers the writers of the longhands of an svg element's ink.
func writesInk() bool {
	for name, write := range map[string]func(ink computed.SvgInk) string{
		computed.PropFill:          func(ink computed.SvgInk) string { return paintText(ink.Fill) },
		computed.PropStroke:        func(ink computed.SvgInk) string { return paintText(ink.Stroke) },
		computed.PropFillOpacity:   func(ink computed.SvgInk) string { return decimal(ink.FillOpacity) },
		computed.PropStrokeOpacity: func(ink computed.SvgInk) string { return decimal(ink.StrokeOpacity) },
		computed.PropStrokeWidth:   func(ink computed.SvgInk) string { return lengthValue(ink.StrokeWidth) },
		computed.PropTextAnchor:    func(ink computed.SvgInk) string { return ink.Anchor.String() },

		computed.PropStrokeLinecap:    func(ink computed.SvgInk) string { return ink.Cap.String() },
		computed.PropStrokeLinejoin:   func(ink computed.SvgInk) string { return ink.Join.String() },
		computed.PropStrokeMiterlimit: func(ink computed.SvgInk) string { return decimal(ink.MiterLimit) },
		computed.PropStrokeDasharray:  func(ink computed.SvgInk) string { return dashesText(ink.Dashes) },
		computed.PropStrokeDashoffset: func(ink computed.SvgInk) string { return lengthValue(ink.DashOffset) },
		computed.PropFillRule:         func(ink computed.SvgInk) string { return ink.FillRule.String() },
		computed.PropClipRule:         func(ink computed.SvgInk) string { return ink.ClipRule.String() },
		computed.PropPaintOrder:       func(ink computed.SvgInk) string { return ink.PaintOrder.String() },
	} {
		writes(name, func(s *computed.Computed) string { return write(s.Ink()) }, always)
	}

	return true
}

func dashesText(dashes []computed.Length) string {
	if len(dashes) == 0 {
		return kwNone
	}

	var parts []string
	for _, dash := range dashes {
		parts = append(parts, lengthValue(dash))
	}

	return strings.Join(parts, ", ")
}

// paintText is a paint as computed, its colour in hexadecimal; currentcolor is the word, which
// unsetColourText writes as the colour of the element asked.
func paintText(p computed.SvgPaint) string {
	var parts []string
	if p.Server != "" {
		parts = append(parts, `url("`+p.Server+`")`)
	}

	switch p.Kind {
	case computed.PaintUnsaid:
	case computed.PaintNone:
		parts = append(parts, kwNone)
	case computed.PaintCurrent:
		parts = append(parts, kwCurrentColor)
	case computed.PaintColor:
		parts = append(parts, colourText(p.Color))
	}

	return strings.Join(parts, " ")
}
