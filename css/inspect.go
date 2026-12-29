package css

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/values"
)

// inlinifiedFixed writes the display of a box a ruby inlinified, c its
// style, as it computes there: block as inline-block, flex, grid and
// table as their inline forms.
func inlinifiedFixed(out map[string]cascadedValue, c *computed.Computed) {
	v, asked := out[computed.PropDisplay]
	if !asked {
		return
	}
	inline := map[string]computed.Display{
		kwBlock:            computed.InlineBlock,
		kwFlex:             computed.InlineFlex,
		computed.ShortGrid: computed.InlineGrid,
		"table":            computed.InlineBlock,
	}
	if d, ok := inline[v.text]; ok && c.Display == d {
		out[computed.PropDisplay] = cascadedValue{text: "inline-" + v.text, declared: v.declared}
	}
}

// blockifiedWord is the display a blockified box computes to and Chrome's word
// for it.
type blockifiedWord struct {
	display computed.Display
	word    string
}

// blockifiedWords are the displays the engine blockifies (CSS Display 3: the root,
// a box out of the flow, a float, a flex or grid item, a legend), by their word, and
// contents, none on an element that is more than its contents, such as a picture.
//
//nolint:gochecknoglobals // lookup table
var blockifiedWords = blockifiedTable()

func blockifiedTable() map[string]blockifiedWord {
	words := map[string]blockifiedWord{
		kwInline:          {computed.Block, kwBlock},
		kwInlineBlock:     {computed.Block, kwBlock},
		kwInlineFlex:      {computed.FlexDisplay, kwFlex},
		kwInlineGrid:      {computed.GridDisplay, computed.ShortGrid},
		kwInlineTable:     {computed.Block, kwTable},
		kwWebkitInlineBox: {computed.FlexDisplay, kwWebkitBox},
		kwRuby:            {computed.Block, "block ruby"},
		kwRubyText:        {computed.Block, kwBlock},
		kwContents:        {computed.DisplayNone, kwNone},
	}
	for part := range tableParts {
		words[part] = blockifiedWord{computed.Block, kwBlock}
	}

	return words
}

// blockifiedFixed writes the display of a box the engine blockified, c its style,
// as it computes there: inline and inline-block as block, inline-flex as flex,
// inline-grid as grid, inline-table as table, a table part as block, contents as none
// where the element shows nothing with it. A table part or a ruby's annotation still one
// is left as declared.
func blockifiedFixed(out map[string]cascadedValue, c *computed.Computed) {
	v, asked := out[computed.PropDisplay]
	if !asked {
		return
	}
	to, ok := blockifiedWords[v.text]
	if !ok || c.Display != to.display {
		return
	}
	if _, part := tableParts[v.text]; part && c.TablePart != computed.NoTablePart {
		return
	}
	if _, part := rubyParts[v.text]; part && c.Ruby == computed.RubyText {
		return
	}
	out[computed.PropDisplay] = cascadedValue{text: to.word, declared: v.declared}
}

// topLayerFixed writes the display and position of an element of the top
// layer, or of a ::backdrop, as they compute there: display: contents as
// block, a static, relative or sticky position as absolute.
func topLayerFixed(out map[string]cascadedValue) {
	if v, asked := out[computed.PropDisplay]; asked && v.text == kwContents {
		out[computed.PropDisplay] = cascadedValue{text: kwBlock}
	}
	if v, asked := out["position"]; asked {
		switch v.text {
		case kwStatic, "relative", "sticky":
			out["position"] = cascadedValue{text: "absolute"}
		}
	}
}

// markerDisplayFixed writes the display of a ::marker, which no rule sets and
// which is not its list item's: inline for a marker inside, inline-block for
// one outside, as Chrome's.
func markerDisplayFixed(out map[string]cascadedValue, c *computed.Computed) {
	if _, asked := out[computed.PropDisplay]; !asked {
		return
	}
	display := kwInlineBlock
	if c.ListInside {
		display = kwInline
	}

	out[computed.PropDisplay] = cascadedValue{text: display}
}

