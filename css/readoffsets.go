package css

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// readOffsetPath reads none, a ray() and a box in either order, or what
// clip-path takes but a url(), which is refused.
func readOffsetPath(v []Component) (values.OffsetPath, error) {
	var p values.OffsetPath
	rayAt := -1
	for i, part := range v {
		if part.Kind == Function && strings.EqualFold(part.Text, "ray") {
			rayAt = i
		}
	}
	if rayAt < 0 {
		if filledPath(v) {
			return p, errors.New("offset-path: path() takes no fill rule here")
		}
		if slices.ContainsFunc(v, func(c Component) bool { return urlTerm(c) == nil }) {
			return p, errors.New("offset-path: url() is not supported; use a basic shape")
		}
		shape, err := readShape(v)
		if err != nil {
			return p, fmt.Errorf("offset-path: %w", err)
		}
		p.Shape = shape

		return p, nil
	}
	p.IsRay = true
	ray, err := readRay(items(v[rayAt].Args))
	if err != nil {
		return p, fmt.Errorf("offset-path: ray(): %w", err)
	}
	p.Ray = ray
	rest := append(append([]Component{}, v[:rayAt]...), v[rayAt+1:]...)
	switch {
	case len(rest) > 1:
		return p, errors.New("offset-path: a ray takes one box at most")
	case len(rest) == 1:
		box, ok := shapeBoxes[strings.ToLower(rest[0].Text)]
		if rest[0].Kind != Ident || !ok {
			return p, fmt.Errorf("offset-path: unknown box %q", rest[0].String())
		}
		if box != computed.ShapeBorderBox {
			p.Shape.Box = box
		}
	}

	return p, nil
}

// readRay reads ray()'s angle, size and contain in any order, then its
// start after at.
func readRay(args []Component) (values.Ray, error) {
	var ray values.Ray
	var rest []Component
	for i := 0; i < len(args); i++ {
		if !isWord(args[i], "at") || ray.AtSet {
			rest = append(rest, args[i])
			continue
		}
		end := i + 1
		for end < len(args) && isPositionPart(args[end]) {
			end++
		}
		start, err := readPlace(args[i+1 : end])
		if err != nil {
			return ray, err
		}
		ray.At, ray.AtSet = start, true
		i = end - 1
	}
	angled, sized := false, false
	for _, a := range rest {
		size, isSize := raySizes[strings.ToLower(a.Text)]
		switch {
		case a.Kind == Ident && isSize && !sized:
			ray.Size, sized = size, true
		case isWord(a, "contain") && !ray.Contain:
			ray.Contain = true
		case !angled:
			deg, err := readShapeAngle(a)
			if err != nil {
				return ray, err
			}
			ray.Deg, angled = deg, true
		default:
			return ray, fmt.Errorf("unexpected %q", a.String())
		}
	}
	if !angled {
		return ray, errors.New("a ray needs an angle")
	}

	return ray, nil
}

// readOffsetPlace reads auto, normal or a position.
func readOffsetPlace(v []Component) (values.OffsetPlace, bool) {
	if len(v) == 0 {
		return values.OffsetPlace{}, false
	}
	switch {
	case isWord(v[0], kwAuto):
		return values.OffsetPlace{Kind: computed.PlaceAuto}, true
	case isWord(v[0], kwNormal):
		return values.OffsetPlace{Kind: computed.PlaceNormal}, true
	}
	at, err := readPlace(v)

	return values.OffsetPlace{Kind: computed.PlaceAt, At: at}, err == nil
}

// readOffsetRotate reads auto or reverse, an angle, or both in either
// order; reverse is auto 180deg more.
func readOffsetRotate(v []Component) (values.OffsetRotation, error) {
	var r values.OffsetRotation
	if len(v) == 0 || len(v) > 2 {
		return r, errors.New("offset-rotate takes auto or reverse, an angle, or both")
	}
	keyword, angled := false, false
	for _, c := range v {
		switch {
		case isWord(c, kwAuto, kwReverse) && !keyword:
			keyword = true
			r.Auto = true
			r.Reverse = isWord(c, kwReverse)
		case !angled:
			deg, err := readShapeAngle(c)
			if err != nil {
				return r, err
			}
			angled = true
			r.Deg = deg
		default:
			return r, fmt.Errorf("offset-rotate: unexpected %q", c.String())
		}
	}

	return r, nil
}

// readClipRect reads a clip value: auto or rect().
func readClipRect(v []Component) (values.ClipRect, error) {
	var r values.ClipRect
	switch {
	case len(v) == 1 && isWord(v[0], "auto"):
		return r, nil
	case len(v) != 1 || v[0].Kind != Function || !strings.EqualFold(v[0].Text, kwRect):
		return r, errors.New("clip takes auto or rect()")
	}
	edges, err := rectEdges(v[0].Args)
	if err != nil {
		return r, fmt.Errorf("clip: rect(): %w", err)
	}
	r.Set = true
	for i, e := range edges {
		if isWord(e, "auto") {
			r.Auto[i] = true
			continue
		}
		if err = length(e); err != nil {
			return r, fmt.Errorf("clip: rect(): %w", err)
		}
		r.Edges[i], _ = readLength(e)
	}

	return r, nil
}
