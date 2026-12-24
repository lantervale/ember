package css

import (
	"fmt"
	"math"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// Dim is the maths of a value, values.Dim: a length, percentage, number,
// angle, time or flex value as a sum of parts and the math functions left
// on them. The language reads one out of its text here and writes it back;
// the engine works it out (decision 0299).
type Dim = values.Dim

// Units are what the relative units of a Dim stand for, values.Units.
type Units = values.Units

type dimType = values.Type

//nolint:gochecknoglobals // the types of the values a Dim may end as
var (
	typeNumber  = values.Number
	typeLength  = values.Length
	typeAngle   = values.Angle
	typeTime    = values.Time
	typePercent = values.Percent
	typeFlex    = values.Flex
)

type relUnit = values.RelUnit

const (
	unitEx    = values.UnitEx
	unitCh    = values.UnitCh
	unitCap   = values.UnitCap
	unitIc    = values.UnitIc
	unitLh    = values.UnitLh
	unitRex   = values.UnitRex
	unitRch   = values.UnitRch
	unitRcap  = values.UnitRcap
	unitRic   = values.UnitRic
	unitRlh   = values.UnitRlh
	unitVw    = values.UnitVw
	unitVh    = values.UnitVh
	unitVmin  = values.UnitVmin
	unitVmax  = values.UnitVmax
	unitCqw   = values.UnitCqw
	unitCqh   = values.UnitCqh
	unitCqmin = values.UnitCqmin
	unitCqmax = values.UnitCqmax
	relUnits  = values.RelUnits
)

const (
	fontUnits      = values.FontUnits
	viewportUnits  = values.ViewportUnits
	containerUnits = values.ContainerUnits
)

// relativeUnits are the units of Rel by name.
//
//nolint:gochecknoglobals // lookup table
var relativeUnits = values.RelativeUnits

// The values the element, rest, corner, border and rule families read are
// values' (ember#867 step 6): the same types under the names this package
// knew them by.
type (
	specifiedThickness       = values.Thickness
	specifiedWidth           = values.Width
	specifiedTabSize         = values.TabSize
	specifiedTolerance       = values.Tolerance
	specifiedLineHeight      = values.LineHeight
	specifiedStretch         = values.Stretch
	specifiedWeight          = values.Weight
	specifiedWhole           = values.Whole
	specifiedCount           = values.Count
	specifiedLines           = values.Lines
	specifiedGridLine        = values.GridLine
	specifiedBaselineShift   = values.BaselineShift
	specifiedSizeAdjust      = values.SizeAdjust
	emphasisMarks            = values.EmphasisMarks
	specifiedEmphasis        = values.Emphasis
	specifiedHyphenChars     = values.HyphenChars
	specifiedFontSize        = values.FontSize
	specifiedContainerType   = values.ContainerType
	specifiedIntrinsicSize   = values.IntrinsicSize
	specifiedClipping        = values.Clipping
	specifiedScrollbarColour = values.ScrollbarColour
	specifiedOrigin          = values.Origin
	specifiedVisibility      = values.Visibility
	specifiedZIndex          = values.ZIndex
	specifiedBorderSpacing   = values.BorderSpacing
	specifiedCornerShape     = values.CornerShape
	specifiedBorderStyle     = values.BorderStyle
	specifiedRuleInset       = values.RuleInset
	specifiedListStyle       = values.ListStyleType
)

// The gap rules' lists, generic over the value read, are values' too.
type (
	specifiedRuleList[S any]  = values.RuleList[S]
	specifiedRuleEntry[S any] = values.RuleEntry[S]
)

const (
	lineHeightNormal = values.LineHeightNormal
	lineHeightFactor = values.LineHeightFactor
	lineHeightMath   = values.LineHeightMath
	lineHeightLength = values.LineHeightLength

	stretchPercent = values.StretchPercent
	stretchMath    = values.StretchMath

	weightNumber  = values.WeightNumber
	weightNormal  = values.WeightNormal
	weightBold    = values.WeightBold
	weightBolder  = values.WeightBolder
	weightLighter = values.WeightLighter
	weightMath    = values.WeightMath

	fontSizeLength  = values.FontSizeLength
	fontSizeKeyword = values.FontSizeKeyword
	fontSizeSmaller = values.FontSizeSmaller
	fontSizeLarger  = values.FontSizeLarger
)

// addDims is d plus o, or minus o for sign -1, in calc()'s words when
// their types can't be added.
func addDims(d, o Dim, sign float64) (Dim, error) {
	sum, ok := d.Add(o, sign)
	if ok {
		return sum, nil
	}
	if d.IsFlex() || o.IsFlex() {
		return Dim{}, fmt.Errorf("fr can't be used in calc()")
	}

	return Dim{}, fmt.Errorf("calc() can't add %s to %s", o.Type(), d.Type())
}

// multiplyDims is d times o, or divided by o, in calc()'s words for a flex
// value.
func multiplyDims(d, o Dim, divide bool) (Dim, error) {
	product, ok := d.Multiply(o, divide)
	if !ok {
		return Dim{}, fmt.Errorf("fr can't be used in calc()")
	}

	return product, nil
}

// absoluteUnits are the absolute lengths in CSS pixels.
//
//nolint:gochecknoglobals // lookup table
var absoluteUnits = map[string]float64{"px": 1, "in": 96, "cm": 96 / 2.54, "mm": 96 / 25.4, "q": 96 / 101.6,
	"pt": 96.0 / 72, "pc": 16}

// parseDim reads one component as a length, percentage, number, angle or
// flex value, math functions included.
func parseDim(c Component) (Dim, error) {
	d, err := dimOf(c)
	if err != nil {
		return Dim{}, err
	}
	switch d.Type() {
	case typeNumber, typeLength, typeAngle, typePercent, typeFlex:
		return d, nil
	}
	return Dim{}, fmt.Errorf("%s() makes %s", c.Text, d.Type())
}

// dimOf is parseDim without the check that the value ends as one type, a
// part of a math function.
func dimOf(c Component) (Dim, error) {
	switch c.Kind {
	case Number:
		return Dim{Num: c.Num}, nil
	case Percentage:
		return values.Pct(c.Num), nil
	case Dimension:
		unit := strings.ToLower(c.Unit)
		if px, ok := absoluteUnits[unit]; ok {
			return values.Pixels(c.Num * px), nil
		}
		if deg, ok := angleUnits[unit]; ok {
			return values.Degrees(c.Num * deg), nil
		}
		switch unit {
		case "s":
			return values.Seconds(c.Num), nil
		case "ms":
			return values.Seconds(c.Num / 1000), nil
		case "em":
			return values.Ems(c.Num), nil
		case unitRem:
			return values.Rems(c.Num), nil
		case "fr":
			return values.Flexes(c.Num), nil
		}
		if u, ok := relativeUnits[unit]; ok {
			return values.Relative(u, c.Num), nil
		}
		return Dim{}, fmt.Errorf("unit %q is not supported", c.Unit)
	case Function:
		return parseMath(strings.ToLower(c.Text), c.Args)
	case EOF, Ident, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Whitespace, CDO, CDC, Colon, Semicolon,
		Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return Dim{}, fmt.Errorf("expected a length, found %q", c.String())
}

func parseCalc(args []Component) (Dim, error) {
	cp := calcParser{cs: trim(args)}
	if len(cp.cs) == 0 {
		return Dim{}, fmt.Errorf("calc() is empty")
	}
	d, err := cp.sum()
	if err != nil {
		return Dim{}, err
	}
	if cp.i < len(cp.cs) {
		return Dim{}, fmt.Errorf("unexpected %q in calc()", cp.cs[cp.i].String())
	}
	return d, nil
}

type calcParser struct {
	cs []Component
	i  int
}

func (p *calcParser) space() bool {
	saw := false
	for p.i < len(p.cs) && p.cs[p.i].Kind == Whitespace {
		p.i++
		saw = true
	}
	return saw
}

func (p *calcParser) sum() (Dim, error) {
	d, err := p.product()
	if err != nil {
		return Dim{}, err
	}
	for {
		start := p.i
		before := p.space()
		if p.i >= len(p.cs) || p.cs[p.i].Kind != Delim || p.cs[p.i].Text != "+" && p.cs[p.i].Text != "-" {
			p.i = start
			return d, nil
		}
		op := p.cs[p.i].Text
		p.i++
		if !before || !p.space() {
			return Dim{}, fmt.Errorf("calc() needs spaces around %q", op)
		}
		var o Dim
		if o, err = p.product(); err != nil {
			return Dim{}, err
		}
		sign := 1.0
		if op == "-" {
			sign = -1
		}
		if d, err = addDims(d, o, sign); err != nil {
			return Dim{}, err
		}
	}
}

func (p *calcParser) product() (Dim, error) {
	d, err := p.value()
	if err != nil {
		return Dim{}, err
	}
	for {
		start := p.i
		p.space()
		if p.i >= len(p.cs) || p.cs[p.i].Kind != Delim || p.cs[p.i].Text != "*" && p.cs[p.i].Text != "/" {
			p.i = start
			return d, nil
		}
		op := p.cs[p.i].Text
		p.i++
		p.space()
		var o Dim
		if o, err = p.value(); err != nil {
			return Dim{}, err
		}
		if d, err = multiplyDims(d, o, op == "/"); err != nil {
			return Dim{}, err
		}
	}
}

func (p *calcParser) value() (Dim, error) {
	if p.i >= len(p.cs) {
		return Dim{}, fmt.Errorf("calc() ends too early")
	}
	c := p.cs[p.i]
	p.i++
	if c.Kind == LParen {
		return parseCalc(c.Args)
	}
	if v, ok := mathConstants[strings.ToLower(c.Text)]; ok && c.Kind == Ident {
		return Dim{Num: v}, nil
	}
	d, err := dimOf(c)
	if err == nil && d.IsFlex() {
		return Dim{}, fmt.Errorf("fr can't be used in calc()")
	}
	return d, err
}

// Color is a colour in sRGB, values.Color; the language writes one as
// rgbText does.
type Color = values.Color

// rgbText writes c as the legacy rgb() the CSSOM serializes a colour
// in: rgb() when opaque, rgba() with its alpha otherwise.
func rgbText(c Color) string {
	if c.A >= 1 {
		return fmt.Sprintf("rgb(%d, %d, %d)", eightBit(c.R), eightBit(c.G), eightBit(c.B))
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", eightBit(c.R), eightBit(c.G), eightBit(c.B), trimFloat(c.A))
}

// eightBit is the channel v, 0 to 1, in 0 to 255, a half rounded up as
// Chrome rounds it, even when float arithmetic left it a hair under: a
// turn through hsl() or hwb() leaves 127.5 at 127.4999999.
func eightBit(v float64) int {
	scaled := v * 255
	settled := math.Round(scaled*1e6) / 1e6

	return int(math.Round(settled))
}

func trimFloat(v float64) string {
	s := fmt.Sprintf("%.3f", v)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// parseColor reads a colour: hex, a named colour, transparent, a colour
// function of any space (rgb(), hsl(), hwb(), lab(), lch(), oklab(),
// oklch(), color()), relative to another colour or not, color-mix(), or
// a system colour or light-dark(), both as in the light scheme: the
// cascade resolves them in the element's first (inScheme). currentcolor
// alone is the caller's to handle; inside a function it is black here,
// the element's colour where the cascade reads it (colorIn).
func parseColor(c Component) (Color, error) { return colorIn(c, nil) }

// plainColor reads a colour that is no function.
func plainColor(c Component) (Color, error) {
	switch c.Kind {
	case Hash:
		return values.ParseHex(c.Text)
	case Ident:
		if strings.EqualFold(c.Text, "transparent") {
			return Color{}, nil
		}
		if v, ok := values.NamedColour(strings.ToLower(c.Text)); ok {
			return Color{R: float64(v>>16) / 255, G: float64(v>>8&0xff) / 255, B: float64(v&0xff) / 255, A: 1}, nil
		}
		if sys, ok := systemColor(c, false); ok {
			return sys, nil
		}
		return Color{}, fmt.Errorf("unknown colour %q", c.Text)
	case Function:
		return Color{}, fmt.Errorf("%s() colours are not supported", c.Text)
	case EOF, AtKeyword, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace, CDO, CDC,
		Colon, Semicolon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return Color{}, fmt.Errorf("expected a colour, found %q", c.String())
}

// angle reads an angle in degrees: 0, an angle or a math function of
// angles, its relative units, if any, of nothing.
func angle(c Component) (float64, error) {
	if c.Kind == Number && c.Num == 0 {
		return 0, nil
	}
	d, err := parseDim(c)
	if err != nil || d.Type() != typeAngle || d.HasPercent() {
		return 0, fmt.Errorf("expected an angle, found %q", c.String())
	}
	return float64(computed.Finite(d.Absolute(&Units{}).Resolve(0), math.MaxFloat32)), nil
}

// duration reads a time in seconds: a time in s or ms, or a math
// function of times.
func duration(c Component) (float64, error) {
	if c.Kind == Dimension || c.Kind == Function {
		if d, err := dimOf(c); err == nil && d.Type() == typeTime && !d.HasPercent() {
			if v, ok := d.Constant(); ok {
				return v, nil
			}
		}
	}
	return 0, fmt.Errorf("expected a time in s or ms, found %q", c.String())
}

func clamp01(v float64) float64 { return min(max(v, 0), 1) }
