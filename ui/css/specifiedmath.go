package css

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// A math function's specified value is serialized as CSS Values 4
// simplifies and serializes a calculation tree, as Chrome does: its
// absolute units in their canonical one, its numbers worked out, the
// values of one unit summed, a function of known arguments worked out,
// and a sum's or a product's children sorted.

// calcKind is the kind of a node of a calculation tree.
type calcKind uint8

// The math functions named here besides mathOps'.
const (
	fnClamp = "clamp"
	fnRound = "round"
	// unitDppx is a resolution's canonical unit.
	unitDppx = "dppx"
)

const (
	calcLeaf calcKind = iota
	calcSumNode
	calcProductNode
	calcNegate
	calcInvert
	calcFunction
	// calcChannel is a relative colour's channel named in its math, its
	// name in name: a number not known until the colour computes.
	calcChannel
)

// calcNode is a node of a calculation tree: a numeric value (num in
// unit, "" for a number, "%" for a percentage), a sum, a product, a
// negation, an inversion, or a math function of its kids.
type calcNode struct {
	kind     calcKind
	num      float64
	unit     string
	name     string
	strategy string
	kids     []*calcNode
	// none is clamp()'s bound written none.
	none bool
}

// canonicalUnit is the unit a specified calculation writes unit in, and
// what one unit is in it: an absolute length in px, an angle in deg, a
// time in s, a frequency in hz, a resolution in dppx.
func canonicalUnit(unit string) (string, float64) {
	if px, ok := absoluteUnits[unit]; ok {
		return "px", px
	}
	if deg, ok := angleUnits[unit]; ok {
		return unitDeg, deg
	}
	if dppx, ok := resolutionUnits[unit]; ok {
		return unitDppx, dppx
	}
	switch unit {
	case "ms":
		return "s", 0.001
	case "khz":
		return "hz", 1000
	}

	return unit, 1
}

// specifiedMath writes c, a math function, as its specified value
// serializes; false where c is none, or holds what this does not
// simplify (var(), anchor(), random() and other functions, keywords).
func specifiedMath(c Component) (string, bool) {
	if c.Kind != Function {
		return "", false
	}
	return mathScope{}.specified(c)
}

// mathScope is what a calculation may name besides numbers and
// constants: a relative colour's channels.
type mathScope struct {
	channels map[string]bool
}

// specified is specifiedMath with the scope's channels read as numbers.
func (s mathScope) specified(c Component) (string, bool) {
	if c.Kind != Function {
		return "", false
	}
	root, ok := s.nodeOf(c)
	if !ok {
		return "", false
	}
	root = simplifyCalc(root)
	switch root.kind {
	case calcLeaf:
		return "calc(" + leafText(root) + ")", true
	case calcFunction:
		if minOrMax(root) || root.name == fnClamp || !strings.EqualFold(c.Text, fnCalc) {
			return calcText(root, true), true // Chrome keeps calc() round the others
		}
	case calcSumNode, calcProductNode, calcNegate, calcInvert, calcChannel:
	}

	return "calc(" + calcText(root, true) + ")", true
}

// nodeOf reads a math function as a node: calc()'s is its
// calculation, any other's a function node of its arguments.
func (s mathScope) nodeOf(c Component) (*calcNode, bool) {
	fn := strings.ToLower(c.Text)
	if fn == fnCalc {
		return s.sumOf(c.Args)
	}
	if _, known := mathOps[fn]; !known && fn != fnClamp && fn != fnRound {
		return nil, false
	}
	n := &calcNode{kind: calcFunction, name: fn}
	for i, arg := range splitOn(c.Args, func(c Component) bool { return c.Kind == Comma }) {
		arg = trim(arg)
		if fn == fnRound && i == 0 && len(arg) == 1 && arg[0].Kind == Ident {
			if s := strings.ToLower(arg[0].Text); isStrategy(s) {
				n.strategy = s
				continue
			}
		}
		if fn == fnClamp && i != 1 && len(arg) == 1 && isWord(arg[0], kwNone) {
			n.kids = append(n.kids, &calcNode{none: true})
			continue
		}
		kid, ok := s.sumOf(arg)
		if !ok {
			return nil, false
		}
		n.kids = append(n.kids, kid)
	}
	if len(n.kids) == 0 {
		return nil, false
	}

	return n, true
}