// firstLineFixed writes the display of a ::first-line, inline whatever its
// rule declares: display does not apply to it.
func firstLineFixed(out map[string]cascadedValue) {
	if _, asked := out[computed.PropDisplay]; !asked {
		return
	}

	out[computed.PropDisplay] = cascadedValue{text: kwInline}
}

// firstLetterFixed writes the display of a ::first-letter, whose rule may float
// it and declares no display that applies: block where floated, by the float its
// own rule declares (floated, empty for none), inline otherwise.
func firstLetterFixed(out map[string]cascadedValue, floated string) {
	if _, asked := out[computed.PropDisplay]; !asked {
		return
	}
	display := kwInline
	if floated != "" && floated != kwNone {
		display = kwBlock
	}

	out[computed.PropDisplay] = cascadedValue{text: display}
}

// markerFixed are the values a ::marker computes to whatever its list
// item's: Chrome neither inherits them nor lets a rule set them.
//
//nolint:gochecknoglobals // lookup table
var markerFixed = map[string]string{computed.PropTextIndent: zeroPx, computed.PropTextAlign: kwStart}

// valuesOf is the value of each of names that the declarations of set give
// the style on computes, and the names of those that inherit instead.
func valuesOf(
	on cascade.ElementRead,
	set *cascade.InspectedElement,
	names []string,
) (map[string]cascadedValue, []string) {
	x := readBackOn(on)
	c := x.Style()
	out := make(map[string]cascadedValue, len(names))
	var inherited []string
	for _, name := range names {
		d, v, kw := x.declaredValue(name, set.Declaration(name))
		switch {
		case kw == kwInherit, kw == kwUnset && properties.Known[name].Inherited:
			inherited = append(inherited, name)
		case borderSides[name] != nil:
			width := borderSides[name](c)
			out[name] = cascadedValue{text: pixels(float64(width)), declared: kw == ""}
		case name == computed.PropFontSize:
			out[name] = cascadedValue{text: pixels(float64(c.Font.Size)), declared: kw == ""}
		case kw != "" && isAlignLonghand(name):
			out[name] = cascadedValue{text: alignComputed(properties.Known[name].Initial)}
		case kw != "" && colored[name] && properties.Known[name].Initial == kwCurrentColor:
			out[name] = cascadedValue{text: elementColour(c)}
		case kw != "":
			out[name] = cascadedValue{text: initialTextOn(set.OwnInitial(), name)}
		case name == computed.PropOutlineWidth || name == propOutlineOffset:
			// snapped to device pixels as a border's width, one under one to one
			x.placeRead(name, v)
			out[name] = cascadedValue{text: pixels(float64(x.SnappedWidth(outlineLength(name, c)))), declared: true}
		case name == computed.PropFlexWrap:
			out[name] = cascadedValue{text: flexWrapText[flexWrapOf(v)], declared: true}
		case name == computed.PropFlexLineCount:
			count, _ := readWhole(v[0])
			out[name] = cascadedValue{text: strconv.Itoa(x.LineCount(count)), declared: true}
		case percentRandom(v) && !colored[name]:
			// a random() left for a percentage, as Chrome keeps it
			out[name] = cascadedValue{text: x.randomComputedText(v), declared: true}
		case len(v) == 1 && isCalcSize(v[0]) && (!writtenFromStyle[name] || !calcSizeMultipliesOut(v[0])):
			out[name] = cascadedValue{text: x.computedText(name, v), declared: true}
		case writtenFromStyle[name] && colored[name]:
			inItsScheme := inScheme(v, c.Dark)
			out[name] = cascadedValue{text: x.fromStyle(name, inItsScheme, nil), declared: true}
		case writtenFromStyle[name]:
			out[name] = cascadedValue{text: x.fromStyle(name, v, d), declared: true}
		case colored[name]:
			current := currentColourOf(c)
			inItsScheme := inScheme(v, c.Dark)
			resolved := computedColours(withCurrentColour(inItsScheme, current))
			out[name] = cascadedValue{text: x.written(resolved), declared: true}
		case isAlignLonghand(name):
			out[name] = cascadedValue{text: alignComputed(x.written(v)), declared: true}
		default:
			out[name] = cascadedValue{text: x.computedText(name, v), declared: true}
		}
	}
	return out, inherited
}

