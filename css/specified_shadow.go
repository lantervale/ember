package css

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// The specified forms of shadows and of the values whose bare 0 is a length, as Chrome
// serializes them: a shadow's colour first and its inset last, whatever the order written.

const fnDropShadow = "drop-shadow"

var _ = func() bool {
	specifiedForm("box-shadow", shadowsSpecified("box-shadow"))
	specifiedForm(computed.PropTextShadow, shadowsSpecified(computed.PropTextShadow))
	for _, name := range []string{
		"border", "border-top", "border-right", "border-bottom", "border-left",
		"border-block", "border-block-start", "border-block-end",
		"border-inline", "border-inline-start", "border-inline-end",
		"outline",
		computed.ShortBackgroundPosition, computed.PropBackgroundPositionX, computed.PropBackgroundPositionY,
	} {
		specifiedForm(name, func(v []Component) string { return specifiedText(name, zerosAsLengths(v)) })
	}

	return true
}()

// shadowsSpecified is the form of the shadows the property name lists.
func shadowsSpecified(name string) func(v []Component) string {
	return func(v []Component) string {
		if hasVar(v) {
			return specifiedText(name, v)
		}

		var ordered []Component
		for i, layer := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
			if i > 0 {
				ordered = append(ordered, Component{Token: Token{Kind: Comma, Text: ","}})
			}
			ordered = append(ordered, shadowOrdered(layer)...)
		}

		return specifiedText(name, ordered)
	}
}

// shadowOrdered is one shadow as Chrome orders it: its colour, its lengths, inset.
func shadowOrdered(shadow []Component) []Component {
	var colour, lengths, inset []Component
	for _, c := range items(shadow) {
		switch {
		case isWord(c, kwInset):
			inset = append(inset, c)
		case length(c) == nil:
			lengths = append(lengths, c)
		default:
			colour = append(colour, c)
		}
	}

	return withSpaces(slices.Concat(colour, zerosAsLengths(lengths), inset))
}

// zerosAsLengths is v with each bare 0 of it, but those a function holds, in pixels.
func zerosAsLengths(v []Component) []Component {
	if hasVar(v) {
		return v
	}

	written := slices.Clone(v)
	for i, c := range written {
		if c.Kind == Number && c.Num == 0 {
			written[i] = Component{Token: Token{Kind: Dimension, Unit: "px"}}
		}
	}

	return written
}
