package css

import (
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/internal/values"
)

// sideNames are the longhands of the shorthands Chrome folds back from
// one to four values, top, right, bottom, left, or start and end, each
// logical one named as written.
//
//nolint:gochecknoglobals // a lookup table
var sideNames = func() map[string][]string {
	out := map[string][]string{}
	for _, name := range []string{computed.ShortMargin, computed.ShortPadding, kwInset} {
		out[name] = properties.Shorthands[name]
		for _, axis := range []string{"-block", "-inline"} {
			out[name+axis] = []string{name + axis + "-start", name + axis + "-end"}
		}
	}
	for _, name := range []string{computed.ShortBorderWidth, computed.ShortBorderStyle, computed.PropBorderColor} {
		out[name] = properties.Shorthands[name]
	}
	return out
}()

// SideShorthands are the shorthands a Declared list holds as longhands,
// each with its longhands in order.
func SideShorthands() map[string][]string { return sideNames }

// Declared is one property as a rule or a style attribute declares it,
// its value written as Chrome writes a declaration block's text: keywords
// in lower case, a length of 0 as 0px, a hex or functional colour as
// rgb(), commas and spaces as Chrome puts them. A shorthand of sides
// stands as its longhands, so that a block folds them back as Chrome
// does (decision 0224).
type Declared struct {
	Name, Value string
	Important   bool
	// Percent is set on a value that is one percentage, which a copy
	// writes as the element's computed value.
	Percent bool
}

// DeclaredOf folds list, declarations as the cascade orders them, the
// weakest first (Transitions.Declared), into the block Chrome's copy
// writes in a style attribute: each property once, where its first
// declaration puts it, with the value of the last; a shorthand of sides
// as its sides; a custom property left out.
func DeclaredOf(list []*Declaration) []Declared {
	var out []Declared
	for _, d := range list {
		out = declare(out, d)
	}

	return foldedShorthands(out)
}

// foldedShorthands is list with every complete set of a shorthand's longhands, at
// one importance, written as the shorthand where the first of them stood, as
// Chrome's serialisation of a declaration block folds them: a shorthand ui
// writes, the sides' ones apart, which the block of a copy folds itself.
func foldedShorthands(list []Declared) []Declared {
	for i := 0; i < len(list); i++ {
		for _, short := range shorthandsHolding()[list[i].Name] {
			cut := cutShorthandsWithin(list, short)
			value, held := foldedValue(cut, short, list[i].Important)
			if !held {
				continue
			}
			list = cut
			list[i] = Declared{
				Name:      short,
				Value:     value,
				Important: list[i].Important,
				Percent:   onePercentage(list, short, value),
			}
			list = withoutLonghands(list, short, i)

			break
		}
	}

	return list
}

// foldedValue is the shorthand short written from the longhands list holds, all
// of them at the importance, one set to initial standing for its initial value
// unless all are, which the shorthand is then; false where one is missing, at
// another importance or the shorthand cannot be written from them.
func foldedValue(list []Declared, short string, important bool) (string, bool) {
	long := properties.Shorthands[short]
	values := make([]string, len(long))
	for i, name := range long {
		at := indexDeclared(list, name)
		if at < 0 || list[at].Important != important {
			return "", false
		}
		values[i] = list[at].Value
	}
	if slices.Contains(values, kwInitial) && !allInitial(values) {
		for i, name := range long {
			if values[i] == kwInitial {
				values[i] = properties.Known[name].Initial
			}
		}
	}
	value := ShorthandOf(short, values)

	return value, value != ""
}

// onePercentage reports whether value, the shorthand short written from the
// longhands list holds, is the percentage each of them is.
func onePercentage(list []Declared, short, value string) bool {
	percentages := !slices.ContainsFunc(properties.Shorthands[short], func(name string) bool {
		return !list[indexDeclared(list, name)].Percent
	})

	return percentages && !strings.Contains(value, " ")
}