// declaredValue is the value d gives the longhand name, as ctx.apply
// reads it, or the global keyword that stands in its place: unset for
// no declaration and for a value that cannot be read. It comes with the
// declaration it is of: d, or the one left under a d that rolls back.
func (x *readBack) declaredValue(name string, d *Declaration) (*Declaration, []Component, string) {
	if d == nil {
		return nil, nil, kwUnset
	}
	v, ok := x.valueOf(name, d)
	if !ok || len(items(v)) == 0 {
		return d, nil, kwUnset
	}
	v = items(v)
	if keyword := settledKeyword(v); keyword.RollsBack() {
		return x.declaredValue(name, x.LeftUnder(name, d, keyword))
	}
	if kw := globalKeyword(v); kw != "" {
		return d, nil, kw
	}
	if sourceOf(d).substituted() {
		if chk := checks[name]; chk != nil && chk(v) != nil {
			return d, nil, kwUnset
		}
	}
	return d, v, ""
}

// elementColour is the colour of the element whose style s is, in
// hexadecimal: what currentcolor computes to.
func elementColour(s *computed.Computed) string {
	write := colourOf(textColorOf)
	return write(s)
}

// clearBlack is transparent as a colour computes to.
const clearBlack = "#00000000"

// unsetColourText is text, the value of the longhand name on the element whose style s
// is, with an initial colour no declaration replaced as what it computes to there: a
// script reads a background no one set as rgba(0, 0, 0, 0).
func unsetColourText(name, text string, s *computed.Computed) string {
	if !colored[name] {
		return text
	}

	switch text {
	case kwTransparent:
		return clearBlack
	case kwCurrentColor, properties.Known["color"].Initial:
		return elementColour(s)
	}
	if server, found := strings.CutSuffix(text, " "+kwCurrentColor); found {
		return server + " " + elementColour(s) // fill: url(#id) currentcolor
	}

	return text
}

// currentColourOf is elementColour as a hash component.
func currentColourOf(s *computed.Computed) Component {
	written := elementColour(s)
	digits := strings.TrimPrefix(written, "#")
	return Component{Token: Token{Kind: Hash, Text: digits}}
}

// withCurrentColour is v with current, the element's colour, in place of
// each currentcolor among its components, and within a relative colour,
// at any depth, whose colour it then makes.
func withCurrentColour(v []Component, current Component) []Component {
	out := make([]Component, len(v))
	for i, c := range v {
		out[i] = c
		if isWord(c, kwCurrentColor) {
			out[i] = current
		}
		if c.Kind == Function && hasWord(c.Args, "from") {
			out[i].Args = withCurrentColourDeep(c.Args, current)
		}
	}
	return out
}

// withCurrentColourDeep is withCurrentColour into every function of v.
func withCurrentColourDeep(v []Component, current Component) []Component {
	out := withCurrentColour(v, current)
	for i, c := range out {
		if c.Kind == Function {
			out[i].Args = withCurrentColourDeep(c.Args, current)
		}
	}
	return out
}

// computedColours is v with each colour given as its computed value: one
// of sRGB's legacy syntax (a named colour, transparent, rgb(), hsl() or
// hwb()) in hexadecimal, one of another space (lab(), lch(), oklab(),
// oklch(), color()) written in it. A legacy colour with a channel left
// none, and a colour relative to another, stay as written. The colours
// in a gap rule's repeat() are computed alike.
func computedColours(v []Component) []Component {
	out := make([]Component, len(v))
	for i, c := range v {
		out[i] = c
		if isRepeat(c) {
			out[i].Args = computedColours(c.Args)
		}
		if hex, ok := legacyHex(c); ok {
			out[i] = hex
		}
		if written, ok := ownSpace(c); ok {
			out[i] = written
		}
		if mixed, ok := mixedColour(c); ok {
			out[i] = mixed
		}
		if hex, ok := contrastHex(c); ok {
			out[i] = hex
		}
		if made, ok := relativeColour(c); ok {
			out[i] = made
		}
	}
	return out
}

