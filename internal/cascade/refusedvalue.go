package cascade

import (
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
		return u.negative || !belowZero(size)
	}
}

// belowZero reports whether size is one length or percentage below 0. A sum may
// come to more on an element, and is held to 0 there, as CSS does.
func belowZero(size values.Size) bool {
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
func withoutRefused(decls []rules.Declaration) ([]rules.Declaration, []refusedValue) {
	var kept []rules.Declaration
	var refused []refusedValue
	for _, d := range decls {
		if !refuses(&d) {
			kept = append(kept, d)
			continue
		}

		refused = append(refused, refusedValue{
			declaration: d,
			said:        refusal(&d),
		})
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

	return d.Name() + " does not take " + value
}

// refuses reports whether d's property does not take its value.
func refuses(d *rules.Declaration) bool {
	specified, _ := d.Specified()
	switch value := specified.(type) {
	case computed.Align:
		return slices.Contains(refusedAligns[d.Name()], value.Position())
	case computed.ColorScheme:
		return value == computed.SchemeOnly
	case []string:
		unnamed := len(value) == 0 || slices.Contains(value, "")

		return d.Name() == computed.PropFontFamily && unnamed
	case []values.Shadow:
		return slices.ContainsFunc(value, refusedShadow(d.Name()))
	case values.Weight:
		return value.Kind == values.WeightNumber && (value.Number < minWeight || value.Number > maxWeight)
	case values.Dim:
		return flexFactors[d.Name()] && !countsFromZero(value)
	case computed.TextTransform:
		return value.Case == computed.MathAuto && (value.FullWidth || value.FullSizeKana)
	case computed.FontCaps:
		return value > computed.TitlingCaps
	case string:
		return refusedVariant(d.Name(), value)
	case []values.Track:
		return len(value) == 0 || slices.ContainsFunc(value, refusedTrack)
	case values.Template:
		return slices.ContainsFunc(value.Tracks, refusedTracks)
	case values.GridLine:
		return refusedLine(value)
	default:
		return refusesSize(d.Name(), specified)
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
		group := slices.IndexFunc(groups, func(choices []string) bool { return slices.Contains(choices, word) })
		if group <= last {
			return true
		}
		last = group
	}

	return false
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
		return !belowZero(size)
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
	case values.LineHeight:
		negative := value.Kind == values.LineHeightFactor && value.Factor < 0
		refusedLength := value.Kind == values.LineHeightLength && !use.takes(value.Length)

		return negative || refusedLength
	case values.FontSize:
		return value.Kind == values.FontSizeLength && !use.takes(value.Length)
	case values.Vertical:
		return value.Align == computed.AlignLength && !use.takes(value.Shift)
	case values.Width:
		return !value.Named && !use.takes(value.Length)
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
	}

	return false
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
