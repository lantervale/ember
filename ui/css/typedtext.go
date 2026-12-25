//ember:token-free
package css

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The texts of specified values that have no source, those of a rule written in
// Go. Each is "" for a value it cannot say. Numbers keep every digit, where the
// CSSOM's six would read back as another value.

// valueDeclared is specified, a value of any longhand, by its type.
func valueDeclared(specified any) string {
	switch value := specified.(type) {
	case specifiedLength:
		return sizeDeclared(value)
	case values.ColourValue:
		return colourDeclared(value)
	case values.FontSize:
		return fontSizeDeclared(value)
	case values.Width:
		return widthDeclared(value)
	case values.Thickness:
		return thicknessDeclared(value)
	case specifiedCorner:
		return cornerDeclared(value)
	case values.Position:
		return positionDeclared(value)
	case values.LineHeight:
		return lineHeightDeclared(value)
	case values.Stretch:
		return stretchDeclared(value)
	case values.Weight:
		return weightDeclared(value)
	case Dim:
		return numberDeclared(value)
	case computed.TextTransform:
		return textTransformDeclared(value)
	case computed.ColorScheme:
		return colorSchemeDeclared(value)
	case values.Display:
		return displayDeclared(value)
	case computed.Align:
		return alignText(value)
	case values.TabSize:
		return tabSizeDeclared(value)
	case values.Tolerance:
		return toleranceDeclared(value)
	case values.Image:
		return imageDeclared(value)
	default:
		return listDeclared(specified)
	}
}

// listDeclared is the text of a value that is a list, as a declaration says it;
// "" for a type with no text.
func listDeclared(specified any) string {
	switch value := specified.(type) {
	case []computed.Easing:
		return easingsDeclared(value)
	case []values.Track:
		return tracksDeclared(value)
	case []values.Shadow:
		return shadowsDeclared(value)
	case []values.LayerSize:
		return layerSizesDeclared(value)
	case []computed.BackgroundRepeat:
		return tilingsDeclared(value)
	case []values.Image:
		return imagesDeclared(value)
	default:
		return boxValueDeclared(specified)
	}
}

// boxValueDeclared is specified, a value of the longhands of the box and its
// stacking, by its type; "" for one no writer says.
func boxValueDeclared(specified any) string {
	switch value := specified.(type) {
	case values.BorderStyle:
		return borderStyleDeclared(value)
	case values.BorderSpacing:
		return borderSpacingDeclared(value)
	case values.ZIndex:
		return zIndexDeclared(value)
	case values.GridLine:
		return gridLineDeclared(value)
	case values.Visibility:
		return visibilityDeclared(value)
	default:
		return borderImageDeclared(specified)
	}
}

// borderImageDeclared is specified, a value of how a border's picture is cut and
// laid out, by its type; "" for one no writer says.
func borderImageDeclared(specified any) string {
	switch value := specified.(type) {
	case values.ImageSlice:
		return sliceDeclared(value)
	case [4]values.ImageWidth:
		return imageWidthsDeclared(value)
	case [2]computed.ImageRepeat:
		return imageRepeatText(value)
	default:
		return ""
	}
}

// sliceDeclared is a border image's slice, as few sides as say it, then fill
// where the middle is drawn.
func sliceDeclared(s values.ImageSlice) string {
	side := func(cut computed.ImageSlice) string {
		text := strconv.FormatFloat(float64(cut.V), 'f', -1, 32)
		if cut.Pct {
			return text + "%"
		}

		return text
	}
	sides := shortSides([4]string{side(s.Sides.Top), side(s.Sides.Right), side(s.Sides.Bottom), side(s.Sides.Left)})
	if s.Fill {
		return sides + " " + kwFill
	}

	return sides
}

// imageWidthsDeclared is a border image's widths, as few sides as say them; "" when
// one has no text.
func imageWidthsDeclared(widths [4]values.ImageWidth) string {
	var sides [4]string
	for i, width := range widths {
		sides[i] = imageWidthDeclared(width)
		if sides[i] == "" {
			return ""
		}
	}

	return shortSides(sides)
}