// mixedColour is a color-mix() as its colour computes: in color(srgb)
// when mixed in sRGB, hsl or hwb, else in the function of the space it is
// mixed in. A mix of currentcolor stays as written, as the element's
// colour is not known here.
func mixedColour(c Component) (Component, bool) {
	if c.Kind != Function || !strings.EqualFold(c.Text, "color-mix") {
		return Component{}, false
	}
	written := strings.ToLower(c.String())
	if strings.Contains(written, kwCurrentColor) {
		return Component{}, false
	}
	col, err := colourParser{}.read(c)
	if err != nil {
		return Component{}, false
	}
	if col.Space == values.HSL || col.Space == values.HWB {
		col = col.To(values.SRGB)
	}
	mixed := Component{Token: Token{Kind: Ident, Text: computedColourText(col)}}
	return mixed, true
}

// relativeColour is a relative colour (a function's from) as the colour
// it makes computes: one of rgb(), hsl() or hwb() as legacyComputed
// writes it, one of another function or of color() in it. A colour made
// from currentcolor stays as written, the element's colour not given.
func relativeColour(c Component) (Component, bool) {
	if c.Kind != Function || !hasWord(c.Args, "from") {
		return Component{}, false
	}
	written := strings.ToLower(c.String())
	if strings.Contains(written, kwCurrentColor) {
		return Component{}, false
	}
	col, err := colourParser{}.read(c)
	if err != nil {
		return Component{}, false
	}
	text := computedColourText(col)
	if legacyColorFunction(strings.ToLower(c.Text)) {
		text = legacyComputedText(col)
	}
	made := Component{Token: Token{Kind: Ident, Text: text}}
	return made, true
}

func ownSpace(c Component) (Component, bool) {
	if c.Kind != Function || !modernColorFunction(strings.ToLower(c.Text)) {
		return Component{}, false
	}
	if hasWord(c.Args, "from") {
		return Component{}, false
	}
	col, err := colourParser{}.read(c)
	if err != nil {
		return Component{}, false
	}
	written := Component{Token: Token{Kind: Ident, Text: computedColourText(col)}}
	return written, true
}

func legacyHex(c Component) (Component, bool) {
	switch {
	case c.Kind == Ident && !isNamedColour(c.Text):
		return Component{}, false
	case c.Kind == Function && !legacyColorFunction(strings.ToLower(c.Text)):
		return Component{}, false
	case c.Kind == Function && hasWord(c.Args, "none", "from"):
		return Component{}, false
	case c.Kind != Ident && c.Kind != Function:
		return Component{}, false
	}
	col, err := parseColor(c)
	if err != nil {
		return Component{}, false
	}
	hex := Component{Token: Token{Kind: Hash, Text: hexDigits(col)}}
	return hex, true
}

func isNamedColour(name string) bool {
	lower := strings.ToLower(name)
	if lower == "transparent" {
		return true
	}
	_, ok := values.NamedColour(lower)
	return ok
}

func hasWord(args []Component, words ...string) bool {
	for _, a := range args {
		if isWord(a, words...) {
			return true
		}
	}
	return false
}

// hexDigits is col in hexadecimal, its alpha only when it is not opaque.
func hexDigits(col Color) string {
	channel := func(v float64) int {
		clamped := math.Min(1, math.Max(0, v))
		return eightBit(clamped)
	}
	rgb := fmt.Sprintf("%02x%02x%02x", channel(col.R), channel(col.G), channel(col.B))
	if col.A >= 1 {
		return rgb
	}
	return rgb + fmt.Sprintf("%02x", channel(col.A))
}