// withoutLonghands is list without the longhands of short, the entry at keep
// apart.
func withoutLonghands(list []Declared, short string, keep int) []Declared {
	out := make([]Declared, 0, len(list))
	for i, d := range list {
		if i != keep && slices.Contains(properties.Shorthands[short], d.Name) {
			continue
		}
		out = append(out, d)
	}

	return out
}

// allInitial reports whether every value is initial: the shorthand is, then.
func allInitial(values []string) bool {
	return !slices.ContainsFunc(values, func(v string) bool { return v != kwInitial })
}

func indexDeclared(list []Declared, name string) int {
	return slices.IndexFunc(list, func(d Declared) bool { return d.Name == name })
}

// shorthandsHolding are the shorthands a Declared list folds the longhand name
// into, the one of the most longhands first: those ui writes, the sides' apart,
// and the flow-relative ones, whose longhands here are physical sides that in
// vertical lines they do not name.
//
//nolint:gochecknoglobals // a lookup table built once from the shorthands' table
var shorthandsHolding = sync.OnceValue(func() map[string][]string {
	holding := map[string][]string{}
	for short, long := range properties.Shorthands {
		if _, sides := sideNames[short]; sides || properties.FlowShorthands[short] {
			continue
		}
		_, declared := declaredShorthandText[short]
		_, computed := shorthandText[short]
		if !declared && !computed {
			continue
		}
		for _, name := range long {
			holding[name] = append(holding[name], short)
		}
	}
	for _, shorts := range holding {
		slices.SortFunc(shorts, func(a, b string) int {
			if n := len(properties.Shorthands[b]) - len(properties.Shorthands[a]); n != 0 {
				return n
			}

			return strings.Compare(a, b)
		})
	}

	return holding
})

// declare sets the longhands of d in list, in place where list has one,
// else after it; a shorthand takes out the longhands of its own that list holds,
// which it sets whole, and stands where the first of them stood. A shorthand list
// holds whole that covers what d sets is cut into its longhands first, as
// Chrome's block holds it (cutShorthandHolding).
func declare(list []Declared, d *Declaration) []Declared {
	if strings.HasPrefix(d.Name(), "--") {
		return list
	}
	if d.Name() == properties.All {
		list = withoutSetByAll(list, d.Important())
	}
	at := -1
	if long, whole := wholeShorthand(d.WrittenName()); whole {
		for _, longhand := range long {
			list = cutShorthandHolding(list, longhand)
		}
		at = firstOf(list, long)
		list = slices.DeleteFunc(list, func(p Declared) bool { return slices.Contains(long, p.Name) })
	}
	for _, p := range declaredSides(d) {
		p.Important = d.Important()
		list = cutShorthandHolding(list, p.Name)
		i := indexDeclared(list, p.Name)
		switch {
		case i >= 0:
			list[i] = p
		case at >= 0:
			list = slices.Insert(list, at, p)
			at++
		default:
			list = append(list, p)
		}
	}

	return list
}

// withoutSetByAll is list without what an all of that importance sets again.
func withoutSetByAll(list []Declared, important bool) []Declared {
	return slices.DeleteFunc(list, func(d Declared) bool {
		return properties.SetByAll(d.Name) && (important || !d.Important)
	})
}

// cutShorthandHolding is a copy of list with a shorthand it holds whole that
// covers the longhand name cut into its longhands, where it stood and at its
// importance, as Chrome's block holds a shorthand: the longhand then replaces one
// of them, and the fold writes the shorthand back from the rest; list itself
// where it holds no such shorthand. One whose value reads a variable stays whole,
// as it cannot be cut.
func cutShorthandHolding(list []Declared, name string) []Declared {
	for _, short := range shorthandsHolding()[name] {
		at := indexDeclared(list, short)
		if at < 0 {
			continue
		}
		value := componentsOf(list[at].Value)
		if hasVar(value) {
			continue
		}
		shares, ok := sharesWritten(short, value)
		if !ok {
			continue
		}
		long := properties.Shorthands[short]
		cut := make([]Declared, len(long))
		for i, longhand := range long {
			cut[i] = declared(longhand, shares[longhand])
			cut[i].Important = list[at].Important
		}
		copied := slices.Clone(list)

		return slices.Replace(copied, at, at+1, cut...)
	}

	return list
}

