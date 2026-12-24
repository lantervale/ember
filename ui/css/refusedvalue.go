//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// refusedAligns are the alignments each property of a rule written in Go does
// not take, though its type lets it be given them. The parser refuses the same
// ones in a text.
//
//nolint:gochecknoglobals,goconst // lookup table
var refusedAligns = map[string][]computed.Align{
	propAlignItems: {
		computed.AlignAuto, computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly,
	},
	propJustifyContent: {
		computed.AlignAuto, computed.AlignBaseline, computed.AlignLastBaseline,
	},
	"align-self": {
		computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly,
	},
	"justify-self": {
		computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly,
	},
}

// sizeUse is what a property takes of the sizes besides a length or a
// percentage of 0 or more, which each takes.
type sizeUse struct {
	auto bool
	// sizing is the other sizing keywords, and calc-size().
	sizing   bool
	negative bool
	// lengthOnly refuses a percentage.
	lengthOnly bool
	// none is no maximum.
	none bool
}

// sizeUses are the properties of a rule written in Go that take a size.
//
//nolint:gochecknoglobals,goconst // lookup table
var sizeUses = map[string]sizeUse{
	"width":      {auto: true, sizing: true},
	"height":     {auto: true, sizing: true},
	"min-width":  {auto: true, sizing: true},
	"min-height": {auto: true, sizing: true},
	"max-width":  {none: true, sizing: true},
	"max-height": {none: true, sizing: true},
	"flex-basis": {auto: true, sizing: true},

	"font-size": {},

	"vertical-align": {negative: true},

	"top":    {auto: true, negative: true},
	"right":  {auto: true, negative: true},
	"bottom": {auto: true, negative: true},
	"left":   {auto: true, negative: true},

	"padding-top":    {},
	"padding-right":  {},
	"padding-bottom": {},
	"padding-left":   {},

	"margin-top":    {auto: true, negative: true},
	"margin-right":  {auto: true, negative: true},
	"margin-bottom": {auto: true, negative: true},
	"margin-left":   {auto: true, negative: true},

	"row-gap":    {auto: true},
	"column-gap": {auto: true},

	"border-top-left-radius":     {},
	"border-top-right-radius":    {},
	"border-bottom-right-radius": {},
	"border-bottom-left-radius":  {},

	"border-top-width":    {lengthOnly: true},
	"border-right-width":  {lengthOnly: true},
	"border-bottom-width": {lengthOnly: true},
	"border-left-width":   {lengthOnly: true},
	"border-spacing":      {lengthOnly: true},
	"outline-width":       {lengthOnly: true},
	"outline-offset":      {lengthOnly: true, negative: true},

	"background-size":       {auto: true},
	"background-position-x": {negative: true},
	"background-position-y": {negative: true},
	"object-position":       {negative: true},
}

// The numbers font-weight takes.
const (
	minWeight = 1
	maxWeight = 1000
)

// flexFactors are the shares of a flex container's room, numbers of 0 or more.
//
//nolint:gochecknoglobals,goconst // lookup table
var flexFactors = map[string]bool{
	"flex-grow":   true,
	"flex-shrink": true,
}

// takes reports whether the property takes size.
func (u sizeUse) takes(size specifiedLength) bool {
	_, percent := size.Percent()

	switch {
	case percent && u.lengthOnly:
		return false
	case size.Sized() != nil:
		return u.sizing
	case size.Kind() == computed.Auto:
		return u.auto
	case size.Kind() == computed.None:
		return u.none
	case size.Keyword():
		return u.sizing
	default:
		return u.negative || !belowZero(size)
	}
}

// belowZero reports whether size is one length or percentage below 0. A sum may
// come to more on an element, and is held to 0 there, as CSS does.
func belowZero(size specifiedLength) bool {
	if size.Maths() != nil {
		return false
	}

	percent, _ := size.Percent()
	below := false
	for _, part := range []float64{size.Px(), size.Em(), size.Rem(), percent} {
		switch {
		case part > 0:
			return false
		case part < 0 && below:
			return false
		case part < 0:
			below = true
		}
	}

	return below
}

// withoutRefused is decls without those whose property does not take their value,
// and what to say of each.
func withoutRefused(decls []Declaration) ([]Declaration, []refusedValue) {
	var kept []Declaration
	var refused []refusedValue
	for _, d := range decls {
		value := refusedText(&d)
		if value == "" {
			kept = append(kept, d)
			continue
		}

		refused = append(refused, refusedValue{
			declaration: d,
			said:        d.Name() + " does not take " + value,
		})
	}

	return kept, refused
}

// refusedValue is a declaration dropped for its value, and the warning of it.
type refusedValue struct {
	declaration Declaration
	said        string
}

// refusedText is the value of d as a text says it when d's property does not
// take it, else "".
func refusedText(d *Declaration) string {
	specified, _ := d.Specified()
	switch value := specified.(type) {
	case computed.Align:
		if slices.Contains(refusedAligns[d.Name()], value.Position()) {
			return alignText(value)
		}
	case computed.ColorScheme:
		if value == computed.SchemeOnly {
			return colorSchemeDeclared(value)
		}
	case []string:
		unnamed := len(value) == 0 || slices.Contains(value, "")
		if d.Name() == propFontFamily && unnamed {
			return `""`
		}
	case []specifiedShadow:
		if slices.ContainsFunc(value, refusedShadow(d.Name())) {
			return shadowsDeclared(value)
		}
	case values.Weight:
		if value.Kind == values.WeightNumber && (value.Number < minWeight || value.Number > maxWeight) {
			return weightDeclared(value)
		}
	case Dim:
		if flexFactors[d.Name()] && !countsFromZero(value) {
			return numberDeclared(value)
		}
	case values.Template:
		if slices.ContainsFunc(value.Tracks, refusedTracks) {
			return templateDeclared(value)
		}
	case values.GridLine:
		if refusedLine(value) {
			return gridLineDeclared(value)
		}
	default:
		return refusedSizeText(d.Name(), specified)
	}

	return ""
}