// computedText is v, the value of the property name, as getComputedStyle
// writes it.
func (x *readBack) computedText(name string, v []Component) string {
	if name == computed.PropPositionArea {
		return areaText(v, true)
	}
	if name == computed.PropTemplateAreas {
		return areasSpecified(v)
	}
	if name == computed.PropTransitionProperty {
		return transitionNamesText(v)
	}
	if len(v) == 1 && v[0].Kind == Ident {
		if width, ok := keywordWidth(name, v[0].Text); ok {
			return width
		}
	}
	if name == kwContent {
		v = x.attrStrings(v)
	}
	if name == computed.PropColumnRuleWidth || name == computed.PropRowRuleWidth {
		return x.writtenWidths(name, v)
	}
	if len(v) == 1 {
		if text, ok := unspacedText(name, v[0]); ok {
			return text
		}
		if text, ok := x.mathValueText(name, v[0]); ok {
			return text
		}
		if text, ok := x.calcSizeComputed(v[0]); ok {
			return text
		}
	}
	return x.written(zeroAsLength(name, inItsCase(name, v)))
}

// attrStrings is content's value v with each attr() of a name alone,
// which content reads itself as it is generated, written as the string
// of the element's attribute, as Chrome's computed value has it.
func (x *readBack) attrStrings(v []Component) []Component {
	out := make([]Component, len(v))
	for i, c := range v {
		out[i] = c
		args := trim(c.Args)
		if c.Kind != Function || !strings.EqualFold(c.Text, "attr") || len(args) != 1 || args[0].Kind != Ident {
			continue
		}
		text, _ := x.Attribute(args[0].Text)
		out[i] = Component{Token: Token{Kind: String, Text: text}}
	}
	return out
}

// initialTextOn is initialText with the font-family of own, the initial style
// the Document gave itself, nil for none.
func initialTextOn(own *computed.Computed, name string) string {
	if name == computed.PropFontFamily && own != nil {
		return FontFamily(own.Font.Family)
	}

	return initialText(name)
}

// initialText is the longhand name's initial value as getComputedStyle
// writes it.
func initialText(name string) string {
	initial := properties.Known[name].Initial
	if initial == "0" && takesLength(name) {
		return zeroPx
	}
	if width, ok := keywordWidth(name, initial); ok {
		return width
	}
	switch name {
	case computed.PropFontSize, computed.PropFontWeight, computed.PropFontStretch:
		return movingText[name](computed.Initial())
	}

	return initial
}

// borderSides read each physical border width, top, right, bottom and
// left as border-width names them, as used: 0 where its style is none,
// as Chrome computes it.
//
//nolint:gochecknoglobals // lookup table
var borderSides = func() map[string]func(*computed.Computed) float32 {
	sides := []func(*computed.Computed) float32{
		func(c *computed.Computed) float32 { return c.Border.Top },
		func(c *computed.Computed) float32 { return c.Border.Right },
		func(c *computed.Computed) float32 { return c.Border.Bottom },
		func(c *computed.Computed) float32 { return c.Border.Left },
	}
	out := map[string]func(*computed.Computed) float32{}
	for i, name := range properties.Shorthands["border-width"] {
		out[name] = sides[i]
	}
	return out
}()

// widthKeywords are the lengths thin, medium and thick compute to.
//
//nolint:gochecknoglobals // lookup table
var widthKeywords = map[string]string{kwThin: "1px", kwMedium: "3px", kwThick: "5px"}

// ruleWidths are the line widths besides a border's.
//
//nolint:gochecknoglobals // lookup table
var ruleWidths = map[string]bool{computed.PropOutlineWidth: true, computed.PropColumnRuleWidth: true,
	computed.PropRowRuleWidth: true}

