//ember:token-free
package css

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// transformNames are the transform functions CSS writes with a capital, by the name
// each is held by.
//
//nolint:gochecknoglobals // lookup table
var transformNames = map[string]string{
	values.TransformTranslateX:  "translateX",
	values.TransformTranslateY:  "translateY",
	values.TransformTranslateZ:  "translateZ",
	values.TransformScaleX:      "scaleX",
	values.TransformScaleY:      "scaleY",
	values.TransformScaleZ:      "scaleZ",
	values.TransformRotateX:     "rotateX",
	values.TransformRotateY:     "rotateY",
	values.TransformRotateZ:     "rotateZ",
	values.TransformSkewX:       "skewX",
	values.TransformSkewY:       "skewY",
	values.TransformTranslate3D: "translate3d",
}

// transformsDeclared is transform as a declaration says it: none, or its functions.
func transformsDeclared(functions []values.TransformOp) string {
	if len(functions) == 0 {
		return kwNone
	}

	texts := make([]string, len(functions))
	for i, function := range functions {
		texts[i] = transformDeclared(function)
	}

	return strings.Join(texts, " ")
}

func transformDeclared(function values.TransformOp) string {
	name, capital := transformNames[function.Name]
	if !capital {
		name = function.Name
	}

	args := make([]string, len(function.Args))
	for i, arg := range function.Args {
		args[i] = transformArgDeclared(arg, values.TransformArgOf(function.Name, i))
	}

	return name + "(" + strings.Join(args, ", ") + ")"
}

// transformArgDeclared is an argument of a transform function, as the calculation it is
// where the function takes no such thing there.
func transformArgDeclared(arg Dim, taken values.TransformArg) string {
	switch {
	case arg.IsAngle() && taken == values.ArgAngle:
		return angleDeclared(arg)
	case arg.IsNumber() && taken == values.ArgNumber:
		return numberDeclared(arg)
	case arg.Type() == values.Length, arg.Type() == values.Percent:
		return sizeDeclared(values.NewSize(computed.Fixed, arg))
	default:
		return fnCalc + "(" + exactMaths.text(arg) + ")"
	}
}

// translationDeclared is translate as a declaration says it.
func translationDeclared(translation values.Translation) string {
	if translation.None {
		return kwNone
	}

	texts := make([]string, len(translation.Lengths))
	for i, length := range translation.Lengths {
		texts[i] = sizeDeclared(length)
	}

	return strings.Join(texts, " ")
}

// rotationDeclared is rotate as a declaration says it: its angle, after the axis unless
// that is z, by its letter where it has one.
func rotationDeclared(rotation values.Rotation) string {
	if rotation.None {
		return kwNone
	}

	angle := angleDeclared(rotation.Deg)
	switch rotation.Axis {
	case [3]float32{0, 0, 1}:
		return angle
	case [3]float32{1, 0, 0}:
		return "x " + angle
	case [3]float32{0, 1, 0}:
		return "y " + angle
	}

	var axis strings.Builder
	for _, number := range rotation.Axis {
		axis.WriteString(number32Declared(number) + " ")
	}

	return axis.String() + angle
}

// scalingDeclared is scale as a declaration says it.
func scalingDeclared(scaling values.Scaling) string {
	if scaling.None {
		return kwNone
	}

	texts := make([]string, len(scaling.Nums))
	for i, number := range scaling.Nums {
		texts[i] = numberDeclared(number)
	}

	return strings.Join(texts, " ")
}

// originDeclared is transform-origin as a declaration says it.
func originDeclared(origin values.Origin) string {
	text := sizeDeclared(origin.X) + " " + sizeDeclared(origin.Y)
	if origin.Depth {
		text += " " + sizeDeclared(origin.Z)
	}

	return text
}

// number32Declared is number as a declaration says it, in the fewest digits it reads
// back from.
func number32Declared(number float32) string {
	wide := float64(number)
	if math.IsNaN(wide) || math.IsInf(wide, 0) {
		return exactNumber(wide)
	}

	return strconv.FormatFloat(wide, 'f', -1, 32)
}