// sumOf reads a calculation: products added or subtracted.
func (s mathScope) sumOf(cs []Component) (*calcNode, bool) {
	p := calcReader{cs: trim(cs), scope: s}
	n, ok := p.sum()
	if !ok || p.i < len(p.cs) {
		return nil, false
	}

	return n, true
}

// calcReader reads a calculation from its components.
type calcReader struct {
	cs    []Component
	i     int
	scope mathScope
}

func (p *calcReader) space() {
	for p.i < len(p.cs) && p.cs[p.i].Kind == Whitespace {
		p.i++
	}
}

// delim is the next delimiter after any space, among ops, "" where
// there is none, the reader left before the space.
func (p *calcReader) delim(ops string) string {
	start := p.i
	p.space()
	if p.i < len(p.cs) && p.cs[p.i].Kind == Delim && strings.Contains(ops, p.cs[p.i].Text) {
		op := p.cs[p.i].Text
		p.i++
		p.space()

		return op
	}
	p.i = start

	return ""
}

func (p *calcReader) sum() (*calcNode, bool) {
	first, ok := p.product()
	if !ok {
		return nil, false
	}
	kids := []*calcNode{first}
	for {
		op := p.delim("+-")
		if op == "" {
			break
		}
		kid, read := p.product()
		if !read {
			return nil, false
		}
		if op == "-" {
			kid = &calcNode{kind: calcNegate, kids: []*calcNode{kid}}
		}
		kids = append(kids, kid)
	}
	if len(kids) == 1 {
		return first, true
	}

	return &calcNode{kind: calcSumNode, kids: kids}, true
}

func (p *calcReader) product() (*calcNode, bool) {
	first, ok := p.value()
	if !ok {
		return nil, false
	}
	kids := []*calcNode{first}
	for {
		op := p.delim("*/")
		if op == "" {
			break
		}
		kid, read := p.value()
		if !read {
			return nil, false
		}
		if op == "/" {
			kid = &calcNode{kind: calcInvert, kids: []*calcNode{kid}}
		}
		kids = append(kids, kid)
	}
	if len(kids) == 1 {
		return first, true
	}

	return &calcNode{kind: calcProductNode, kids: kids}, true
}

func (p *calcReader) value() (*calcNode, bool) {
	if p.i >= len(p.cs) {
		return nil, false
	}
	c := p.cs[p.i]
	p.i++
	switch c.Kind {
	case LParen:
		return p.scope.sumOf(c.Args)
	case Function:
		return p.scope.nodeOf(c)
	case Ident:
		name := strings.ToLower(c.Text)
		if p.scope.channels[name] {
			return &calcNode{kind: calcChannel, name: name}, true
		}
		if v, ok := mathConstants[name]; ok {
			return &calcNode{num: v}, true
		}
	case Number:
		return &calcNode{num: c.Num}, true
	case Percentage:
		return &calcNode{num: c.Num, unit: "%"}, true
	case Dimension:
		unit := strings.ToLower(c.Unit)
		if unit == "fr" {
			return nil, false
		}
		to, by := canonicalUnit(unit)

		return &calcNode{num: c.Num * by, unit: to}, true
	case EOF, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Whitespace, CDO, CDC, Colon, Semicolon,
		Comma, LBracket, RBracket, RParen, LBrace, RBrace:
	}

	return nil, false
}

// simplifyCalc simplifies a calculation tree as CSS Values 4 does.
func simplifyCalc(n *calcNode) *calcNode {
	if n.kind == calcLeaf || n.kind == calcChannel {
		return n
	}
	for i, k := range n.kids {
		n.kids[i] = simplifyCalc(k)
	}
	switch n.kind {
	case calcFunction:
		if minOrMax(n) && len(n.kids) == 1 {
			return n.kids[0] // the least or the most of one value is it
		}
		if v, ok := workedOut(n); ok {
			return v
		}
	case calcNegate:
		switch k := n.kids[0]; k.kind {
		case calcLeaf:
			return &calcNode{num: -k.num, unit: k.unit}
		case calcNegate:
			return k.kids[0]
		case calcSumNode, calcProductNode, calcInvert, calcFunction, calcChannel:
		}
	case calcInvert:
		switch k := n.kids[0]; {
		case k.kind == calcLeaf && k.unit == "":
			return &calcNode{num: 1 / k.num}
		case k.kind == calcInvert:
			return k.kids[0]
		}
	case calcSumNode:
		return simplifySum(n)
	case calcProductNode:
		return simplifyProduct(n)
	case calcLeaf, calcChannel:
	}

	return n
}

