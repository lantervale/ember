package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/conditions"
)

// Media is what @media rules are answered for.
type Media = conditions.Media

// mediaFeatures are the features ui answers for the medium, by name.
//
//nolint:gochecknoglobals,goconst // the media features' table
var mediaFeatures = map[string]*conditions.Feature{
	"width":                  conditions.Width,
	"height":                 conditions.Height,
	"device-width":           conditions.DeviceWidth,
	"device-height":          conditions.DeviceHeight,
	"aspect-ratio":           conditions.AspectRatio,
	"device-aspect-ratio":    conditions.DeviceAspectRatio,
	nameResolution:           conditions.Resolution,
	"color":                  conditions.ColorBits,
	"monochrome":             conditions.Monochrome,
	"grid":                   conditions.Grid,
	"orientation":            conditions.Orientation,
	"prefers-color-scheme":   conditions.ColorScheme,
	"prefers-reduced-motion": conditions.ReducedMotion,
	"prefers-contrast":       conditions.Contrast,
	"forced-colors":          conditions.ForcedColors,
	"hover":                  conditions.Hover,
	"any-hover":              conditions.AnyHover,
	"pointer":                conditions.Pointer,
	"any-pointer":            conditions.AnyPointer,
}

// mediaParser reads media queries, or container queries when container
// is set, telling warn of what makes one unknown or malformed. browser
// reads the vendors' features as a sheet read as a browser's does;
// inStyle is set inside style().
type mediaParser struct {
	browser   bool
	container bool
	inStyle   bool
	// inScrollState is set inside scroll-state().
	inScrollState bool
	// standardStyle is set once a style() query names a standard
	// property: Chrome holds no condition that has one, whatever its other
	// queries answer.
	standardStyle bool
	warn          func(pos Pos, format string, args ...any)
}

// rule is the at-rule the queries stand in, as warnings name it, and
// kind what its features are.
func (p *mediaParser) rule() string { return "@" + p.kind() }

func (p *mediaParser) kind() string {
	if p.container {
		return kwContainer
	}
	return atMedia
}

func (p *mediaParser) features() map[string]*conditions.Feature {
	if p.container {
		return containerFeatures
	}
	return mediaFeatures
}

// list reads an @media rule's prelude.
func (p *mediaParser) list(prelude []Component) *conditions.List {
	written := strings.TrimSpace(join(prelude))
	if len(trim(prelude)) == 0 {
		return conditions.NewList(written)
	}

	var queries []conditions.Query
	for _, part := range splitOn(prelude, func(c Component) bool { return c.Kind == Comma }) {
		q, ok := p.query(items(part))
		if !ok {
			pos := prelude[0].Pos
			if given := trim(part); len(given) > 0 {
				pos = given[0].Pos
			}
			p.warn(pos, "@media: %q is no media query, and never holds", strings.TrimSpace(join(part)))
			q = conditions.Malformed()
		}
		queries = append(queries, q)
	}

	return conditions.NewList(written, queries...)
}

func reservedMediaWord(c Component) bool { return isWord(c, "and", "or", "not", "only", "layer") }

func (p *mediaParser) query(toks []Component) (conditions.Query, bool) {
	var none conditions.Query
	if len(toks) == 0 {
		return none, false
	}
	typed := toks
	negated := false
	switch {
	case isWord(toks[0], "not") && len(toks) > 1 && toks[1].Kind == Ident:
		negated, typed = true, toks[1:]
	case isWord(toks[0], "only"):
		typed = toks[1:]
		if len(typed) == 0 || typed[0].Kind != Ident {
			return none, false
		}
	}
	if typed[0].Kind != Ident || isWord(typed[0], "not") {
		cond, ok := p.condition(toks, true)

		return conditions.NewQuery(cond), ok
	}
	if reservedMediaWord(typed[0]) {
		return none, false
	}

	var cond *conditions.Condition
	if len(typed) > 1 {
		if !isWord(typed[1], "and") || len(typed) == 2 {
			return none, false
		}
		var ok bool
		if cond, ok = p.condition(typed[2:], false); !ok {
			return none, false
		}
	}

	q := conditions.NewQuery(cond)
	if !isWord(typed[0], kwAll, "screen") {
		q = q.Elsewhere()
	}
	if negated {
		q = q.Not()
	}

	return q, true
}

