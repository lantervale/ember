package cascade

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/styletext"
	"github.com/lantervale/ember/internal/values"
)

// refusedAligns are the alignments each property of a rule written in Go does
// not take, though its type lets it be given them. The parser refuses the same
// ones in a text.
//
//nolint:gochecknoglobals // lookup table
var refusedAligns = map[string][]computed.Align{
	computed.PropAlignItems: {
		computed.AlignAuto, computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly,
	},
	computed.PropJustifyContent: {
		computed.AlignAuto, computed.AlignBaseline, computed.AlignLastBaseline,
	},
	"align-self": {
		computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly,
	},
	"align-content": {
		computed.AlignAuto, computed.AlignLastBaseline, computed.AlignAnchorCenter,
	},
	"justify-items": {
		computed.AlignAuto, computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly,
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
//nolint:gochecknoglobals // lookup table
var sizeUses = map[string]sizeUse{
	"width":      {auto: true, sizing: true},
	"height":     {auto: true, sizing: true},
	"min-width":  {auto: true, sizing: true},
	"min-height": {auto: true, sizing: true},
	"max-width":  {none: true, sizing: true},
	"max-height": {none: true, sizing: true},
	"flex-basis": {auto: true, sizing: true},

	"font-size":      {},
	"line-height":    {},
	"letter-spacing": {auto: true, negative: true},
	"word-spacing":   {auto: true, negative: true},
	"text-indent":    {negative: true},

	"vertical-align": {negative: true},

	"text-decoration-thickness": {auto: true, negative: true},
	"text-underline-offset":     {auto: true, negative: true},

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
	"column-rule-width":   {lengthOnly: true},
	"column-width":        {auto: true, lengthOnly: true},
	"outline-width":       {lengthOnly: true},

	"-webkit-text-stroke-width": {lengthOnly: true},

	"outline-offset": {lengthOnly: true, negative: true},

	"border-image-width": {},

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
//nolint:gochecknoglobals // lookup table
var flexFactors = map[string]bool{
	"flex-grow":   true,
	"flex-shrink": true,
}

// takes reports whether the property takes size.
func (u sizeUse) takes(size values.Size) bool {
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
		return u.negative || !size.BelowZero()
	}
}

// withoutRefused is decls without those whose property does not take their value,
// and what to say of each.
func withoutRefused(decls []rules.Declaration) ([]rules.Declaration, []refusedValue) {
	given := make([]*rules.Declaration, len(decls))
	for i := range decls {
		given[i] = &decls[i]
	}

	var kept []rules.Declaration
	var refused []refusedValue
	for together := range keptTogether(given) {
		if d := refusedOf(together); d != nil {
			refused = append(refused, refusedValue{
				declaration: *d,
				said:        refusal(d),
			})

			continue
		}

		for _, d := range together {
			kept = append(kept, *d)
		}
	}

	return kept, refused
}

// refusedValue is a declaration dropped for its value, and the warning of it.
type refusedValue struct {
	declaration rules.Declaration
	said        string
}

// refusal says that d's property does not take its value: the value in the words of
// the language, where there is one.
func refusal(d *rules.Declaration) string {
	value := styletext.Current().RefusedText(d)
	if value == "" {
		value = "the value it is given"
	}

	return d.Name() + " does not take " + value + meantTargets(d)
}

// refuses reports whether d's property does not take its value. The language that read
// one from a text has checked it.
func refuses(d *rules.Declaration) bool {
	if d.Source() != nil {
		return false
	}

	specified, _ := d.Specified()

	return refusesValue(d.Name(), specified)
}

// refusesValue reports whether the property does not take specified.
func refusesValue(property string, specified any) bool {
	switch value := specified.(type) {
	case computed.Align:
		return slices.Contains(refusedAligns[property], value.Position())
	case computed.ColorScheme:
		return value == computed.SchemeOnly
	case []string:
		return refusedNames(property, value)
	case []values.Shadow:
		return slices.ContainsFunc(value, refusedShadow(property))
	case values.Weight:
		return value.Kind == values.WeightNumber && (value.Number < minWeight || value.Number > maxWeight)
	case values.Dim:
		return flexFactors[property] && !countsFromZero(value)
	case computed.TextTransform:
		return value.Case == computed.MathAuto && (value.FullWidth || value.FullSizeKana)
	case computed.UserSelect:
		return value > computed.SelectAll
	case []values.Track:
		return len(value) == 0 || slices.ContainsFunc(value, refusedTrack)
	case values.Template:
		return slices.ContainsFunc(value.Tracks, refusedTracks)
	case values.GridLine:
		return refusedLine(value)
	case values.ImageSlice:
		return cutsOutside(value)
	case values.Image:
		return refusedImage(value)
	case []values.Image:
		return slices.ContainsFunc(value, refusedImage)
	case values.Area:
		return value.Count == 2 && !value.Words[0].PairsWith(value.Words[1])
	default:
		return refusedTransition(property, specified) || refusedTransform(specified) ||
			refusesFont(property, specified) || refusesWriting(property, specified) || refusesGenerated(specified) ||
			refusesPainting(property, specified) ||
			refusesSize(property, specified)
	}
}

// refusedNames reports whether property does not take names: font-family one that is
// missing, transition-property one that nothing moves by.
func refusedNames(property string, names []string) bool {
	switch property {
	case computed.PropFontFamily:
		return len(names) == 0 || slices.Contains(names, "")
	case computed.PropTransitionProperty:
		return refusedTargets(names)
	default:
		return false
	}
}

// refusesFont reports whether the property does not take specified, a value of how
// the glyphs of a text are chosen and drawn, or of the lines drawn with them.
func refusesFont(property string, specified any) bool {
	switch value := specified.(type) {
	case values.Stretch:
		return value.Kind == values.StretchPercent && !fromZero(value.Percent)
	case computed.FontCaps:
		return value > computed.TitlingCaps
	case computed.FontEmoji:
		return value > computed.UnicodeEmoji
	case string:
		return refusedVariant(property, value)
	case computed.DecorationLine:
		return value&^(computed.Underline|computed.Overline|computed.LineThrough) != 0
	case values.Smoothing:
		return refusedSmoothing(value)
	}

	return false
}

// refusesWriting reports whether specified, how a text is read, broken, underlined or
// laid out in columns or what an element is to its window, is none of the kinds its
// type has.
func refusesWriting(property string, specified any) bool {
	switch value := specified.(type) {
	case values.Count:
		return !value.Auto && value.Whole.Plain && value.Whole.Num < 1
	case computed.BorderStyle:
		ofOutline := value == computed.BorderAuto && property == "outline-style"

		return value > computed.BorderDouble && !ofOutline
	case computed.DecorationStyle:
		return value > computed.DecorationDashed
	case computed.WordBreak:
		return value > computed.WordBreakBreakWord
	case computed.FontKerning:
		return value > computed.KerningNone
	case computed.Direction:
		return value > computed.RTL
	case computed.UnicodeBidi:
		return value > computed.BidiPlaintext
	case computed.AppRegion:
		return value == computed.AppRegionNone || value > computed.AppRegionNoDrag
	default:
		return false
	}
}

// refusesPainting reports whether the property does not take specified, the shape of a
// box, how it and its background are seen over what is under them, or how they are
// changed and cut once drawn.
func refusesPainting(property string, specified any) bool {
	switch value := specified.(type) {
	case computed.Ratio:
		return !fromZero(value.W) || !fromZero(value.H)
	case computed.BlendMode:
		return value > computed.BlendPlusLighter
	case []computed.BlendMode:
		return slices.ContainsFunc(value, func(mode computed.BlendMode) bool {
			return mode > computed.BlendLuminosity
		})
	case []computed.BackgroundAttachment:
		return slices.ContainsFunc(value, func(attachment computed.BackgroundAttachment) bool {
			return attachment > computed.AttachLocal
		})
	case []computed.BackgroundBox:
		return slices.ContainsFunc(value, func(box computed.BackgroundBox) bool {
			ofText := box == computed.UnderText && property == computed.PropBackgroundClip

			return box > computed.UnderContent && !ofText
		})
	default:
		return refusedEffect(specified)
	}
}

// refusedVariant reports whether words, the value of a longhand of font-variant
// kept as its words, is none the longhand takes: "" is normal, none the
// ligatures' alone, and the rest one keyword at most of each group, in the
// groups' order, as a text is written back.
func refusedVariant(property, words string) bool {
	groups, ofWords := computed.VariantGroups[property]
	alone := words == "" || property == computed.PropLigatures && words == "none"
	if !ofWords || alone {
		return false
	}

	last := -1
	for word := range strings.SplitSeq(words, " ") {
		group := slices.IndexFunc(groups, func(choices []string) bool {
			return slices.Contains(choices, word)
		})
		if group <= last {
			return true
		}
		last = group
	}

	return false
}

// refusedSmoothing reports whether s says more than one way to draw a glyph's edges.
func refusedSmoothing(s values.Smoothing) bool {
	ways := 0
	for _, way := range []bool{s.Pixel, s.Exact, s.Subpixel} {
		if way {
			ways++
		}
	}

	return ways > 1
}

// fromZero reports whether number is 0 or more: not NaN, nor an infinity.
func fromZero(number float32) bool {
	return number >= 0 && number <= math.MaxFloat32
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

		return refusedTrack(track)
	})
}

