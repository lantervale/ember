package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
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
var raySizes = map[string]computed.RaySize{
	kwClosestSide:     computed.RayClosestSide,
	"closest-corner":  computed.RayClosestCorner,
	kwFarthestSide:    computed.RayFarthestSide,
	"farthest-corner": computed.RayFarthestCorner,
	"sides":           computed.RaySides,
}

func checkOffsetPath(v []Component) error {
	_, err := readOffsetPath(v)
	return err
}

// readOffsetPathValue reads an offset-path value as its described entry does.
func readOffsetPathValue(v []Component) (specifiedOffsetPath, bool) {
	p, err := readOffsetPath(v)

	return p, err == nil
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

// isPositionPart reports whether c can be part of a position: a keyword
// of one, a length or a percentage, not an angle.
func isPositionPart(c Component) bool {
	if c.Kind == Ident {
		return isWord(c, kwLeft, kwRight, kwTop, kwBottom, kwCenter)
	}
	return lengthPercent(c) == nil
}

// readPlaceAt reads a position of one, two or four values, from the box's
// top-left, on x; with x nil it only checks it.
func readPlaceAt(x *ctx, v []Component) ([2]computed.Length, error) {
	at, err := readPlace(v)
	if err != nil || x == nil {
		return [2]computed.Length{}, err
	}

	return x.resolvePoint(at), nil
}

func checkOffsetPlace(keywords ...string) check {
	return func(v []Component) error {
		if len(v) == 1 && isWord(v[0], keywords...) {
			return nil
		}
		_, err := readPlace(v)
		return err
	}
}

func checkOffsetRotate(v []Component) error {
	_, err := readOffsetRotate(v)
	return err
}

// readOffsetRotateValue reads an offset-rotate value as its described entry does.
func readOffsetRotateValue(v []Component) (specifiedOffsetRotation, bool) {
	r, err := readOffsetRotate(v)

	return r, err == nil
}

//nolint:gochecknoglobals // an interpolation, fixed
var offsetPaths = interp[computed.OffsetPath]{
	lerp:  lerpOffsetPath,
	equal: func(a, b computed.OffsetPath) bool { return a.Equal(&b) },
}

// lerpOffsetPath moves two rays of one size, contain and start alike, or
// two shapes as clip-path does; any other two flip.
func lerpOffsetPath(a, b computed.OffsetPath, t float32) (computed.OffsetPath, bool) {
	if a.IsRay != b.IsRay || a.Shape.Box != b.Shape.Box {
		return a, false
	}
	if !a.IsRay {
		shape, ok := clipPaths.lerp(a.Shape, b.Shape, t)
		return computed.OffsetPath{Shape: shape}, ok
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
var offsetPlaces = interp[computed.OffsetPlace]{
	lerp: func(a, b computed.OffsetPlace, t float32) (computed.OffsetPlace, bool) {
		if a.Kind != computed.PlaceAt || b.Kind != computed.PlaceAt {
			return a, a == b
		}
		out := computed.OffsetPlace{Kind: computed.PlaceAt}
		for i := range out.At {
			out.At[i], _ = lerpLength(a.At[i], b.At[i], t, false)
		}
		return out, true
	},
	equal: same[computed.OffsetPlace],
}

//nolint:gochecknoglobals // an interpolation, fixed
var offsetRotations = interp[computed.OffsetRotation]{
	lerp: func(a, b computed.OffsetRotation, t float32) (computed.OffsetRotation, bool) {
		if a.Auto != b.Auto {
			return a, false
		}
		return computed.OffsetRotation{Auto: a.Auto, Deg: lerpf(a.Deg, b.Deg, t)}, true
	},
	equal: same[computed.OffsetRotation],
}

// offsetPathText is offset-path as getComputedStyle writes it: a ray's
// size left out when closest-side, then its box when not border-box;
// any other value as clip-path is written.
func offsetPathText(s *computed.Computed) string {
	p := s.OffsetPath
	if !p.IsRay {
		return clipPathValue(p.Shape)
	}

	ray := p.Ray
	args := []string{angleText(ray.Deg)}
	if ray.Size != computed.RayClosestSide {
		args = append(args, raySizeName(ray.Size))
	}
	if ray.Contain {
		args = append(args, "contain")
	}
	if ray.AtSet {
		args = append(args, "at", lengthValue(ray.At[0]), lengthValue(ray.At[1]))
	}
	text := "ray(" + strings.Join(args, " ") + ")"
	if p.Shape.Box == computed.ShapeBoxUnset {
		return text
	}
	return text + " " + shapeBoxName(p.Shape.Box)
}

func raySizeName(size computed.RaySize) string {
	for name, s := range raySizes {
		if s == size {
			return name
		}
	}
	return ""
}

func offsetPositionText(s *computed.Computed) string { return offsetPlaceText(s.OffsetPosition) }

func offsetAnchorText(s *computed.Computed) string { return offsetPlaceText(s.OffsetAnchor) }

func offsetPlaceText(p computed.OffsetPlace) string {
	switch p.Kind {
	case computed.PlaceAuto:
		return kwAuto
	case computed.PlaceNormal:
		return kwNormal
	case computed.PlaceAt:
	}
	return lengthValue(p.At[0]) + " " + lengthValue(p.At[1])
}

// offsetRotateText is offset-rotate as getComputedStyle writes it: auto
// with its angle, reverse being auto 180deg more.
func offsetRotateText(s *computed.Computed) string {
	r := s.OffsetRotate
	if r.Auto {
		return kwAuto + " " + angleText(r.Deg)
	}
	return angleText(r.Deg)
}

func angleText(deg float32) string { return decimal(deg) + "deg" }