// condition reads not (…), or (…) joined by and, or by or where orOK.
func (p *mediaParser) condition(toks []Component, orOK bool) (*conditions.Condition, bool) {
	if len(toks) == 0 {
		return nil, false
	}
	if isWord(toks[0], "not") {
		if len(toks) != 2 {
			return nil, false
		}
		kid, ok := p.inParens(toks[1])
		negated := conditions.Not(kid)

		return &negated, ok
	}

	first, ok := p.inParens(toks[0])
	if !ok {
		return nil, false
	}
	if len(toks) == 1 {
		return &first, true
	}

	joiner := kwAnd
	joined := conditions.All
	if orOK && isWord(toks[1], "or") {
		joiner = "or"
		joined = conditions.AnyOf
	}

	kids := []conditions.Condition{first}
	for i := 1; i < len(toks); i += 2 {
		if !isWord(toks[i], joiner) || i+1 >= len(toks) {
			return nil, false
		}
		kid, kidOK := p.inParens(toks[i+1])
		if !kidOK {
			return nil, false
		}
		kids = append(kids, kid)
	}
	c := joined(kids...)

	return &c, true
}

func (p *mediaParser) inParens(c Component) (conditions.Condition, bool) {
	switch {
	case c.Kind == Function && p.container && !p.inStyle && !p.inScrollState && strings.EqualFold(c.Text, fnStyle):
		return p.styleQuery(c), true
	case c.Kind == Function && p.container && !p.inStyle && !p.inScrollState &&
		strings.EqualFold(c.Text, kwScrollState):
		return p.scrollStateQuery(c), true
	case c.Kind == Function:
		p.warn(c.Pos, "%s: %s() is not supported; its query never holds", p.rule(), c.Text)
		return conditions.Unknown(), true
	case c.Kind != LParen:
		return conditions.Unknown(), false
	}
	inner := items(c.Args)
	nested := len(inner) > 0 && (inner[0].Kind == LParen ||
		inner[0].Kind == Function && !strings.EqualFold(inner[0].Text, fnCalc))
	if nested || len(inner) > 1 && isWord(inner[0], "not") {
		cond, ok := p.condition(inner, true)
		if !ok {
			return conditions.Unknown(), false
		}
		return *cond, true
	}
	if p.inStyle {
		return p.styleFeature(c, c.Args), true
	}
	if p.inScrollState {
		return p.scrollStateFeature(c, inner), true
	}
	return p.feature(c, inner), true
}

// feature reads (name), (name: value) or a range such as
// (400px <= width < 900px). What ui doesn't read is unknown.
func (p *mediaParser) feature(at Component, toks []Component) conditions.Condition {
	unknownFeature := conditions.Unknown()
	isCmp := func(c Component) bool {
		return c.Kind == Delim && strings.ContainsAny(c.Text, "<>=") && len(c.Text) == 1
	}
	var name string
	switch {
	case len(toks) == 1 && toks[0].Kind == Ident:
		name = strings.ToLower(toks[0].Text)
	case len(toks) >= 3 && toks[0].Kind == Ident && toks[1].Kind == Colon:
		name = strings.ToLower(toks[0].Text)
	case slices.ContainsFunc(toks, isCmp):
		return p.rangeFeature(at, toks, isCmp)
	default:
		p.warn(at.Pos, "%s: %s is no %s feature; its query never holds", p.rule(), at.String(), p.kind())
		return unknownFeature
	}
	plain, bare, known := p.vendorFeature(name)
	if !known {
		return unknownFeature
	}
	bound := conditions.Equal
	features := p.features()
	feature := features[plain]
	if rest, ok := strings.CutPrefix(plain, "min-"); ok && feature == nil {
		bound, feature = conditions.GreaterOrEqual, features[rest]
	} else if rest, ok = strings.CutPrefix(plain, "max-"); ok && feature == nil {
		bound, feature = conditions.LessOrEqual, features[rest]
	}
	if feature == nil || bound != conditions.Equal && (feature.Kind() == conditions.Word || len(toks) == 1) {
		p.warn(at.Pos, "%s: the %s feature is not supported; its query never holds", p.rule(), name)
		return unknownFeature
	}
	if len(toks) == 1 {
		return conditions.On(feature)
	}
	value := toks[2:]
	if feature.Kind() == conditions.Word {
		if len(value) != 1 || !isWord(value[0], feature.Words()...) {
			p.warn(value[0].Pos, "%s: %s takes %s; its query never holds", p.rule(), name,
				strings.Join(feature.Words(), ", "))
			return unknownFeature
		}

		return conditions.Is(feature, strings.ToLower(value[0].Text))
	}
	v, ok := p.valueOf(feature.Kind(), value, bare)
	if !ok {
		p.warn(value[0].Pos, "%s: %s can't take %s; its query never holds", p.rule(), name, join(value))
		return unknownFeature
	}

	return conditions.Within(feature, conditions.NewBound(bound, v))
}