// sharesWritten is the value v of the shorthand short split between its
// longhands as written: a position by its halves, as Chrome keeps their words;
// another shorthand by expand, which gives a longhand left out its initial value.
func sharesWritten(short string, v []Component) (map[string][]Component, bool) {
	if short == computed.ShortBackgroundPosition {
		return positionShares(v)
	}
	shares, err := expand(short, items(v))
	if err != nil {
		return nil, false
	}
	for name, share := range shares {
		shares[name] = withSpaces(share)
	}

	return shares, true
}

// positionShares is the value v of background-position split between
// background-position-x and -y as written: each layer by its halves, the
// layers joined again by commas, a keyword of the cascade given to both; false
// where a layer is not a position of one to four words.
func positionShares(v []Component) (map[string][]Component, bool) {
	if keyword := globalKeyword(v); keyword != "" {
		return map[string][]Component{
			computed.PropBackgroundPositionX: {word(keyword)},
			computed.PropBackgroundPositionY: {word(keyword)},
		}, true
	}
	var xs, ys []Component
	layers := splitOn(v, func(c Component) bool { return c.Kind == Comma })
	for i, layer := range layers {
		x, y := positionHalves(topLevel(layer))
		if x == nil || y == nil {
			return nil, false
		}
		if i > 0 {
			xs = append(xs, Component{Token: Token{Kind: Comma, Text: ","}})
			ys = append(ys, Component{Token: Token{Kind: Comma, Text: ","}})
		}
		xs = append(xs, x...)
		ys = append(ys, y...)
	}

	return map[string][]Component{
		computed.PropBackgroundPositionX: xs,
		computed.PropBackgroundPositionY: ys,
	}, true
}

// positionHalves splits the words of a position, one to four, into its
// horizontal and vertical halves as Chrome writes background-position-x and -y:
// a keyword with the offset after it stays with it, center fills the half a
// word alone leaves, and a vertical word before a horizontal one is put second.
func positionHalves(words [][]Component) ([]Component, []Component) {
	center := []Component{word(kwCenter)}
	var halves [][]Component
	for i := 0; i < len(words); i++ {
		half := words[i]
		if i+1 < len(words) && isPositionWord(words[i]) && !isPositionWord(words[i+1]) && len(words) > 2 {
			half = append(slices.Clone(words[i]), Component{Token: Token{Kind: Whitespace, Text: " "}})
			half = append(half, words[i+1]...)
			i++
		}
		halves = append(halves, half)
	}
	switch len(halves) {
	case 1:
		if isWord(halves[0][0], kwTop, kwBottom) {
			return center, halves[0]
		}

		return halves[0], center
	case 2:
		if isWord(halves[0][0], kwTop, kwBottom) || isWord(halves[1][0], kwLeft, kwRight) {
			return halves[1], halves[0]
		}

		return halves[0], halves[1]
	}

	return nil, nil
}

// isPositionWord reports whether c is a keyword of a position.
func isPositionWord(c []Component) bool {
	return len(c) == 1 && isWord(c[0], kwLeft, kwRight, kwTop, kwBottom, kwCenter)
}

// cutShorthandsWithin is a copy of list with each shorthand it holds whole that
// stands for longhands of the wider shorthand short cut into them, so that short
// folds from its longhands alone: background-position within background; list
// itself where it holds none.
func cutShorthandsWithin(list []Declared, short string) []Declared {
	for _, longhand := range properties.Shorthands[short] {
		if indexDeclared(list, longhand) >= 0 {
			continue
		}
		list = cutShorthandHolding(list, longhand)
	}

	return list
}

// wholeShorthand is the longhands of name where it is a shorthand that sets
// them all at once, the sides' ones apart: those are cut into their sides,
// which replace each other one by one.
func wholeShorthand(name string) ([]string, bool) {
	if _, sides := sideNames[name]; sides {
		return nil, false
	}
	long, short := properties.Shorthands[name]

	return long, short
}

