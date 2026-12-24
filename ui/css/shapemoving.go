//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// The shapes of clip-path, shape-outside and offset-path as they move: a
// basic shape or a shape() t of the way between two alike, and two added
// (the engine's half; the text of a shape stays with the language).

// lerpClip is t of the way from a to b, two shapes alike (shapesAlike)
// side by side.
func lerpClip(a, b *computed.ClipPath, t float32) computed.ClipPath {
	out := *b
	lerpLength := func(x, y computed.Length, t float32) computed.Length {
		l, _ := lerpLength(x, y, t, false)
		return l
	}
	sides := func(x, y computed.Sides[computed.Length]) computed.Sides[computed.Length] {
		return computed.Sides[computed.Length]{Top: lerpLength(x.Top, y.Top, t), Right: lerpLength(x.Right, y.Right, t),
			Bottom: lerpLength(x.Bottom, y.Bottom, t), Left: lerpLength(x.Left, y.Left, t)}
	}
	corner := func(x, y computed.Size[computed.Length]) computed.Size[computed.Length] {
		return computed.Size[computed.Length]{Width: lerpLength(x.Width, y.Width, t), Height: lerpLength(x.Height, y.Height,
			t)}
	}
	out.Inset = sides(a.Inset, b.Inset)
	out.Round = computed.Corners[computed.Size[computed.Length]]{
		TopLeft: corner(a.Round.TopLeft, b.Round.TopLeft), TopRight: corner(a.Round.TopRight, b.Round.TopRight),
		BottomRight: corner(a.Round.BottomRight, b.Round.BottomRight),
		BottomLeft:  corner(a.Round.BottomLeft, b.Round.BottomLeft),
	}
	for i := range out.Radius {
		if a.Radius[i].Side == computed.RadiusLength {
			out.Radius[i].Length = lerpRadius(a.Radius[i].Length, b.Radius[i].Length, t)
		}
	}
	out.At = [2]computed.Length{lerpLength(a.At[0], b.At[0], t), lerpLength(a.At[1], b.At[1], t)}
	out.AtSet = a.AtSet || b.AtSet
	out.PolygonRound = lerpRadius(rounding(a.PolygonRound), rounding(b.PolygonRound), t)
	if len(b.Points) > 0 {
		out.Points = make([][2]computed.Length, len(b.Points))
		for i := range out.Points {
			out.Points[i] = [2]computed.Length{lerpLength(a.Points[i][0], b.Points[i][0], t),
				lerpLength(a.Points[i][1], b.Points[i][1], t)}
		}
	}
	return out
}

// rounding is a polygon's rounding, a length of 0 where it has none.
func rounding(l computed.Length) computed.Length {
	if l == (computed.Length{}) {
		l.Kind = computed.Fixed
	}
	return l
}

// lerpRadius is a radius t of the way from a to b, never below zero.
func lerpRadius(a, b computed.Length, t float32) computed.Length {
	l, _ := lerpLength(a, b, t, true)
	return l
}

// hasRadiusKeyword reports whether c is a circle or an ellipse with a
// radius closest-side or farthest-side, which Chrome neither moves nor
// adds.
func hasRadiusKeyword(c *computed.ClipPath) bool {
	if c.Shape != computed.ShapeCircle && c.Shape != computed.ShapeEllipse {
		return false
	}
	radii := c.Radius[:1]
	if c.Shape == computed.ShapeEllipse {
		radii = c.Radius[:]
	}
	for _, r := range radii {
		if r.Side != computed.RadiusLength {
			return true
		}
	}
	return false
}