// vendorFeature is the feature name stands for, bare when its value is a
// bare number of dppx. It is not known when a sheet read as a browser's
// names a vendor's feature Chrome doesn't answer, which is false without
// a word.
func (p *mediaParser) vendorFeature(name string) (string, bool, bool) {
	v, rest := vendorOf(name)
	if v == nil || !p.browser || p.container {
		return name, false, true
	}
	if as, read := v.feature(rest); as != "" {
		return as, true, true
	} else if read {
		return name, false, true
	}
	return "", false, false
}

// rangeFeature reads width > 400px, 400px < width and
// 400px < width <= 900px.
func (p *mediaParser) rangeFeature(at Component, toks []Component, isCmp func(Component) bool) conditions.Condition {
	unknownFeature := conditions.Unknown()
	var operands [][]Component
	var ops []conditions.Comparison
	start := 0
	for i := 0; i < len(toks); i++ {
		if !isCmp(toks[i]) {
			continue
		}
		operands = append(operands, toks[start:i])
		op := comparisons[toks[i].Text]
		if op != conditions.Equal && i+1 < len(toks) && toks[i+1].Kind == Delim && toks[i+1].Text == "=" {
			op = orEqual(op)
			i++
		}
		ops = append(ops, op)
		start = i + 1
	}
	operands = append(operands, toks[start:])
	named := slices.IndexFunc(operands, func(o []Component) bool { return len(o) == 1 && o[0].Kind == Ident })
	bad := named < 0 || len(ops) > 2 || len(ops) == 2 && (named != 1 || !sameWay(ops[0], ops[1]))
	if bad || len(ops) == 1 && named > 1 {
		p.warn(at.Pos, "%s: %s is no %s feature; its query never holds", p.rule(), at.String(), p.kind())
		return unknownFeature
	}
	name := strings.ToLower(operands[named][0].Text)
	feature := p.features()[name]
	if feature == nil || feature.Kind() == conditions.Word {
		p.warn(at.Pos, "%s: the %s feature is not supported in a range; its query never holds", p.rule(), name)
		return unknownFeature
	}
	var bounds []conditions.Bound
	for i, op := range ops {
		side := operands[i+1]
		if i < named {
			// The feature stands on the right: its comparison turns round.
			side = operands[i]
			op = turned(op)
		}
		v, ok := p.valueOf(feature.Kind(), side, false)
		if !ok {
			p.warn(at.Pos, "%s: %s can't take %s; its query never holds", p.rule(), name, join(side))
			return unknownFeature
		}
		bounds = append(bounds, conditions.NewBound(op, v))
	}

	return conditions.Within(feature, bounds...)
}

// comparisons are a range's operators, without the equality some add.
//
//nolint:gochecknoglobals // lookup table
var comparisons = map[string]conditions.Comparison{
	"=": conditions.Equal,
	"<": conditions.Less,
	">": conditions.Greater,
}

func orEqual(c conditions.Comparison) conditions.Comparison {
	if c == conditions.Less {
		return conditions.LessOrEqual
	}

	return conditions.GreaterOrEqual
}

func points(c conditions.Comparison) (bool, bool) {
	less := c == conditions.Less || c == conditions.LessOrEqual
	greater := c == conditions.Greater || c == conditions.GreaterOrEqual

	return less, greater
}

