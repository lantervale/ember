package css

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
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
	fnMin   = "min"
	fnMax   = "max"
	// fnProgress is not among mathOps, which it is made of.
	fnProgress = "progress"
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
	// calcNamed is a value not known where it is declared, written as name: a
	// relative colour's channel, the element's place among its siblings, the size
	// of a calc-size().
	calcNamed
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
// constants: a relative colour's channels, a calc-size()'s size.
type mathScope struct {
	names map[string]bool
}

// specified is specifiedMath with the scope's names left as they are.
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
	case calcNamed:
		if !s.names[root.name] {
			return root.name, true
		}
	case calcSumNode, calcProductNode, calcNegate, calcInvert:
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
	if isSiblingPlace(c) {
		return &calcNode{kind: calcNamed, name: fn + "()"}, true
	}
	if _, known := mathOps[fn]; !known && fn != fnClamp && fn != fnRound && fn != fnProgress {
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
	if len(n.kids) == 0 || fn == fnProgress && len(n.kids) != 3 {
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
		if p.scope.names[name] {
			return &calcNode{kind: calcNamed, name: name}, true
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
	if n.kind == calcLeaf || n.kind == calcNamed {
		return n
	}
	for i, k := range n.kids {
		n.kids[i] = simplifyCalc(k)
	}
	switch n.kind {
	case calcFunction:
		n = halfClamp(n)
		if n.kind != calcFunction {
			return n
		}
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
		case calcSumNode:
			return negatedSum(k)
		case calcProductNode, calcInvert, calcFunction, calcNamed:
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
	case calcLeaf, calcNamed:
	}

	return n
}

// halfClamp is a clamp() with a bound left none as the min(), the max() or the value
// it comes to; any other function as it is.
func halfClamp(n *calcNode) *calcNode {
	if n.name != fnClamp || len(n.kids) != 3 {
		return n
	}

	least, value, most := n.kids[0], n.kids[1], n.kids[2]
	switch {
	case least.none && most.none:
		return value
	case least.none:
		return &calcNode{kind: calcFunction, name: fnMin, kids: []*calcNode{value, most}}
	case most.none:
		return &calcNode{kind: calcFunction, name: fnMax, kids: []*calcNode{least, value}}
	default:
		return n
	}
}

// negatedSum is a sum with each of its terms negated.
func negatedSum(sum *calcNode) *calcNode {
	negated := &calcNode{kind: calcSumNode}
	for _, term := range sum.kids {
		opposite := simplifyCalc(&calcNode{kind: calcNegate, kids: []*calcNode{term}})
		negated.kids = append(negated.kids, opposite)
	}

	return negated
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
	kids, numbers = withoutNumber(kids, numbers)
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

// withoutNumber is a product's kids with the number at numbers, -1 for none, multiplied
// into the first of its values with a unit, and where the number stands then.
func withoutNumber(kids []*calcNode, numbers int) ([]*calcNode, int) {
	value := slices.IndexFunc(kids, func(k *calcNode) bool {
		return k.kind == calcLeaf && k.unit != ""
	})
	if numbers < 0 || value < 0 {
		return kids, numbers
	}

	product := &calcNode{num: kids[numbers].num * kids[value].num, unit: kids[value].unit}
	merged := slices.Clone(kids)
	merged[value] = product

	return slices.Delete(merged, numbers, numbers+1), -1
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
	if n.name == fnProgress {
		return &calcNode{num: progressOf(args)}, true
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

// progressOf is how far args[0] is from args[1] to args[2], held between 0 and 1.
func progressOf(args []float64) float64 {
	way := (args[0] - args[1]) / (args[2] - args[1])

	return max(0, min(way, 1))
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
	case calcNamed:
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