// addClip is b added to a, two basic shapes alike, value by value: a
// circle's or an ellipse's radii and centre, an inset's sides and
// corners, a polygon's points. Any other two do not add, and b replaces a.
func addClip(a, b computed.ClipPath, _ bool) (computed.ClipPath, bool) {
	addable := a.Shape == computed.ShapeInset || a.Shape == computed.ShapeCircle ||
		a.Shape == computed.ShapeEllipse || a.Shape == computed.ShapePolygon
	if !addable || hasRadiusKeyword(&a) || hasRadiusKeyword(&b) || !shapesAlike(&a, &b) {
		return b, false
	}
	sum := lerpClip(&a, &b, 1)
	sum.Inset = computed.Sides[computed.Length]{
		Top:    plus(a.Inset.Top, b.Inset.Top),
		Right:  plus(a.Inset.Right, b.Inset.Right),
		Bottom: plus(a.Inset.Bottom, b.Inset.Bottom),
		Left:   plus(a.Inset.Left, b.Inset.Left),
	}
	sum.Round = computed.Corners[computed.Size[computed.Length]]{
		TopLeft:     plusSize(a.Round.TopLeft, b.Round.TopLeft),
		TopRight:    plusSize(a.Round.TopRight, b.Round.TopRight),
		BottomRight: plusSize(a.Round.BottomRight, b.Round.BottomRight),
		BottomLeft:  plusSize(a.Round.BottomLeft, b.Round.BottomLeft),
	}
	for i := range sum.Radius {
		if a.Radius[i].Side == computed.RadiusLength {
			sum.Radius[i].Length = plus(a.Radius[i].Length, b.Radius[i].Length)
		}
	}
	sum.At = [2]computed.Length{plus(a.At[0], b.At[0]), plus(a.At[1], b.At[1])}
	sum.PolygonRound = plus(rounding(a.PolygonRound), rounding(b.PolygonRound))
	for i := range sum.Points {
		sum.Points[i] = [2]computed.Length{plus(a.Points[i][0], b.Points[i][0]), plus(a.Points[i][1], b.Points[i][1])}
	}
	return sum, true
}

func plus(a, b computed.Length) computed.Length {
	sum, _ := addLength(a, b)
	return sum
}

func plusSize(a, b computed.Size[computed.Length]) computed.Size[computed.Length] {
	return computed.Size[computed.Length]{Width: plus(a.Width, b.Width), Height: plus(a.Height, b.Height)}
}

// lerpShapeFunction moves two shape()s of the same commands value by
// value, an arc's direction and size by arcFlag; any other two flip.
func lerpShapeFunction(a, b computed.ClipPath, t float32) (computed.ClipPath, bool) {
	if a.Box != b.Box || a.EvenOdd != b.EvenOdd || len(a.Commands) != len(b.Commands) {
		return a, false
	}
	out := b
	out.Start = lerpPair(a.Start, b.Start, t)
	out.Commands = make([]computed.ShapeCommand, len(b.Commands))
	for i := range b.Commands {
		cmd, ok := lerpShapeCommand(a.Commands[i], b.Commands[i], t)
		if !ok {
			return a, false
		}
		out.Commands[i] = cmd
	}
	return out, true
}

func lerpShapeCommand(a, b computed.ShapeCommand, t float32) (computed.ShapeCommand, bool) {
	if a.Op != b.Op || a.By != b.By || a.Controls != b.Controls {
		return a, false
	}
	for i := range a.Controls {
		if a.Control[i].From != b.Control[i].From {
			return a, false
		}
	}

	out := a
	out.CW = arcFlag(a.CW, b.CW, t)
	out.Large = arcFlag(a.Large, b.Large, t)
	out.To = lerpPair(a.To, b.To, t)
	for i := range out.Controls {
		out.Control[i].At = lerpPair(a.Control[i].At, b.Control[i].At, t)
	}
	out.Radius = lerpPair(a.Radius, b.Radius, t)
	out.Rotate = lerpf(a.Rotate, b.Rotate, t)
	return out, true
}

// arcFlag is an arc's direction or size t of the way from a to b, as
// Chrome blends them: an end's own at or past it, set between the two
// where either is.
func arcFlag(a, b bool, t float32) bool {
	switch {
	case t <= 0:
		return a
	case t >= 1:
		return b
	}
	return a || b
}

func lerpPair(a, b [2]computed.Length, t float32) [2]computed.Length {
	var out [2]computed.Length
	for i := range out {
		out[i], _ = lerpLength(a[i], b[i], t, false)
	}
	return out
}
