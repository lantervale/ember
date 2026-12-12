package css

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/style"
)

const (
	propOffsetPath     = "offset-path"
	propOffsetPosition = "offset-position"
	propOffsetAnchor   = "offset-anchor"
	propOffsetRotate   = "offset-rotate"
	kwReverse          = "reverse"
)

var (
	_ = writes(propOffsetPath, offsetPathText, always)
	_ = writes(propOffsetPosition, offsetPositionText, always)
	_ = writes(propOffsetAnchor, offsetAnchorText, always)
	_ = writes(propOffsetRotate, offsetRotateText, always)
)

//nolint:gochecknoglobals // lookup table
var raySizes = map[string]style.RaySize{
	kwClosestSide:     style.RayClosestSide,
	"closest-corner":  style.RayClosestCorner,
	kwFarthestSide:    style.RayFarthestSide,
	"farthest-corner": style.RayFarthestCorner,
	"sides":           style.RaySides,
}

func checkOffsetPath(v []Component) error {
	_, err := readOffsetPath(nil, v)
	return err
}

// filledPath reports a path() in v given a fill rule, which clip-path
// takes and offset-path does not: a path to move along has no inside.
func filledPath(v []Component) bool {
	for _, part := range v {
		if part.Kind != Function || !strings.EqualFold(part.Text, "path") {
			continue
		}
		args := items(part.Args)
		if len(args) > 0 && isWord(args[0], "nonzero", "evenodd") {
			return true
		}
	}
	return false
}

func offsetPath(x *ctx, v []Component) style.OffsetPath {
	p, _ := readOffsetPath(x, v)
	return p
}

// readOffsetPath reads none, a ray() and a box in either order, or
// what clip-path takes but a url(), which is refused.
func readOffsetPath(x *ctx, v []Component) (style.OffsetPath, error) {
	var p style.OffsetPath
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
		shape, err := readClipPath(x, v)
		if err != nil {
			return p, fmt.Errorf("offset-path: %w", err)
		}
		p.Shape = shape
		return p, nil
	}

	p.IsRay = true
	ray, err := readRay(x, items(v[rayAt].Args))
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
		if box != style.ShapeBorderBox {
			p.Shape.Box = box
		}
	}
	return p, nil
}