// refusedTracks reports whether a grid's template refuses an entry: one with no
// track, a count under 1, or a track that is no size of one.
func refusedTracks(entry values.TrackRepeat) bool {
	automatic := entry.Count == computed.AutoFill || entry.Count == computed.AutoFit
	counted := automatic || entry.Count >= 1
	if !counted || len(entry.Tracks) == 0 {
		return true
	}

	return slices.ContainsFunc(entry.Tracks, func(track values.Track) bool {
		uncountable := flexible(track.Max) && !fixedLength(track.Min)
		if automatic && uncountable {
			return true
		}

		oneSize := sizeDeclared(track.Min) == sizeDeclared(track.Max)
		if flexible(track.Min) && !oneSize {
			return true
		}

		return !boundsATrack(track.Min) || !boundsATrack(track.Max)
	})
}

// boundsATrack reports whether size is one a grid's track is held to.
func boundsATrack(size specifiedLength) bool {
	intrinsic := []computed.LengthKind{computed.Auto, computed.MinContent, computed.MaxContent}

	switch {
	case flexible(size):
		return size.Maths().Fr >= 0
	case size.Kind() == computed.Fixed:
		return !belowZero(size)
	default:
		return size.Sized() == nil && slices.Contains(intrinsic, size.Kind())
	}
}

// fixedLength reports whether size is a length or a percentage.
func fixedLength(size specifiedLength) bool {
	return size.Kind() == computed.Fixed && !flexible(size)
}

// flexible reports whether size is a share of the room left.
func flexible(size specifiedLength) bool {
	return size.Maths() != nil && size.Maths().IsFlex()
}

// refusedLine reports a grid line by a number there is no line of: 0, or a span
// under 1.
func refusedLine(line values.GridLine) bool {
	if !line.Numbered || !line.N.Plain {
		return false
	}

	return line.N.Num == 0 || line.Span && line.N.Num < 0
}

// refusedSizeText is specified, a value made of sizes, as a text says it when the
// property does not take one of them, else "".
func refusedSizeText(property string, specified any) string {
	use, known := sizeUses[property]
	if !known {
		return ""
	}

	switch value := specified.(type) {
	case specifiedLength:
		if !use.takes(value) {
			return sizeDeclared(value)
		}
	case values.FontSize:
		if value.Kind == values.FontSizeLength && !use.takes(value.Length) {
			return sizeDeclared(value.Length)
		}
	case values.Vertical:
		if value.Align == computed.AlignLength && !use.takes(value.Shift) {
			return sizeDeclared(value.Shift)
		}
	case values.Width:
		if !value.Named && !use.takes(value.Length) {
			return widthDeclared(value)
		}
	case values.BorderSpacing:
		if !use.takes(value[0]) || !use.takes(value[1]) {
			return borderSpacingDeclared(value)
		}
	case specifiedCorner:
		if !use.takes(value[0]) || !use.takes(value[1]) {
			return cornerDeclared(value)
		}
	case []specifiedLayerSize:
		refused := func(s specifiedLayerSize) bool {
			return s.Scale == computed.ScaleNone && (!use.takes(s.Width) || !use.takes(s.Height))
		}
		if slices.ContainsFunc(value, refused) {
			return layerSizesDeclared(value)
		}
	case []specifiedAxisPosition:
		if slices.ContainsFunc(value, func(p specifiedAxisPosition) bool { return !use.takes(p.Offset) }) {
			return axisPositionsDeclared(endWordOf(property))(value)
		}
	case specifiedPosition:
		if !use.takes(value.X) || !use.takes(value.Y) {
			return positionDeclared(value)
		}
	}

	return ""
}

// endWordOf is the word of the end of the axis a position longhand places
// along: bottom for one along y, right otherwise.
func endWordOf(property string) string {
	if strings.HasSuffix(property, "-y") {
		return kwBottom
	}

	return kwRight
}

// countsFromZero reports whether number is 0 or more. A sum left to the element
// passes, as the parser lets it: its sign is only known there.
func countsFromZero(number Dim) bool {
	return number.HasTerms() || number.Value() >= 0
}

// refusedShadow reports whether the property does not take a shadow: one whose
// distances are not all lengths or, for a text, one inset or with a spread.
func refusedShadow(property string) func(specifiedShadow) bool {
	return func(shadow specifiedShadow) bool {
		if slices.ContainsFunc(shadow.Lengths, notALength) {
			return true
		}
		spreads := len(shadow.Lengths) > textShadowLengths

		return property == propTextShadow && (shadow.Inset || spreads)
	}
}

const (
	propTextShadow = "text-shadow"
	// textShadowLengths is how many distances a text's shadow has at most:
	// across, down and its blur.
	textShadowLengths = 3
)

// notALength reports whether size is a keyword or a percentage, or holds one.
func notALength(size specifiedLength) bool {
	_, percent := size.Percent()

	return percent || size.Keyword() || size.Sized() != nil || size.Kind() == computed.Auto
}
