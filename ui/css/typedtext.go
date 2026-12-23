package css

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// The texts of specified values that have no source, those of a rule written in
// Go. Each is "" for a value it cannot say. Numbers keep every digit, where the
// CSSOM's six would read back as another value.

// exactMaths writes a calculation that reads back as the same value.
//
//nolint:gochecknoglobals // a fixed value
var exactMaths = mathWriter{number: exactNumber, zeroPercent: true}

// exactNumber is v with every digit it takes to read it back, and no exponent.
func exactNumber(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return calcNumber(v)
	}
	if v == 0 {
		return "0" // never -0
	}

	return strconv.FormatFloat(v, 'f', -1, 64)
}

// sizeText is s as a declaration says it.
func sizeText(s specifiedLength) string {
	if s.Sized() != nil {
		return calcSizeText(s.Sized())
	}

	if s.Kind() == computed.Fixed {
		return lengthSumText(s)
	}
	if s == values.NewSize(computed.FitContent, Dim{}) {
		return kwFitContent
	}
	if s.Kind() == computed.FitContent {
		return kwFitContent + "(" + lengthSumText(s) + ")"
	}

	return sizingWord(s.Kind())
}

// sizingWord is the keyword of the kind, "" for a kind no keyword names.
func sizingWord(kind computed.LengthKind) string {
	words := []string{kwAuto, kwNone, kwMinContent, kwMaxContent, kwStretch}
	for _, word := range words {
		if sizingKeywordOf(word) == kind {
			return word
		}
	}

	return ""
}

// lengthSumText is the length-percentage of s: alone when it is one length or
// percentage, else in calc().
func lengthSumText(s specifiedLength) string {
	sum := s.Maths()
	if sum == nil {
		common := commonSum(s)
		sum = &common
	}
	if sum.IsFlex() {
		return exactNumber(sum.Fr) + "fr"
	}

	parts := len(exactMaths.constants(*sum)) + len(sum.Terms())
	switch {
	case parts == 0:
		return zeroPx
	case parts == 1 && !sum.HasTerms() && !math.IsInf(sum.Value(), 0) && !math.IsNaN(sum.Value()):
		return exactMaths.text(*sum)
	default:
		return fnCalc + "(" + exactMaths.text(*sum) + ")"
	}
}

// commonSum is the common value of s, a sum of pixels, ems, rems and a
// percentage, as a calculation.
func commonSum(s specifiedLength) Dim {
	sum := values.Pixels(s.Px())
	parts := []Dim{values.Ems(s.Em()), values.Rems(s.Rem())}
	if percent, isPercent := s.Percent(); isPercent {
		parts = append(parts, values.Pct(percent))
	}
	for _, part := range parts {
		sum, _ = sum.Add(part, 1)
	}

	return sum
}

// calcSizeText is c as calc-size() says it, its calculation as a multiple of
// size plus the rest; "" for one that is no line through size.
func calcSizeText(c *specifiedCalcSize) string {
	zero, one := c.Line()
	_, bends := c.Bent()
	if bends || zero.Maths() != nil || one.Maths() != nil {
		return ""
	}

	basis := "any"
	if !c.Any() {
		basis = sizeText(c.Basis())
	}
	if basis == "" {
		return ""
	}

	rest := exactMaths.text(commonSum(zero))
	if zero == values.NewSize(computed.Fixed, Dim{}) {
		rest = zeroPx
	}
	multiple := one.Px() - zero.Px()
	if multiple == 0 {
		return "calc-size(" + basis + ", " + rest + ")"
	}

	return "calc-size(" + basis + ", size * " + exactNumber(multiple) + " + " + rest + ")"
}

// colourValueText is s as a declaration says it.
func colourValueText(s specifiedColour) string {
	switch s.kind {
	case colourPlain:
		return plainColourText(s.plain)
	case colourCurrent:
		return kwCurrentColor
	case colourAuto:
		return kwAuto
	case colourWritten:
	}

	return colourExprText(s.expr)
}

// colourExprText is e, a colour that waits for the element, as a declaration
// says it: a system colour, light-dark() and currentcolor, "" for the others.
func colourExprText(e colourExpr) string {
	switch e := e.(type) {
	case plainExpr:
		return plainColourText(e.C)
	case currentExpr:
		return kwCurrentColor
	case systemExpr:
		return systemColourName(e)
	case lightDarkExpr:
		light, dark := colourExprText(e.Light), colourExprText(e.Dark)
		if light == "" || dark == "" {
			return ""
		}

		return "light-dark(" + light + ", " + dark + ")"
	default:
		return ""
	}
}

// systemColourName is the name of the system colour e is, the first in the
// alphabet of those that are the same.
func systemColourName(e systemExpr) string {
	names := make([]string, 0, len(systemColors))
	for name := range systemColors {
		names = append(names, name)
	}
	slices.Sort(names)

	for _, name := range names {
		light, _ := systemColor(word(name), false)
		dark, _ := systemColor(word(name), true)
		if e == (systemExpr{Light: light, Dark: dark}) {
			return name
		}
	}

	return ""
}

// plainColourText is c in rgb() when that says it whole, else in the function
// of its space with every digit.
func plainColourText(c colour) string {
	short := rgbText(c.SRGB())
	read, err := colourParser{}.read(componentsOf(short)[0])
	if err == nil && read == c {
		return short
	}

	parts := make([]string, 0, 6)
	fn := spaceFunctions[c.Space]
	if fn == "" {
		fn = fnColor
		parts = append(parts, colorSpaceNames[c.Space])
	}
	for i, channel := range c.Ch {
		text := exactChannel(channel, c.Missing[i])
		if percented := (c.Space == spaceHSL || c.Space == spaceHWB) && i > 0; percented && !c.Missing[i] {
			text += "%"
		}
		parts = append(parts, text)
	}
	if c.Missing[3] || c.Alpha != 1 {
		parts = append(parts, "/", exactChannel(c.Alpha, c.Missing[3]))
	}

	return fn + "(" + strings.Join(parts, " ") + ")"
}

// exactChannel is a colour's channel v with every digit, none when missing.
func exactChannel(v float64, missing bool) string {
	switch {
	case missing:
		return kwNone
	case math.IsInf(v, 0) || math.IsNaN(v):
		return fnCalc + "(" + exactNumber(v) + ")"
	default:
		return exactNumber(v)
	}
}

// familiesText are the families of font-family, a name quoted where it would read
// as something else.
func familiesText(families []string) string {
	written := make([]string, len(families))
	for i, name := range families {
		written[i] = familyWritten(name)
	}

	return strings.Join(written, ", ")
}

// familyWritten is one family as font-family says it: a generic one by its
// keyword.
func familyWritten(name string) string {
	if genericFamily(name) {
		return name
	}

	bare, _ := computed.FamilyName(name)

	return quotedFamily(bare)
}