// imageWidthDeclared is one side of a border image's width: auto, a number of
// border widths, a percentage or a length.
func imageWidthDeclared(width values.ImageWidth) string {
	switch {
	case width.Auto:
		return kwAuto
	case width.Math != nil:
		return numberDeclared(*width.Math)
	case width.Times:
		return strconv.FormatFloat(float64(width.Value), 'f', -1, 32)
	case width.Pct:
		return strconv.FormatFloat(float64(width.Value), 'f', -1, 32) + "%"
	default:
		return sizeDeclared(width.Length)
	}
}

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

// sizeDeclared is s as a declaration says it.
func sizeDeclared(s specifiedLength) string {
	if s.Sized() != nil {
		return calcSizeDeclared(s.Sized())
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

// gapDeclared is a gap as a declaration says it, auto being its normal.
func gapDeclared(s specifiedLength) string {
	if s == (specifiedLength{}) {
		return kwNormal
	}

	return sizeDeclared(s)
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

// calcSizeDeclared is c as calc-size() says it, its calculation as a multiple of
// size plus the rest; "" for one that is no line through size.
func calcSizeDeclared(c *specifiedCalcSize) string {
	zero, one := c.Line()
	_, bends := c.Bent()
	if bends || zero.Maths() != nil || one.Maths() != nil {
		return ""
	}

	basis := "any"
	if !c.Any() {
		basis = sizeDeclared(c.Basis())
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

// colourDeclared is s as a declaration says it.
func colourDeclared(s values.ColourValue) string {
	switch s.Kind {
	case values.ColourPlain:
		return namedColourText(s.Name, s.Plain)
	case values.ColourCurrent:
		return kwCurrentColor
	case values.ColourAuto:
		return kwAuto
	case values.ColourWritten:
	}

	return colourExprText(s.Expr)
}

// colourExprText is e, a colour that waits for the element, as a declaration
// says it: a system colour, light-dark() and currentcolor, "" for the others.
func colourExprText(e values.Expr) string {
	switch e := e.(type) {
	case values.Plain:
		return namedColourText(e.Name, e.C)
	case values.Current:
		return kwCurrentColor
	case values.System:
		return e.Name
	case values.LightDark:
		light, dark := colourExprText(e.Light), colourExprText(e.Dark)
		if light == "" || dark == "" {
			return ""
		}

		return "light-dark(" + light + ", " + dark + ")"
	default:
		return ""
	}
}

// namedColourText is c by its name, or as plainColourText with none.
func namedColourText(name string, c values.Colour) string {
	if name != "" {
		return name
	}

	return plainColourText(c)
}

// plainColourText is c in rgb() when that says it whole, else in the function
// of its space with every digit.
func plainColourText(c values.Colour) string {
	short := rgbText(c.SRGB())
	read, err := colourParser{}.read(componentsOf(short)[0])
	if err == nil && read == c {
		return short
	}

	parts := make([]string, 0, 6)
	fn := spaceFunctions[c.Space]
	if fn == "" {
		fn = fnColor
		parts = append(parts, values.SpaceNames[c.Space])
	}
	for i, channel := range c.Ch {
		text := exactChannel(channel, c.Missing[i])
		if percented := (c.Space == values.HSL || c.Space == values.HWB) && i > 0; percented && !c.Missing[i] {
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

// familiesDeclared are the families of font-family, a name quoted where it would read
// as something else.
func familiesDeclared(families []string) string {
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

// widthDeclared is a border's width, one named by its word.
func widthDeclared(s values.Width) string {
	if !s.Named {
		return sizeDeclared(s.Length)
	}

	switch s.Pixels {
	case 1:
		return kwThin
	case 3:
		return kwMedium
	case 5:
		return kwThick
	default:
		return ""
	}
}

// spacingDeclared is a letter or word spacing, normal where nothing is added.
func spacingDeclared(s specifiedLength) string {
	if s == (specifiedLength{}) {
		return kwNormal
	}

	return sizeDeclared(s)
}

func fontSizeDeclared(s values.FontSize) string {
	switch s.Kind {
	case values.FontSizeSmaller:
		return "smaller"
	case values.FontSizeLarger:
		return "larger"
	case values.FontSizeKeyword:
		return fontKeywords[s.Keyword-1]
	case values.FontSizeLength:
	}

	return sizeDeclared(s.Length)
}

func thicknessDeclared(s values.Thickness) string {
	if s.FromFont {
		return kwFromFont
	}

	return sizeDeclared(s.Length)
}

// cornerDeclared is a corner's radii, one for a round corner.
func cornerDeclared(s specifiedCorner) string {
	width, height := sizeDeclared(s[0]), sizeDeclared(s[1])
	switch {
	case width == "" || height == "":
		return ""
	case width == height:
		return width
	default:
		return width + " " + height
	}
}

// positionDeclared is a position's two offsets, each after its side where one is
// from the right or the bottom.
func positionDeclared(s values.Position) string {
	x, y := sizeDeclared(s.X), sizeDeclared(s.Y)
	if x == "" || y == "" {
		return ""
	}
	if !s.Right && !s.Bottom {
		return x + " " + y
	}

	fromX, fromY := kwLeft, kwTop
	if s.Right {
		fromX = kwRight
	}
	if s.Bottom {
		fromY = kwBottom
	}

	return fromX + " " + x + " " + fromY + " " + y
}

func lineHeightDeclared(s values.LineHeight) string {
	switch s.Kind {
	case values.LineHeightNormal:
		return kwNormal
	case values.LineHeightFactor:
		return strconv.FormatFloat(float64(s.Factor), 'f', -1, 32)
	case values.LineHeightMath:
		return fnCalc + "(" + exactMaths.text(s.Math) + ")"
	case values.LineHeightLength:
	}

	return sizeDeclared(s.Length)
}

// tabSizeDeclared is a number of spaces, or a length.
func tabSizeDeclared(s values.TabSize) string {
	if !s.Spaces {
		return sizeDeclared(s.Length)
	}

	return numberDeclared(s.Count)
}

// numberDeclared is the number d, or the calculation that gives one.
func numberDeclared(d Dim) string {
	if d.HasTerms() || !d.IsNumber() {
		return fnCalc + "(" + exactMaths.text(d) + ")"
	}

	return exactNumber(d.Value())
}

// stretchDeclared is font-stretch, a word as the percentage it stands for.
func stretchDeclared(s values.Stretch) string {
	if s.Kind == values.StretchMath {
		return fnCalc + "(" + exactMaths.text(s.Math) + ")"
	}

	return strconv.FormatFloat(float64(s.Percent), 'f', -1, 32) + "%"
}

func weightDeclared(s values.Weight) string {
	switch s.Kind {
	case values.WeightNormal:
		return kwNormal
	case values.WeightBold:
		return "bold"
	case values.WeightBolder:
		return "bolder"
	case values.WeightLighter:
		return "lighter"
	case values.WeightMath:
		return fnCalc + "(" + exactMaths.text(s.Math) + ")"
	case values.WeightNumber:
	}

	return strconv.FormatFloat(float64(s.Number), 'f', -1, 32)
}

func toleranceDeclared(s values.Tolerance) string {
	switch {
	case s.Normal:
		return kwNormal
	case s.Infinite:
		return kwInfinite
	default:
		return sizeDeclared(s.Length)
	}
}

// shadowsDeclared are the shadows of text-shadow or box-shadow, none for none.
func shadowsDeclared(shadows []values.Shadow) string {
	if len(shadows) == 0 {
		return kwNone
	}

	written := make([]string, len(shadows))
	for i, shadow := range shadows {
		written[i] = shadowDeclared(shadow)
		if written[i] == "" {
			return ""
		}
	}

	return strings.Join(written, ", ")
}

// shadowDeclared is one shadow as Chrome orders it: its colour, unsaid when it is
// currentcolor, its lengths, then inset.
func shadowDeclared(s values.Shadow) string {
	var parts []string
	if s.Colour.Kind != values.ColourCurrent {
		colour := colourDeclared(s.Colour)
		if colour == "" {
			return ""
		}
		parts = append(parts, colour)
	}

	for _, length := range s.Lengths {
		text := sizeDeclared(length)
		if text == "" {
			return ""
		}
		parts = append(parts, text)
	}

	if s.Inset {
		parts = append(parts, kwInset)
	}

	return strings.Join(parts, " ")
}

// displayDeclared is display's word: the one that reads as d.
func displayDeclared(d values.Display) string {
	for name := range displays {
		if named, _ := readDisplay(word(name)); named == d {
			return name
		}
	}

	return ""
}

func textTransformDeclared(t computed.TextTransform) string {
	var words []string
	if t.Case != computed.NoTransform {
		words = append(words, keywordWriter(textCases)(t.Case))
	}
	if t.FullWidth {
		words = append(words, kwFullWidth)
	}
	if t.FullSizeKana {
		words = append(words, kwFullSizeKana)
	}

	switch {
	case t.Case == computed.MathAuto:
		return kwMathAuto
	case len(words) == 0:
		return kwNone
	default:
		return strings.Join(words, " ")
	}
}

func colorSchemeDeclared(s computed.ColorScheme) string {
	var words []string
	if s&computed.SchemeOnly != 0 {
		words = append(words, "only")
	}
	if s&computed.SchemeLight != 0 {
		words = append(words, "light")
	}
	if s&computed.SchemeDark != 0 {
		words = append(words, "dark")
	}
	if len(words) == 0 {
		return kwNormal
	}

	return strings.Join(words, " ")
}

// tracksDeclared are the sizes of grid tracks, side by side.
func tracksDeclared(tracks []values.Track) string {
	written := make([]string, len(tracks))
	for i, track := range tracks {
		written[i] = trackDeclared(track)
		if written[i] == "" {
			return ""
		}
	}

	return strings.Join(written, " ")
}

// trackDeclared is one track's size, a minmax() where its bounds differ.
func trackDeclared(t values.Track) string {
	lower, upper := sizeDeclared(t.Min), sizeDeclared(t.Max)
	switch {
	case lower == "" || upper == "":
		return ""
	case lower == upper:
		return lower
	default:
		return "minmax(" + lower + ", " + upper + ")"
	}
}

// borderStyleDeclared is the word of a border's style.
func borderStyleDeclared(s values.BorderStyle) string {
	if s.Hidden {
		return kwHidden
	}

	return ruleStyleNames[s.Style]
}

// borderSpacingDeclared is a border-spacing: one length where both axes share
// it, else the horizontal then the vertical.
func borderSpacingDeclared(s values.BorderSpacing) string {
	horizontal, vertical := sizeDeclared(s[0]), sizeDeclared(s[1])
	switch {
	case horizontal == "" || vertical == "":
		return ""
	case horizontal == vertical:
		return horizontal
	default:
		return horizontal + " " + vertical
	}
}

// gridLineDeclared is a grid line: auto, or span, the number and the name it has.
func gridLineDeclared(s values.GridLine) string {
	var words []string
	if s.Span {
		words = append(words, "span")
	}
	if s.Numbered {
		words = append(words, wholeDeclared(s.N))
	}
	if s.Name != "" {
		words = append(words, s.Name)
	}
	if len(words) == 0 {
		return kwAuto
	}

	return strings.Join(words, " ")
}

// wholeDeclared is a whole number, or the maths that gives it.
func wholeDeclared(s values.Whole) string {
	if s.Plain {
		return exactNumber(s.Num)
	}

	return numberDeclared(s.Math)
}

// zIndexDeclared is a z-index: auto, or its whole number as written.
func zIndexDeclared(s values.ZIndex) string {
	if s.Auto {
		return kwAuto
	}

	return wholeDeclared(s.N)
}

// visibilityDeclared is a visibility's word.
func visibilityDeclared(s values.Visibility) string {
	switch {
	case s.Visible:
		return kwVisible
	case s.Collapse:
		return kwCollapse
	default:
		return kwHidden
	}
}