// refusedTrack reports whether track is no size of a grid's row or column.
func refusedTrack(track values.Track) bool {
	if flexible(track.Min) && !sameShare(track.Min, track.Max) {
		return true
	}

	return !boundsATrack(track.Min) || !boundsATrack(track.Max)
}

// boundsATrack reports whether size is one a grid's track is held to.
func boundsATrack(size values.Size) bool {
	intrinsic := []computed.LengthKind{computed.Auto, computed.MinContent, computed.MaxContent}

	switch {
	case flexible(size):
		return size.Maths().Fr >= 0
	case size.Kind() == computed.Fixed:
		return !size.BelowZero()
	default:
		return size.Sized() == nil && slices.Contains(intrinsic, size.Kind())
	}
}

// fixedLength reports whether size is a length or a percentage.
func fixedLength(size values.Size) bool {
	return size.Kind() == computed.Fixed && !flexible(size)
}

// flexible reports whether size is a share of the room left.
func flexible(size values.Size) bool {
	return size.Maths() != nil && size.Maths().IsFlex()
}

// sameShare reports whether b is the share of the room left that a is.
func sameShare(a, b values.Size) bool {
	return flexible(b) && a.Maths().Fr == b.Maths().Fr
}

// refusedLine reports a grid line by a number there is no line of: 0, or a span
// under 1.
func refusedLine(line values.GridLine) bool {
	if !line.Numbered || !line.N.Plain {
		return false
	}

	return line.N.Num == 0 || line.Span && line.N.Num < 0
}

