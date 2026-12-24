package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

const (
	kwReverse = "reverse"
)

var (
	_ = writes(computed.PropOffsetPath, offsetPathText, always)
	_ = writes(computed.PropOffsetPosition, offsetPositionText, always)
	_ = writes(computed.PropOffsetAnchor, offsetAnchorText, always)
	_ = writes(computed.PropOffsetRotate, offsetRotateText, always)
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
func readOffsetPathValue(v []Component) (values.OffsetPath, bool) {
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
func readOffsetRotateValue(v []Component) (values.OffsetRotation, bool) {
	r, err := readOffsetRotate(v)

	return r, err == nil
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