// keywordWidth is the length a width keyword word computes to for the
// line width longhand name, false for another word or longhand.
func keywordWidth(name, word string) (string, bool) {
	border := strings.HasPrefix(name, "border-") && strings.HasSuffix(name, "-width") &&
		name != computed.PropBorderImageWidth
	if !border && !ruleWidths[name] {
		return "", false
	}
	width, ok := widthKeywords[strings.ToLower(word)]
	return width, ok
}

// zeroAsLength is v with a bare 0 given as 0px where the longhand name
// takes a length, as a computed length is written.
func zeroAsLength(name string, v []Component) []Component {
	if len(v) != 1 || v[0].Kind != Number || v[0].Num != 0 || !takesLength(name) {
		return v
	}
	zero := Component{Token: Token{Kind: Dimension, Text: "0", Num: 0, Unit: "px"}}
	return []Component{zero}
}

// writtenWidths is written for the longhand name's list of widths, as a
// gap rule's: a keyword or a calculation of lengths in it is its px as
// well, never under 0, inside a repeat() too, as Chrome computes it.
func (x *readBack) writtenWidths(name string, v []Component) string {
	resolved := make([]Component, len(v))
	for i, c := range v {
		resolved[i] = x.resolvedWidth(name, c)
	}

	return x.written(resolved)
}

// stillWidth is a width at rest of px pixels, cut to a whole point, a point at
// least.
func stillWidth(px float64) Component {
	cut := computed.Snapped(1, float32(max(px, 0)), true)

	return Component{Token: Token{Kind: Dimension, Text: decimal(cut), Num: float64(cut), Unit: "px"}}
}

// resolvedWidth is c with a keyword, a length or a calculation of them worked
// out to its px, itself or in its repeat().
func (x *readBack) resolvedWidth(name string, c Component) Component {
	if c.Kind == Ident {
		if width, ok := keywordWidth(name, c.Text); ok {
			c.Text = width
		}
		return c
	}
	if c.Kind == Number && c.Num == 0 {
		return stillWidth(0)
	}
	if c.Kind == Function && strings.EqualFold(c.Text, kwRepeat) {
		c.Text = kwRepeat + "(" + x.writtenWidths(name, items(c.Args)) + ")"
		c.Kind = Ident
		return c
	}
	d, err := parseDim(c)
	if err != nil || d.Type() != typeLength || d.HasPercent() {
		return c
	}

	return stillWidth(d.Absolute(x.Units(&d)).Px)
}

// inItsCase is v, a value of the property name, with each word in the case it computes
// to: a keyword's lower one, a name's own.
func inItsCase(name string, v []Component) []Component {
	cased := slices.Clone(v)
	for i, c := range cased {
		if c.Kind == Ident {
			cased[i].Text = identCase(name, c.Text)
		}
	}

	return cased
}

// written is v as CSS, its lengths in px.
func (x *readBack) written(v []Component) string {
	var b strings.Builder
	for i, c := range v {
		if i > 0 && c.Kind != Comma {
			b.WriteByte(' ')
		}
		if c.Kind == Dimension {
			if d, err := parseDim(c); err == nil && !d.IsFlex() {
				b.WriteString(pixels(d.Absolute(x.Units(&d)).Px))
				continue
			}
		}
		b.WriteString(c.String())
	}
	return b.String()
}

// pixels writes a computed length in px as Chrome does, six significant
// digits.
func pixels(px float64) string {
	return heldText(px, "px")
}

// unspacedText is c, a letter-spacing or a word-spacing that adds nothing, as Chrome's
// computed value has it: normal between letters, 0px between words, whichever its author
// wrote; false for any other value.
func unspacedText(name string, c Component) (string, bool) {
	unset := isWord(c, kwNormal)
	nothing := (c.Kind == Number || c.Kind == Dimension) && c.Num == 0
	if !unset && !nothing {
		return "", false
	}

	switch name {
	case cssLetterSpacing:
		return kwNormal, true
	case cssWordSpacing:
		return zeroPx, true
	}

	return "", false
}
