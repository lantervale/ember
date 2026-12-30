//ember:token-free
package css

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// Motion is how the custom property name moves between two of its
// computed values: item by item where both are the same part of its
// registered syntax, of a type that moves, with as many items; flipping
// halfway otherwise. An unregistered one flips (Transitions.customMotion).
func (g *registry) Motion(name string) computed.CustomMove {
	r := g.get(name)

	return func(from, to computed.CustomEnd, t float32) (any, bool) {
		if v, ok := r.layered(from, to, t); ok {
			return r.kept(v), true
		}
		a, b := r.end(from), r.end(to)
		if v, ok := r.lerp(a, b, t); ok {
			return r.kept(v), true
		}
		if t < 0.5 {
			return r.kept(a.text, from.Value), false
		}

		return r.kept(b.text, to.Value), false
	}
}

// customEnd is an end of a move as its registration reads it: its text and, where moves,
// the part of the syntax it is and that part's items.
type customEnd struct {
	text  string
	part  int
	items []typedValue
	moves bool
}

// end reads e, laid on what is under it where it adds to it.
func (r *registration) end(e computed.CustomEnd) customEnd {
	read := customEnd{text: r.current(customValueText(e.Value), e.On)}
	if r == nil || e.Refused {
		return read
	}

	read.part, read.items, read.moves = readTyped(r.syntax, read.text)
	if e.Under == nil || !read.moves {
		return read
	}

	under := r.end(*e.Under)
	if !under.moves || under.part != read.part {
		return read
	}
	sum, adds := r.addItems(under, read, e.How)
	if !adds {
		return read
	}
	read.items = sum
	if text, ok := r.lerp(read, read, 0); ok {
		read.text = text
	}

	return read
}

// lerp is t of the way from a to b where they move, false where they flip.
func (r *registration) lerp(a, b customEnd, t float32) (string, bool) {
	if !a.moves || !b.moves || a.part != b.part {
		return "", false
	}
	from, to := a.items, b.items
	if r.syntax.parts[a.part].chains() {
		from, to = filled(from, to), filled(to, from)
	}
	if len(from) != len(to) {
		return "", false
	}

	out := make([]string, len(from))
	for i := range from {
		var ok bool
		if out[i], ok = lerpTyped(from[i], to[i], float64(t)); !ok {
			return "", false
		}
	}

	return r.joined(a.part, out), true
}

// joined is the items of a value of the part of r's syntax, written.
func (r *registration) joined(part int, items []string) string {
	sep := " "
	if r.syntax.parts[part].mult == '#' {
		sep = ", "
	}

	return strings.Join(items, sep)
}

// layered is t of the way from one colour to another, or from as many to as many, laid on
// those under them. They are mixed before they are laid, as Chrome has it. False for any
// other value, and where nothing is under.
func (r *registration) layered(from, to computed.CustomEnd, t float32) (string, bool) {
	below := from.Under
	if below == nil {
		below = to.Under
	}
	if r == nil || below == nil {
		return "", false
	}

	shareOf := func(e computed.CustomEnd) float64 {
		if e.Implicit || e.Under != nil {
			return 1
		}

		return 0
	}
	along := float64(t)
	share := shareOf(from)*(1-along) + shareOf(to)*along
	from.Under, to.Under = nil, nil
	a, b, under := r.end(from), r.end(to), r.end(*below)
	alike := a.moves && b.moves && under.moves && a.part == b.part && a.part == under.part &&
		len(a.items) == len(b.items) && len(a.items) == len(under.items)
	if !alike || r.syntax.parts[a.part].kind != synColor {
		return "", false
	}

	out := make([]string, len(a.items))
	for i := range out {
		x, y := a.items[i].color, b.items[i].color
		if from.Implicit {
			x = Color{}
		}
		if to.Implicit {
			y = Color{}
		}
		laid := typedValue{kind: synColor, color: layColour(under.items[i].color, mixColours(x, y, 1-along, along), share)}
		out[i], _ = lerpTyped(laid, laid, 0)
	}

	return r.joined(a.part, out), true
}

