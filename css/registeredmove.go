//ember:token-free
package css

import (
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
	if r == nil {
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
	sum, adds := addItems(under.items, read.items, e.How)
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
	if !a.moves || !b.moves || a.part != b.part || len(a.items) != len(b.items) {
		return "", false
	}

	out := make([]string, len(a.items))
	for i := range a.items {
		var ok bool
		if out[i], ok = lerpTyped(a.items[i], b.items[i], float64(t)); !ok {
			return "", false
		}
	}
	sep := " "
	if r.syntax.parts[a.part].mult == '#' {
		sep = ", "
	}

	return strings.Join(out, sep), true
}

// addItems is the items of given laid on those of under: each on its own, as many of both, a
// list of transforms after the other's where they are added. False where they do not add up,
// and given stands alone.
func addItems(under, given []typedValue, how computed.Composite) ([]typedValue, bool) {
	transforms := len(given) > 0 && given[0].kind == synTransformFunction && given[0].listed
	if transforms && how == computed.ComposeAdd {
		return append(append([]typedValue{}, under...), given...), true
	}
	if len(under) != len(given) {
		return nil, false
	}

	out := make([]typedValue, len(given))
	for i := range given {
		sum, ok := addTyped(under[i], given[i])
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
		b.color = addColours(a.color, b.color)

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

func addColours(a, b Color) Color {
	sum := Color{A: a.A + b.A}
	if sum.A == 0 {
		return sum
	}

	channel := func(x, y float64) float64 { return (x*a.A + y*b.A) / sum.A }
	sum.R = channel(a.R, b.R)
	sum.G = channel(a.G, b.G)
	sum.B = channel(a.B, b.B)

	return sum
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
		if strings.HasPrefix(name, "scale") {
			sum.num--
		}
		args[i] = sum
	}
	b.args = args

	return b, true
}