// cutsOutside reports whether a slice cuts a picture past one of its edges, or at no
// place at all: NaN or an infinity.
func cutsOutside(slice values.ImageSlice) bool {
	sides := []computed.ImageSlice{
		slice.Sides.Top,
		slice.Sides.Right,
		slice.Sides.Bottom,
		slice.Sides.Left,
	}

	return slices.ContainsFunc(sides, func(cut computed.ImageSlice) bool {
		return !fromZero(cut.V)
	})
}

// refusedImage reports whether image is a gradient with fewer than two stops, along no
// angle, or with a stop at no length or percentage.
func refusedImage(image values.Image) bool {
	gradient := image.Gradient
	if image.Kind != values.ImageGradient || gradient == nil {
		return false
	}
	if len(gradient.Stops) < fewestStops || gradient.Angle != nil && !gradient.Angle.IsAngle() {
		return true
	}
	if refusedGradientParts(gradient) {
		return true
	}

	return gradient.Kind != computed.ConicGradient && slices.ContainsFunc(gradient.Stops, func(stop values.Stop) bool {
		return stop.Placed && (stop.At.Sized() != nil || stop.At.Kind() != computed.Fixed || flexible(stop.At))
	})
}

// fewestStops is how many colours a gradient goes between at least.
const fewestStops = 2

