//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// RefusedText is the value of d, one written in Go whose property does not take
// it, in the words of CSS; "" for one with no text.
func RefusedText(d *rules.Declaration) string {
	specified, _ := d.Specified()
	switch value := specified.(type) {
	case computed.Align:
		return alignText(value)
	case computed.ColorScheme:
		return colorSchemeDeclared(value)
	case []string:
		return refusedNamesText(d.Name(), value)
	case []float32:
		return refusedNumbersText(d.Name(), value)
	case []computed.Easing:
		return easingsDeclared(value)
	case []values.Shadow:
		return shadowsDeclared(value)
	case values.Weight:
		return weightDeclared(value)
	case Dim:
		return numberDeclared(value)
	case values.Template:
		return templateDeclared(value)
	case values.GridLine:
		return gridLineDeclared(value)
	case values.ImageSlice:
		return imageSliceDeclared(value)
	case values.Image:
		return imageDeclared(value)
	case []values.Image:
		return imagesDeclared(value)
	case []values.TransformOp:
		return transformsDeclared(value)
	case values.Translation:
		return translationDeclared(value)
	case values.Rotation:
		return rotationDeclared(value)
	case values.Scaling:
		return scalingDeclared(value)
	case values.Origin:
		return originDeclared(value)
	case values.Area:
		return areaDeclared(value)
	case [4]values.ImageWidth:
		return imageWidthsDeclared(value)
	case values.Stretch:
		return stretchDeclared(value)
	case values.Quotes:
		return quotesDeclared(value)
	default:
		if text := refusedPaintingText(specified); text != "" {
			return text
		}

		return refusedSizeText(d.Name(), specified)
	}
}

// refusedPaintingText is RefusedText of specified, the shape of a box, or how it or its
// background is seen.
func refusedPaintingText(specified any) string {
	switch value := specified.(type) {
	case computed.Ratio:
		return ratioDeclared(value)
	case []computed.BlendMode:
		return layerWordsDeclared(blendModes)(value)
	case []values.Filter:
		return filtersDeclared(value)
	case values.Shape:
		return clipShapeDeclared(value)
	default:
		return ""
	}
}

// refusedNamesText is RefusedText of names, a value of the longhand property:
// font-family is refused for a name it lacks, transition-property for what it names.
func refusedNamesText(property string, names []string) string {
	if property == computed.PropTransitionProperty {
		return namesDeclared(names)
	}

	return `""`
}

// refusedNumbersText is RefusedText of numbers, a value of the longhand property: how
// many times an animation runs, or times in seconds.
func refusedNumbersText(property string, numbers []float32) string {
	if property == computed.PropAnimationCount {
		return iterationsDeclared(numbers)
	}

	return timesDeclared(numbers)
}

// refusedSizeText is RefusedText of specified, a value of the longhand property
// made of sizes.
func refusedSizeText(property string, specified any) string {
	switch value := specified.(type) {
	case specifiedLength:
		return sizeDeclared(value)
	case values.Indent:
		return indentDeclared(value)
	case values.FontSize:
		return sizeDeclared(value.Length)
	case values.Vertical:
		return sizeDeclared(value.Shift)
	case values.Thickness:
		return thicknessDeclared(value)
	case values.Width:
		return widthDeclared(value)
	case values.RuleList[values.Width]:
		return widthDeclared(value.First)
	case values.Count:
		return countDeclared(value)
	case values.BorderSpacing:
		return borderSpacingDeclared(value)
	case specifiedCorner:
		return cornerDeclared(value)
	case []values.LayerSize:
		return layerSizesDeclared(value)
	case []values.AxisPosition:
		return axisPositionsDeclared(axisWordsOf(property))(value)
	case values.Position:
		return positionDeclared(value)
	default:
		return ""
	}
}

// axisWordsOf are the words of the ends of the axis a position longhand places
// along: bottom for one along y, right otherwise.
func axisWordsOf(property string) (string, string) {
	if strings.HasSuffix(property, "-y") {
		return kwTop, kwBottom
	}

	return kwLeft, kwRight
}