// readRay reads ray()'s angle, size and contain in any order, then its
// start after at.
func readRay(x *ctx, args []Component) (style.Ray, error) {
	var ray style.Ray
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
		start, err := readPlaceAt(x, args[i+1:end])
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
			deg, err := rayAngle(x, a)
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

func rayAngle(x *ctx, a Component) (float32, error) {
	if _, err := angle(a); err != nil || a.Kind == Number {
		return 0, fmt.Errorf("expected an angle, found %q", a.String())
	}
	if x == nil {
		return 0, nil
	}
	return float32(x.angle(a)), nil
}

// isPositionPart reports whether c can be part of a position: a keyword
// of one, a length or a percentage, not an angle.
func isPositionPart(c Component) bool {
	if c.Kind == Ident {
		return isWord(c, kwLeft, kwRight, kwTop, kwBottom, kwCenter)
	}
	return lengthPercent(c) == nil
}

// readPlaceAt reads a position of one, two or four values, from the box's
// top-left.
func readPlaceAt(x *ctx, v []Component) ([2]style.Length, error) {
	var at [2]style.Length
	if len(v) == 3 || len(v) == 0 {
		return at, errors.New("a position takes one, two or four values")
	}
	var shape style.ClipPath
	if err := (shapeReader{x}).centre(&shape, v); err != nil {
		return at, err
	}
	return shape.At, nil
}

func checkOffsetPlace(keywords ...string) check {
	return func(v []Component) error {
		if len(v) == 1 && isWord(v[0], keywords...) {
			return nil
		}
		_, err := readPlaceAt(nil, v)
		return err
	}
}

func offsetPlace(x *ctx, v []Component) style.OffsetPlace {
	switch {
	case isWord(v[0], kwAuto):
		return style.OffsetPlace{Kind: style.PlaceAuto}
	case isWord(v[0], kwNormal):
		return style.OffsetPlace{Kind: style.PlaceNormal}
	}
	at, _ := readPlaceAt(x, v)
	return style.OffsetPlace{Kind: style.PlaceAt, At: at}
}

func checkOffsetRotate(v []Component) error {
	_, err := readOffsetRotate(nil, v)
	return err
}

func offsetRotate(x *ctx, v []Component) style.OffsetRotation {
	r, _ := readOffsetRotate(x, v)
	return r
}

// readOffsetRotate reads auto or reverse, an angle, or both in either
// order; reverse is auto 180deg more.
func readOffsetRotate(x *ctx, v []Component) (style.OffsetRotation, error) {
	var r style.OffsetRotation
	if len(v) == 0 || len(v) > 2 {
		return r, errors.New("offset-rotate takes auto or reverse, an angle, or both")
	}
	keyword, angled := false, false
	for _, c := range v {
		switch {
		case isWord(c, kwAuto, kwReverse) && !keyword:
			keyword = true
			r.Auto = true
			if isWord(c, kwReverse) {
				r.Deg += 180
			}
		case !angled:
			deg, err := rayAngle(x, c)
			if err != nil {
				return r, err
			}
			angled = true
			r.Deg += deg
		default:
			return r, fmt.Errorf("offset-rotate: unexpected %q", c.String())
		}
	}
	return r, nil
}

//nolint:gochecknoglobals // an interpolation, fixed
var offsetPaths = interp[style.OffsetPath]{
	lerp:  lerpOffsetPath,
	equal: func(a, b style.OffsetPath) bool { return a.Equal(&b) },
}

// lerpOffsetPath moves two rays of one size, contain and start alike, or
// two shapes as clip-path does; any other two flip.
func lerpOffsetPath(a, b style.OffsetPath, t float32) (style.OffsetPath, bool) {
	if a.IsRay != b.IsRay || a.Shape.Box != b.Shape.Box {
		return a, false
	}
	if !a.IsRay {
		shape, ok := clipPaths.lerp(a.Shape, b.Shape, t)
		return style.OffsetPath{Shape: shape}, ok
	}

	ra, rb := a.Ray, b.Ray
	if ra.Size != rb.Size || ra.Contain != rb.Contain || ra.AtSet != rb.AtSet {
		return a, false
	}
	out := b
	out.Ray.Deg = lerpf(ra.Deg, rb.Deg, t)
	for i := range out.Ray.At {
		out.Ray.At[i], _ = lerpLength(ra.At[i], rb.At[i], t, false)
	}
	return out, true
}

//nolint:gochecknoglobals // an interpolation, fixed
var offsetPlaces = interp[style.OffsetPlace]{
	lerp: func(a, b style.OffsetPlace, t float32) (style.OffsetPlace, bool) {
		if a.Kind != style.PlaceAt || b.Kind != style.PlaceAt {
			return a, a == b
		}
		out := style.OffsetPlace{Kind: style.PlaceAt}
		for i := range out.At {
			out.At[i], _ = lerpLength(a.At[i], b.At[i], t, false)
		}
		return out, true
	},
	equal: same[style.OffsetPlace],
}

//nolint:gochecknoglobals // an interpolation, fixed
var offsetRotations = interp[style.OffsetRotation]{
	lerp: func(a, b style.OffsetRotation, t float32) (style.OffsetRotation, bool) {
		if a.Auto != b.Auto {
			return a, false
		}
		return style.OffsetRotation{Auto: a.Auto, Deg: lerpf(a.Deg, b.Deg, t)}, true
	},
	equal: same[style.OffsetRotation],
}

// offsetPathText is offset-path as getComputedStyle writes it: a ray's
// size left out when closest-side, then its box when not border-box;
// any other value as clip-path is written.
func offsetPathText(s *style.Computed) string {
	p := s.OffsetPath
	if !p.IsRay {
		return clipPathValue(p.Shape)
	}

	ray := p.Ray
	args := []string{angleText(ray.Deg)}
	if ray.Size != style.RayClosestSide {
		args = append(args, raySizeName(ray.Size))
	}
	if ray.Contain {
		args = append(args, "contain")
	}
	if ray.AtSet {
		args = append(args, "at", lengthValue(ray.At[0]), lengthValue(ray.At[1]))
	}
	text := "ray(" + strings.Join(args, " ") + ")"
	if p.Shape.Box == style.ShapeBoxUnset {
		return text
	}
	return text + " " + shapeBoxName(p.Shape.Box)
}

func raySizeName(size style.RaySize) string {
	for name, s := range raySizes {
		if s == size {
			return name
		}
	}
	return ""
}

func offsetPositionText(s *style.Computed) string { return offsetPlaceText(s.OffsetPosition) }

func offsetAnchorText(s *style.Computed) string { return offsetPlaceText(s.OffsetAnchor) }

func offsetPlaceText(p style.OffsetPlace) string {
	switch p.Kind {
	case style.PlaceAuto:
		return kwAuto
	case style.PlaceNormal:
		return kwNormal
	case style.PlaceAt:
	}
	return lengthValue(p.At[0]) + " " + lengthValue(p.At[1])
}

// offsetRotateText is offset-rotate as getComputedStyle writes it: auto
// with its angle, reverse being auto 180deg more.
func offsetRotateText(s *style.Computed) string {
	r := s.OffsetRotate
	if r.Auto {
		return kwAuto + " " + angleText(r.Deg)
	}
	return angleText(r.Deg)
}

func angleText(deg float32) string { return decimal(deg) + "deg" }
