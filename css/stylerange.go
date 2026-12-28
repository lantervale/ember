package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// rangeQuery is a style() query that compares values, as if() and
// @container read it: two or three sides, an operator between each pair,
// `--x > 3px`, `1 < --x < 5`. CSS Conditional 5, range style queries.
type rangeQuery struct {
	sides [][]Component
	ops   []string
}

// rangeSide is how a query's side is read as a value: its custom
// properties and var() substituted, its lengths made absolute.
type rangeSide func(side []Component) (Dim, bool)

// parseRangeQuery reads cs as a range query, false where it is none: no
// operator, more than two, or two not pointing the same way.
func parseRangeQuery(cs []Component) (*rangeQuery, bool) {
	q := &rangeQuery{}
	var side []Component
	for i := 0; i < len(cs); i++ {
		c := cs[i]
		if c.Kind != Delim || c.Text != "<" && c.Text != ">" && c.Text != "=" {
			side = append(side, c)
			continue
		}
		op := c.Text
		if op != "=" && i+1 < len(cs) && cs[i+1].Kind == Delim && cs[i+1].Text == "=" {
			op += "="
			i++
		}
		q.sides = append(q.sides, side)
		q.ops = append(q.ops, op)
		side = nil
	}
	q.sides = append(q.sides, side)
	switch {
	case len(q.ops) == 0 || len(q.ops) > 2:
		return nil, false
	case len(q.ops) == 2 && (q.ops[0] == "=" || q.ops[0][0] != q.ops[1][0]):
		return nil, false
	}
	for _, s := range q.sides {
		if len(trim(s)) == 0 {
			return nil, false
		}
	}
	return q, true
}

// holds answers the query with its sides read by value: false where a
// side cannot be read or two sides are of different types.
func (q *rangeQuery) holds(value rangeSide) bool {
	dims := make([]Dim, len(q.sides))
	for i, s := range q.sides {
		d, ok := value(s)
		if !ok {
			return false
		}
		dims[i] = d
	}
	for i, op := range q.ops {
		a, b, ok := comparableValues(dims[i], dims[i+1])
		if !ok || !compares(op, a, b) {
			return false
		}
	}
	return true
}

// comparableValues are the values of two sides of one type, in that
// type's unit; the number 0 compares with a length, as a length of nothing.
func comparableValues(a, b Dim) (float64, float64, bool) {
	zeroLength := func(d Dim) bool { return d.Type() == typeNumber && d.Num == 0 }
	switch {
	case a.Type() == b.Type():
		return sideValue(a), sideValue(b), true
	case zeroLength(a) && b.Type() == typeLength:
		return 0, b.Px, true
	case zeroLength(b) && a.Type() == typeLength:
		return a.Px, 0, true
	}
	return 0, 0, false
}

func sideValue(d Dim) float64 {
	if d.Type() == typePercent {
		return d.Pct
	}
	return d.Value()
}

func compares(op string, a, b float64) bool {
	switch op {
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	case ">=":
		return a >= b
	}
	return a == b
}

// sideDim is a side's value with its custom properties replaced: one
// value of one type, a number, a dimension, a percentage or a math
// function, with nothing left to resolve, in the units u. A sum outside
// calc() is none, `--x + 1` with --x: 5 being `5 + 1`.
func sideDim(side []Component, u *Units) (Dim, bool) {
	side = trim(side)
	if len(side) != 1 {
		return Dim{}, false
	}
	d, err := dimOf(Component{Token: Token{Kind: Function, Text: fnCalc}, Args: side})
	if err != nil {
		return Dim{}, false
	}
	switch d.Type() {
	case typeNumber, typeLength, typeAngle, typeTime, typePercent:
	default:
		return Dim{}, false
	}
	d = d.Absolute(u)
	if d.HasTerms() {
		return Dim{}, false
	}
	return d, true
}

// withCustomProperties is side with each --name replaced by what lookup
// gives it, and each var() in it or in a function's arguments, false
// where one is unknown or a CSS-wide keyword stands alone. A bare name
// stands for its value on the side alone: in calc(--x + 1) it is no
// value, and the side none.
func withCustomProperties(side []Component, lookup func(string) ([]Component, bool)) ([]Component, bool) {
	side = trim(side)
	if len(side) == 1 && side[0].Kind == Ident && cssWide(side[0].Text) {
		return nil, false
	}
	return substituted(side, lookup, true)
}

func substituted(v []Component, lookup func(string) ([]Component, bool), top bool) ([]Component, bool) {
	var out []Component
	for _, c := range v {
		switch {
		case top && c.Kind == Ident && strings.HasPrefix(c.Text, "--"):
			value, ok := lookup(c.Text)
			if !ok {
				return nil, false
			}
			out = append(out, value...)
		case c.Kind == Function && strings.EqualFold(c.Text, "var"):
			args := trim(c.Args)
			if len(args) == 0 {
				return nil, false
			}
			value, ok := lookup(args[0].Text)
			if !ok {
				return nil, false
			}
			out = append(out, value...)
		case c.Kind == Function:
			args, ok := substituted(c.Args, lookup, false)
			if !ok {
				return nil, false
			}
			c.Args = args
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out, true
}

// rangeSide reads a side of an if() style query on the element.
func (r reader) rangeSide(side []Component) (Dim, bool) {
	v, ok := withCustomProperties(side, r.named)
	if !ok {
		return Dim{}, false
	}
	v, ok = r.substitute(v)
	if !ok {
		return Dim{}, false
	}
	if readsElement(v) {
		// a random() is keyed by the declaration's property and the place in it
		v = r.elementMath(keyRandomsAt(v, r.randomProp, &r.randomAt), r.randomProp)
	}
	r.noteTaint(v)
	d, err := dimOf(Component{Token: Token{Kind: Function, Text: fnCalc}, Args: v})
	if err != nil {
		return Dim{}, false
	}
	return sideDim(v, r.on.Units(&d))
}

// Holds answers q on a container, for its custom properties vars and what its
// lengths stand for, units: each side with its custom properties replaced,
// read as one value.
func (q *rangeQuery) Holds(vars computed.Customs, units *values.Units) bool {
	lookup := func(name string) ([]Component, bool) {
		v, ok := vars.Get(name)
		if !ok {
			return nil, false
		}

		return componentsOf(customValueText(v.Value)), true
	}
	side := func(side []Component) (Dim, bool) {
		v, ok := withCustomProperties(side, lookup)
		if !ok {
			return Dim{}, false
		}

		return sideDim(v, units)
	}

	return q.holds(side)
}