// refusesSize reports whether the property does not take one of the sizes specified
// is made of.
func refusesSize(property string, specified any) bool {
	use, known := sizeUses[property]
	if !known {
		return false
	}

	switch value := specified.(type) {
	case values.Size:
		return !use.takes(value)
	case values.Indent:
		return !use.takes(value.Length)
	case values.LineHeight:
		negative := value.Kind == values.LineHeightFactor && value.Factor < 0
		refusedLength := value.Kind == values.LineHeightLength && !use.takes(value.Length)

		return negative || refusedLength
	case values.FontSize:
		return value.Kind == values.FontSizeLength && !use.takes(value.Length)
	case values.Vertical:
		return value.Align == computed.AlignLength && !use.takes(value.Shift)
	case values.Thickness:
		return !value.FromFont && !use.takes(value.Length)
	case values.Width:
		return refusedWidth(use, value)
	case values.RuleList[values.Width]:
		return refusedWidth(use, value.First)
	case values.BorderSpacing:
		return !use.takes(value[0]) || !use.takes(value[1])
	case values.Corner:
		return !use.takes(value[0]) || !use.takes(value[1])
	case []values.LayerSize:
		refused := func(s values.LayerSize) bool {
			return s.Scale == computed.ScaleNone && (!use.takes(s.Width) || !use.takes(s.Height))
		}

		return slices.ContainsFunc(value, refused)
	case []values.AxisPosition:
		return slices.ContainsFunc(value, func(p values.AxisPosition) bool { return !use.takes(p.Offset) })
	case values.Position:
		return !use.takes(value.X) || !use.takes(value.Y)
	case [4]values.ImageWidth:
		return slices.ContainsFunc(value[:], func(width values.ImageWidth) bool {
			return refusedImageWidth(use, width)
		})
	}

	return false
}

// refusedWidth reports whether width is a size use does not take.
func refusedWidth(use sizeUse, width values.Width) bool {
	return !width.Named && !use.takes(width.Length)
}

// refusedImageWidth reports whether use does not take width, one side of a border
// image's: a number or a percentage that is not from 0, or a length it does not take.
func refusedImageWidth(use sizeUse, width values.ImageWidth) bool {
	switch {
	case width.Auto || width.Math != nil:
		return false
	case width.Times || width.Pct:
		return !fromZero(width.Value)
	default:
		return !use.takes(width.Length) || !finite(width.Length)
	}
}

// finite reports whether every part of size is a number, and none an infinity.
func finite(size values.Size) bool {
	percent, _ := size.Percent()
	parts := []float64{size.Px(), size.Em(), size.Rem(), percent}

	return !slices.ContainsFunc(parts, func(part float64) bool {
		return math.IsNaN(part) || math.IsInf(part, 0)
	})
}

// countsFromZero reports whether number is 0 or more. A sum left to the element
// passes, as the parser lets it: its sign is only known there.
func countsFromZero(number values.Dim) bool {
	return number.HasTerms() || number.Value() >= 0
}

// refusedShadow reports whether the property does not take a shadow: one whose
// distances are not all lengths or, for a text, one inset or with a spread.
func refusedShadow(property string) func(values.Shadow) bool {
	return func(shadow values.Shadow) bool {
		if slices.ContainsFunc(shadow.Lengths, notALength) {
			return true
		}
		spreads := len(shadow.Lengths) > textShadowLengths

		return property == computed.PropTextShadow && (shadow.Inset || spreads)
	}
}

const (
	// textShadowLengths is how many distances a text's shadow has at most:
	// across, down and its blur.
	textShadowLengths = 3
)

// notALength reports whether size is a keyword or a percentage, or holds one.
func notALength(size values.Size) bool {
	_, percent := size.Percent()

	return percent || size.Keyword() || size.Sized() != nil || size.Kind() == computed.Auto
}