// flattened are n's kids with those of its kids of its own kind in
// their place.
func flattened(n *calcNode) []*calcNode {
	var kids []*calcNode
	for _, k := range n.kids {
		if k.kind == n.kind {
			kids = append(kids, k.kids...)
			continue
		}
		kids = append(kids, k)
	}

	return kids
}

// simplifySum sums the values of one unit together.
func simplifySum(n *calcNode) *calcNode {
	var kids []*calcNode
	for _, k := range flattened(n) {
		if k.kind == calcLeaf {
			if i := slices.IndexFunc(kids, func(o *calcNode) bool {
				return o.kind == calcLeaf && o.unit == k.unit
			}); i >= 0 {
				kids[i] = &calcNode{num: kids[i].num + k.num, unit: k.unit}
				continue
			}
		}
		kids = append(kids, k)
	}
	if len(kids) == 1 {
		return kids[0]
	}

	return &calcNode{kind: calcSumNode, kids: kids}
}

// simplifyProduct multiplies the numbers together, a sum of values by
// a number, and the values together where they make one unit.
func simplifyProduct(n *calcNode) *calcNode {
	var kids []*calcNode
	numbers := -1
	for _, k := range flattened(n) {
		if k.kind == calcLeaf && k.unit == "" {
			if numbers >= 0 {
				kids[numbers] = &calcNode{num: kids[numbers].num * k.num}
				continue
			}
			numbers = len(kids)
		}
		kids = append(kids, k)
	}
	if len(kids) == 1 {
		return kids[0]
	}
	if len(kids) == 2 && numbers >= 0 {
		if sum := kids[1-numbers]; sum.kind == calcSumNode && allLeaves(sum.kids) {
			out := &calcNode{kind: calcSumNode}
			for _, k := range sum.kids {
				out.kids = append(out.kids, &calcNode{num: k.num * kids[numbers].num, unit: k.unit})
			}

			return out
		}
	}
	if v, ok := multiplied(kids); ok {
		return v
	}

	return &calcNode{kind: calcProductNode, kids: kids}
}

func allLeaves(kids []*calcNode) bool {
	for _, k := range kids {
		if k.kind != calcLeaf {
			return false
		}
	}

	return true
}

// multiplied is the product of values and inverted numbers, when its
// units leave one unit or none.
func multiplied(kids []*calcNode) (*calcNode, bool) {
	powers := map[string]int{}
	v := 1.0
	for _, k := range kids {
		switch {
		case k.kind == calcLeaf:
			v *= k.num
			if k.unit != "" {
				powers[k.unit]++
			}
		case k.kind == calcInvert && k.kids[0].kind == calcLeaf:
			v /= k.kids[0].num
			if u := k.kids[0].unit; u != "" {
				powers[u]--
			}
		default:
			return nil, false
		}
	}
	unit := ""
	for u, p := range powers {
		switch {
		case p == 0:
		case p == 1 && unit == "":
			unit = u
		default:
			return nil, false
		}
	}

	return &calcNode{num: v, unit: unit}, true
}

// workedOut is a math function of values all in one unit worked out.
func workedOut(n *calcNode) (*calcNode, bool) {
	unit, seen := "", false
	args := make([]float64, len(n.kids))
	for i, k := range n.kids {
		switch {
		case k.none && i == 0:
			args[i] = math.Inf(-1)
			continue
		case k.none:
			args[i] = math.Inf(1)
			continue
		case k.kind != calcLeaf || seen && k.unit != unit:
			return nil, false
		}
		unit, seen = k.unit, true
		args[i] = k.num
	}
	if unit == "%" {
		return nil, false // a function of percentages waits for what they are of
	}
	if v, ok := trigonometry(n.name, unit, args); ok {
		return v, true
	}
	switch n.name {
	case fnClamp:
		if len(args) != 3 {
			return nil, false
		}

		return &calcNode{num: max(args[0], min(args[1], args[2])), unit: unit}, true
	case fnRound:
		op, ok := roundings[n.strategy]
		if !ok {
			op = computed.CalcRoundNearest
		}

		return &calcNode{num: op.Apply(args), unit: unit}, true
	}
	op := mathOps[n.name]
	if op == computed.CalcSign {
		return &calcNode{num: op.Apply(args)}, true
	}
	if op == computed.CalcPow || op == computed.CalcSqrt || op == computed.CalcExp || op == computed.CalcLog {
		if unit != "" {
			return nil, false
		}

		return &calcNode{num: op.Apply(args)}, true
	}
	if op == computed.CalcMin || op == computed.CalcMax || op == computed.CalcHypot || op == computed.CalcAbs ||
		op == computed.CalcMod || op == computed.CalcRem {
		return &calcNode{num: op.Apply(args), unit: unit}, true
	}

	return nil, false
}