// sameWay reports whether both a and b say less, or both say greater.
func sameWay(a, b conditions.Comparison) bool {
	less, greater := points(a)
	alsoLess, alsoGreater := points(b)

	return less && alsoLess || greater && alsoGreater
}

// turned is c with its two sides exchanged.
func turned(c conditions.Comparison) conditions.Comparison {
	switch c {
	case conditions.Less:
		return conditions.Greater
	case conditions.LessOrEqual:
		return conditions.GreaterOrEqual
	case conditions.Greater:
		return conditions.Less
	case conditions.GreaterOrEqual:
		return conditions.LessOrEqual
	case conditions.Equal:
	}

	return c
}

//nolint:gochecknoglobals // lookup table
var resolutionUnits = map[string]float64{unitDppx: 1, "x": 1, "dpi": 1.0 / 96, "dpcm": 2.54 / 96}

// valueOf reads a feature's value: a container query's lengths are in
// any unit its container measures.
func (p *mediaParser) valueOf(kind conditions.Kind, v []Component, bare bool) (conditions.Value, bool) {
	if p.container && kind == conditions.Length {
		return containerLengthOf(v)
	}
	return mediaValueOf(kind, v, bare)
}

// mediaValueOf reads a feature's value; bare takes a resolution as a
// bare number of dppx.
func mediaValueOf(kind conditions.Kind, v []Component, bare bool) (conditions.Value, bool) {
	if len(v) == 0 {
		return conditions.Value{}, false
	}
	unit := strings.ToLower(v[0].Unit)
	switch kind {
	case conditions.Length:
		return mediaLengthOf(v)
	case conditions.Ratio:
		return mediaRatioValue(v)
	case conditions.Density:
		switch {
		case len(v) != 1:
		case bare && v[0].Kind == Number:
			return conditions.Number(v[0].Num), true
		case v[0].Kind == Dimension && resolutionUnits[unit] != 0:
			return conditions.Number(v[0].Num * resolutionUnits[unit]), true
		}
	case conditions.Integer:
		if len(v) == 1 && v[0].Kind == Number && v[0].Int {
			return conditions.Number(v[0].Num), true
		}
	case conditions.Word:
		// a word is no number
	}
	return conditions.Value{}, false
}

// mediaRatioValue reads a ratio: a number, over 1, or two around a slash.
func mediaRatioValue(v []Component) (conditions.Value, bool) {
	r := conditions.WrittenRatio{Under: Dim{Num: 1}}
	var ok bool
	if r.Over, ok = ratioSide(v[0]); !ok {
		return conditions.Value{}, false
	}

	switch {
	case len(v) == 1:
		return conditions.MeasuredRatio(r), true
	case len(v) != 3 || !isSlash(v[1]):
		return conditions.Value{}, false
	}
	r.Under, ok = ratioSide(v[2])

	return conditions.MeasuredRatio(r), ok
}

// ratioSide reads a number of a ratio, written out from 0 up, or as a
// math function.
func ratioSide(c Component) (Dim, bool) {
	if c.Kind == Number {
		return Dim{Num: c.Num}, c.Num >= 0
	}
	if c.Kind != Function {
		return Dim{}, false
	}
	d, err := parseDim(c)

	return d, err == nil && d.Type() == typeNumber && !d.HasPercent()
}

// mediaLengthOf reads a length feature's value: a zero, or a length in
// absolute units, em and rem of 16 pixels, the initial font's other
// units, and the viewport's, the small, large and dynamic viewports being
// the one, alone or in a calc(), min(), max() or clamp().
func mediaLengthOf(v []Component) (conditions.Value, bool) {
	switch {
	case len(v) != 1:
	case v[0].Kind == Number && v[0].Num == 0:
		return conditions.Value{}, true
	case v[0].Kind == Dimension || v[0].Kind == Function:
		d, err := parseDim(v[0])
		if err != nil || d.Type() != typeLength || d.HasPercent() {
			break
		}
		if d.RelMask() == 0 && !d.HasTerms() {
			return conditions.Number(d.Px + 16*(d.Em+d.Rem)), true
		}
		return conditions.MeasuredLength(d), true
	}
	return conditions.Value{}, false
}