// firstOf is the place in list of the first of names, -1 with none.
func firstOf(list []Declared, names []string) int {
	return slices.IndexFunc(list, func(d Declared) bool { return slices.Contains(names, d.Name) })
}

// declaredSides is d as Declared longhands: a shorthand of sides cut into its
// sides, anything else whole.
func declaredSides(d *Declaration) []Declared {
	name, value := d.WrittenName(), writtenValue(d)
	values := topLevel(value)
	long, ok := sideNames[name]
	if !ok || hasVar(value) || len(values) == 0 || len(values) > len(long) {
		return []Declared{declared(name, value)}
	}
	pick := func(i int) []Component {
		switch {
		case i < len(values):
			return values[i]
		case len(long) == 2 || i == 2:
			return values[0]
		case i == 3 && len(values) > 1:
			return values[1]
		}
		return values[0]
	}
	out := make([]Declared, len(long))
	for i, name := range long {
		out[i] = declared(name, pick(i))
	}
	return out
}

// topLevel splits a value at its top-level white space.
func topLevel(v []Component) [][]Component {
	var out [][]Component
	var cur []Component
	for _, c := range v {
		if c.Kind == Whitespace {
			if cur != nil {
				out = append(out, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, c)
	}
	if cur != nil {
		out = append(out, cur)
	}
	return out
}

func declared(name string, v []Component) Declared {
	v = trimSpace(v)
	return Declared{Name: name, Value: specified(name, v), Percent: len(v) == 1 && v[0].Kind == Percentage}
}

func trimSpace(v []Component) []Component {
	for len(v) > 0 && v[0].Kind == Whitespace {
		v = v[1:]
	}
	for len(v) > 0 && v[len(v)-1].Kind == Whitespace {
		v = v[:len(v)-1]
	}
	return v
}

// specified writes v, the value of the property name, as Chrome
// serialises a specified value.
func specified(name string, v []Component) string {
	if len(v) == 1 && v[0].Kind == Ident && cssWide(v[0].Text) {
		return strings.ToLower(v[0].Text)
	}
	if form, ok := specifiedForms[name]; ok {
		return form(v)
	}
	if name == computed.PropPositionArea {
		return areaText(v, false)
	}
	if name == computed.PropContain {
		return specifiedContain(v)
	}
	if name == computed.PropClipMargin {
		return specifiedClipMargin(v)
	}
	return specifiedText(name, v)
}

// specifiedText writes v word by word, a space between two and a comma
// followed by one, each component as Chrome serialises it.
func specifiedText(name string, v []Component) string {
	var b strings.Builder
	space := false
	for _, c := range v {
		if c.Kind == Whitespace {
			space = true
			continue
		}
		if c.Kind == Comma {
			b.WriteString(", ")
			space = false
			continue
		}
		if space && b.Len() > 0 && !strings.HasSuffix(b.String(), " ") {
			b.WriteByte(' ')
		}
		space = false
		b.WriteString(specifiedComponent(name, c))
	}
	return b.String()
}

func specifiedComponent(name string, c Component) string {
	switch c.Kind {
	case Ident:
		return selectors.Identifier(identCase(name, c.Text))
	case URL:
		// as Chrome serialises a specified url(): its address in quotes
		return "url(" + cssQuoted(c.Text) + ")"
	case Hash:
		if col, err := values.ParseHex(c.Text); err == nil {
			return rgbText(col)
		}
	case Number:
		return numberSpecified(name, c.Num)
	case Percentage:
		return specifiedNumber(c.Num) + "%"
	case Dimension:
		return specifiedNumber(c.Num) + strings.ToLower(c.Unit)
	case String:
		return c.String()
	case Function:
		if isFn(c, fnRandom) {
			return randomSpecified(name, c)
		}
		if written, ok := specifiedMath(c); ok {
			return written
		}
		if written, ok := calcSizeWritten(c); ok {
			return written
		}
		if written, ok := specifiedRelative(name, c); ok {
			return written
		}
		fn := strings.ToLower(c.Text)
		if legacyColorFunction(fn) && !fromCurrentColor(c) {
			if written, ok := specifiedDeferred(c); ok {
				return written
			}
			if written, ok := specifiedLegacy(c); ok {
				return written
			}
		}
		if written, ok := specifiedColourText(c); ok {
			return written
		}
		if written, ok := ownSpace(c); ok {
			return written.Text
		}
		if fn == fnURL {
			return urlSpecified(name, c)
		}
		if written, ok := specifiedPicture(name, c); ok {
			return written
		}
		return fn + "(" + specified(name, argsOrdered(fn, c.Args)) + ")"
	case EOF, AtKeyword, BadString, BadURL, Delim, Whitespace, CDO, CDC, Colon, Semicolon, Comma, LBracket,
		RBracket, LParen, RParen, LBrace, RBrace:
		// as written
	}
	return c.String()
}

// argsOrdered is args, those of the function fn, in the order Chrome serialises them.
func argsOrdered(fn string, args []Component) []Component {
	switch fn {
	case fnDropShadow:
		if !hasVar(args) {
			return shadowOrdered(args)
		}
	case fnAnchor, fnAnchorSize:
		return nameFirst(args)
	case fnColorMix:
		return mixArgsWritten(args)
	case fnColorLayers:
		return withoutNormalMode(args)
	}

	return args
}

// specifiedPicture is c, image(), image-set() or filter(), as its specified value writes it: false
// where c is none of them, or holds what waits for the element.
func specifiedPicture(name string, c Component) (string, bool) {
	if isImageSet(c) {
		return specifiedImageSet(name, c), true
	}
	if isFn(c, fnImage) {
		return specifiedImageFunction(c)
	}
	if isFilterImage(c) {
		return specifiedFilterImage(name, c), true
	}

	return "", false
}

// identCase is the identifier text of the property name in the case its
// specified value writes it: a name's as given, a predefined counter
// style's in lower case, any other in lower case.
func identCase(name, text string) string {
	switch {
	case keepsCase(name), strings.HasPrefix(text, "--"):
		return text
	case strings.EqualFold(text, kwNaN):
		return kwNaN
	case name == computed.PropListStyleType:
		return styleName(text)
	}
	return strings.ToLower(text)
}

// fromCurrentColor reports a relative colour made from currentcolor,
// which is known only once computed: its specified value stays as
// written.
func fromCurrentColor(c Component) bool {
	args := items(c.Args)
	for i, a := range args {
		if isWord(a, "from") && i+1 < len(args) && isWord(args[i+1], kwCurrentColor) {
			return true
		}
	}
	return false
}

// kwNaN is the one math constant a specified value writes in its own case.
const kwNaN = "NaN"

// numberSpecified writes v, a number given to the property name, as Chrome does:
// whole where the property takes an integer.
func numberSpecified(name string, v float64) string {
	switch {
	case v == 0 && takesLength(name):
		return zeroPx
	case wholeNumbered[name]:
		return exactNumber(v)
	}

	return specifiedNumber(v)
}

// specifiedNumber writes v as Chrome does, at most six significant digits.
func specifiedNumber(v float64) string {
	return strconv.FormatFloat(v, 'g', 6, 64)
}

// keepsCase reports a property whose identifiers are names, written as
// given.
func keepsCase(name string) bool {
	if name == computed.PropFontFamily || name == computed.ShortFont || strings.HasSuffix(name, "-name") ||
		strings.HasSuffix(name, "-anchor") {
		return true
	}
	for _, p := range []string{"animation", "counter-", "container", "grid-", propWillChange} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// takesLength reports a property a bare 0 is a length of: not an image's
// border width, where a number is that many border widths.
func takesLength(name string) bool {
	if strings.HasSuffix(name, "-style") || strings.HasSuffix(name, "-color") || strings.HasPrefix(name, "line-") {
		return false
	}
	if name == computed.PropBorderImageWidth || name == "mask-border-width" {
		return false
	}
	if strings.Contains(name, "rule-inset") {
		return true
	}
	for _, end := range []string{computed.PropWidth, computed.PropHeight, "-radius", "-offset", "spacing", "gap",
		"-thickness",
		"-indent", "-basis"} {
		if strings.HasSuffix(name, end) {
			return true
		}
	}
	for _, p := range []string{computed.ShortMargin, computed.ShortPadding, kwInset, kwTop, kwRight, kwBottom, kwLeft,
		computed.PropFontSize,
		"vertical-"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// familyList writes a font-family value as Chrome serialises it: its
// names one by one, each quoted only where it is not one identifier.
func familyList(v []Component) string {
	parts := splitOn(v, func(c Component) bool { return c.Kind == Comma })
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		names = append(names, listedFamily(part))
	}

	return strings.Join(names, ", ")
}

// listedFamily writes one family of a font-family list as Chrome does:
// a name of one identifier as it is, any other quoted.
func listedFamily(part []Component) string {
	var words []string
	for _, c := range part {
		switch c.Kind {
		case String:
			return quotedFamily(c.Text)
		case Ident:
			words = append(words, c.Text)
		case EOF, AtKeyword, Hash, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace, CDO, CDC,
			Colon, Semicolon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace, Function:
			// between the words
		}
	}
	if len(words) == 1 {
		return words[0]
	}

	return Token{Kind: String, Text: strings.Join(words, " ")}.String()
}

// quotedFamily is a quoted family name as Chrome writes it: bare when it
// is one identifier that reads back as a name, not a generic family nor
// a CSS-wide keyword.
func quotedFamily(name string) string {
	if isIdentifier(name) && !genericFamily(name) && !cssWide(name) {
		return name
	}

	return Token{Kind: String, Text: name}.String()
}

// genericFamily reports a generic font family's keyword.
func genericFamily(s string) bool {
	return computed.GenericFamily(s)
}

// FontFamily writes a list of font families as Chrome serialises one:
// the generic families and a name that is one identifier as they are, a
// generic keyword that was quoted and any other name quoted.
func FontFamily(names []string) string {
	out := make([]string, len(names))
	for i, entry := range names {
		name, quoted := computed.FamilyName(entry)
		out[i] = name
		if quoted || !isIdentifier(name) {
			out[i] = Token{Kind: String, Text: name}.String()
		}
	}
	return strings.Join(out, ", ")
}

// isIdentifier reports s one CSS identifier.
func isIdentifier(s string) bool {
	toks := Tokenize(s)
	return len(toks) == 2 && toks[0].Kind == Ident && toks[0].Text == s
}

// legacyColorFunction reports a colour function Chrome writes back as
// rgb().
func legacyColorFunction(fn string) bool {
	return strings.HasPrefix(fn, "rgb") || strings.HasPrefix(fn, "hsl") || strings.HasPrefix(fn, "hw")
}

// modernColorFunction reports a colour function written back in its own
// space.
func modernColorFunction(fn string) bool {
	switch fn {
	case fnColor, fnLab, fnLCH, fnOklab, fnOklch:
		return true
	}
	return false
}

//nolint:gochecknoglobals // a fixed table
var stringEscapes = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\a `)

// cssString is s as a CSS string.
func cssString(s string) string {
	return `"` + stringEscapes.Replace(s) + `"`
}

// OwnText is what an element alone declares as the text of one style attribute:
// the typed declarations written before its attribute's text, that text, then
// the typed ones written after it. A typed value with no text is left out.
func OwnText(before []*Declaration, attribute string, after []*Declaration) string {
	blocks := declarationsWritten(before)

	attribute = strings.TrimSuffix(strings.TrimSpace(attribute), ";")
	if attribute != "" {
		blocks = append(blocks, attribute)
	}
	blocks = append(blocks, declarationsWritten(after)...)

	return strings.Join(blocks, "; ")
}

func declarationsWritten(list []*Declaration) []string {
	var texts []string
	for _, d := range list {
		text, err := declarationWritten(d)
		if err == nil {
			texts = append(texts, text)
		}
	}

	return texts
}