// leafText writes a numeric value of a calculation: an infinite one or
// NaN as a product with 1 of its unit.
func leafText(n *calcNode) string {
	if n.none {
		return kwNone
	}
	v := n.num
	switch {
	case math.IsNaN(v), math.IsInf(v, 0):
		text := kwNaN
		switch {
		case math.IsInf(v, 1):
			text = kwInfinity
		case math.IsInf(v, -1):
			text = "-" + kwInfinity
		}
		if n.unit == "" {
			return text
		}

		return text + " * 1" + n.unit
	case v == 0:
		v = 0 // never -0
	}

	return specifiedNumber(v) + n.unit
}

// calcText writes a node of a calculation, nested in parentheses but
// at the root, which calc() wraps.
func calcText(n *calcNode, root bool) string {
	switch n.kind {
	case calcLeaf:
		return leafText(n)
	case calcChannel:
		return n.name
	case calcFunction:
		args := make([]string, 0, len(n.kids)+1)
		if n.strategy != "" && n.strategy != "nearest" {
			args = append(args, n.strategy)
		}
		for _, k := range n.kids {
			args = append(args, calcText(k, true))
		}

		return n.name + "(" + strings.Join(args, ", ") + ")"
	case calcNegate:
		return "(-1 * " + calcText(n.kids[0], false) + ")"
	case calcInvert:
		return "(1 / " + calcText(n.kids[0], false) + ")"
	case calcSumNode, calcProductNode:
	}
	kids := sortedKids(n.kids)
	var b strings.Builder
	b.WriteString(calcText(kids[0], false))
	for _, k := range kids[1:] {
		switch {
		case n.kind == calcProductNode && k.kind == calcInvert:
			b.WriteString(" / " + calcText(k.kids[0], false))
		case n.kind == calcProductNode:
			b.WriteString(" * " + calcText(k, false))
		case k.kind == calcNegate:
			b.WriteString(" - " + calcText(k.kids[0], false))
		case k.kind == calcLeaf && k.num < 0:
			b.WriteString(" - " + leafText(&calcNode{num: -k.num, unit: k.unit}))
		default:
			b.WriteString(" + " + calcText(k, false))
		}
	}
	if root {
		return b.String()
	}

	return "(" + b.String() + ")"
}

// sortedKids are a sum's or a product's children in the order CSS
// serializes them: the number, the percentage, the other values by
// unit, then the rest as they came.
func sortedKids(kids []*calcNode) []*calcNode {
	rank := func(k *calcNode) int {
		switch {
		case k.kind != calcLeaf:
			return 3
		case k.unit == "":
			return 0
		case k.unit == "%":
			return 1
		}

		return 2
	}
	out := slices.Clone(kids)
	slices.SortStableFunc(out, func(a, b *calcNode) int {
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra - rb
		}
		if rank(a) == 2 {
			return strings.Compare(a.unit, b.unit)
		}

		return 0
	})

	return out
}

func isStrategy(key string) bool {
	_, ok := roundings[key]

	return ok
}

// trigonometry is a trigonometric function of known arguments worked
// out: an angle read in radians, an angle made in degrees.
func trigonometry(name, unit string, args []float64) (*calcNode, bool) {
	op, ok := mathOps[name]
	switch {
	case !ok:
	case op == computed.CalcSin || op == computed.CalcCos || op == computed.CalcTan:
		if unit == unitDeg {
			return &calcNode{num: op.Apply([]float64{args[0] * math.Pi / 180})}, true
		}
		if unit == "" {
			return &calcNode{num: op.Apply(args)}, true
		}
	case op == computed.CalcAsin || op == computed.CalcAcos || op == computed.CalcAtan:
		if unit == "" {
			return &calcNode{num: op.Apply(args) * 180 / math.Pi, unit: unitDeg}, true
		}
	case op == computed.CalcAtan2:
		return &calcNode{num: math.Atan2(args[0], args[1]) * 180 / math.Pi, unit: unitDeg}, true
	}

	return nil, false
}

// minOrMax reports a min() or a max().
func minOrMax(n *calcNode) bool {
	op, ok := mathOps[n.name]

	return ok && (op == computed.CalcMin || op == computed.CalcMax)
}
