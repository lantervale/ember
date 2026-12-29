package css

import (
	"errors"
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
	} {
		writes(name, func(s *computed.Computed) string { return write(s.Ink()) }, always)
	}

	return true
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