// layColour is c summed with share of under. Two of one opacity keep it, and their channels
// are summed as they are, as in Chrome.
func layColour(under, c Color, share float64) Color {
	if math.Abs(under.A-c.A) > sameOpacity {
		return mixColours(under, c, share, 1)
	}
	c.R += under.R * share
	c.G += under.G * share
	c.B += under.B * share

	return c
}

// sameOpacity is how far apart two opacities that are one may come out.
const sameOpacity = 1e-6

// mixColours is ofA of a and ofB of b, summed with their opacity in them. It is not kept to its
// range: what is made of it is.
func mixColours(a, b Color, ofA, ofB float64) Color {
	sum := Color{A: a.A*ofA + b.A*ofB}
	if sum.A == 0 {
		return sum
	}

	channel := func(x, y float64) float64 { return (x*a.A*ofA + y*b.A*ofB) / sum.A }
	sum.R = channel(a.R, b.R)
	sum.G = channel(a.G, b.G)
	sum.B = channel(a.B, b.B)

	return sum
}

// chains reports whether p is transforms one after the other, which act as one.
func (p syntaxPart) chains() bool {
	return p.kind == synTransformList || p.kind == synTransformFunction && p.mult == '+'
}

// filled is the transforms of list, as many as those of other at least: those it lacks are
// other's own, changing nothing.
func filled(list, other []typedValue) []typedValue {
	if len(list) >= len(other) {
		return list
	}

	out := slices.Clone(list)
	for _, lacking := range other[len(list):] {
		out = append(out, still(lacking))
	}

	return out
}

// still is the transform f with arguments that change nothing.
func still(f typedValue) typedValue {
	none := 0.0
	if scales(f.fn) {
		none = 1
	}

	args := slices.Clone(f.args)
	for i := range args {
		args[i].num, args[i].pct = none, 0
	}
	f.args = args

	return f
}

func scales(function string) bool { return strings.HasPrefix(strings.ToLower(function), "scale") }

// addItems is the items of given laid on those of under, of the same part: each on its own, as
// many of both, and transforms that act as one after the others where they are added. False
// where they do not add up, and given stands alone.
func (r *registration) addItems(under, given customEnd, how computed.Composite) ([]typedValue, bool) {
	below, above := under.items, given.items
	if r.syntax.parts[given.part].chains() {
		if how == computed.ComposeAdd {
			return slices.Concat(below, above), true
		}
		below, above = filled(below, above), filled(above, below)
	}
	if len(below) != len(above) {
		return nil, false
	}

	out := make([]typedValue, len(above))
	for i := range above {
		sum, ok := addTyped(below[i], above[i])
		if !ok {
			return nil, false
		}
		out[i] = sum
	}

	return out, true
}

// addTyped is b laid on a. A colour is summed with its opacity in it, and neither is kept to
// its range: what is made of the sum is.
func addTyped(a, b typedValue) (typedValue, bool) {
	switch a.kind {
	case synColor:
		b.color = mixColours(a.color, b.color, 1, 1)

		return b, true
	case synTransformFunction:
		return addFunctions(a, b)
	case synKeyword, synImage, synURL, synCustomIdent, synString, synTransformList:
		return b, false
	case synLength, synNumber, synPercentage, synLengthPercentage, synInteger, synAngle, synTime, synResolution:
	}

	b.num += a.num
	b.pct += a.pct
	b.hasPx = b.hasPx || a.hasPx
	b.hasPct = b.hasPct || a.hasPct
	if b.text == "" {
		b.text = a.text
	}

	return b, true
}

// addFunctions is the transform function b laid on a of the same name: a scale by how far each
// is from 1, any other argument by argument. A matrix does not add.
func addFunctions(a, b typedValue) (typedValue, bool) {
	name := strings.ToLower(b.fn)
	if name != strings.ToLower(a.fn) || name == fnMatrix || len(a.args) != len(b.args) {
		return b, false
	}

	args := make([]typedValue, len(b.args))
	for i := range args {
		sum, ok := addTyped(a.args[i], b.args[i])
		if !ok {
			return b, false
		}
		if scales(name) {
			sum.num--
		}
		args[i] = sum
	}
	b.args = args

	return b, true
}
