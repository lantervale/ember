package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The readers of the last thirteen longhands (restfamily.go): each reads its
// declaration into its specified value, with nothing of the element.

// readContainerType reads container-type's words, in any order.
func readContainerType(v []Component) (values.ContainerType, bool) {
	var s values.ContainerType
	for _, c := range v {
		switch {
		case isWord(c, "size"):
			s.Kind = computed.ContainerSize
		case isWord(c, kwInlineSize):
			s.Kind = computed.ContainerInlineSize
		case isWord(c, kwScrollState):
			s.ScrollState = true
		}
	}

	return s, len(v) > 0
}

// readIntrinsicSize reads auto, then none or a length.
func readIntrinsicSize(v []Component) (values.IntrinsicSize, bool) {
	var s values.IntrinsicSize
	if len(v) > 0 && isWord(v[0], kwAuto) {
		s.Auto = true
		v = v[1:]
	}
	if len(v) == 0 {
		return s, false
	}
	if isWord(v[0], kwNone) {
		s.None = true

		return s, true
	}
	length, ok := readLength(v[0])
	s.Length = length

	return s, ok
}

// readClipMargin reads the box and the length of an overflow-clip-margin.
func readClipMargin(v []Component) (values.Clipping, bool) {
	box, length, err := clipMarginParts(v)
	if err != nil {
		return values.Clipping{}, false
	}
	var s values.Clipping
	if box != nil {
		s.Box = clipBoxes[strings.ToLower(box.Text)]
	}
	if length == nil {
		return s, true
	}
	s.Length, s.Sized = readLength(*length)
	if !s.Sized {
		return s, false
	}

	return s, true
}

// readScrollbarColour reads auto, or two colours.
func readScrollbarColour(v []Component) (values.ScrollbarColour, bool) {
	if len(v) != 2 {
		return values.ScrollbarColour{}, len(v) == 1
	}
	read := readColourValue(false)
	thumb, okThumb := read(v[0])
	track, okTrack := read(v[1])

	return values.ScrollbarColour{Coloured: true, Thumb: thumb, Track: track}, okThumb && okTrack
}

//nolint:gochecknoglobals // the edges' percentages
var originEdges = map[string]float64{kwLeft: 0, kwTop: 0, kwCenter: 50, kwRight: 100, kwBottom: 100}

// originEdge is one value of an origin: an edge word as its percentage,
// else a length.
func originEdge(c Component) (specifiedLength, bool) {
	if c.Kind == Ident {
		percent, ok := originEdges[strings.ToLower(c.Text)]

		return values.NewSize(computed.Fixed, values.Pct(percent)), ok
	}

	return readLength(c)
}

// readOrigin reads one or two values of an origin, a y edge first or an x
// edge second turned round, then its depth.
func readOrigin(v []Component) (values.Origin, bool) {
	v = items(v)
	half := values.NewSize(computed.Fixed, values.Pct(50))
	s := values.Origin{X: half, Y: half}
	switch len(v) {
	case 0:
		return s, false
	case 1:
		at, ok := originEdge(v[0])
		if isWord(v[0], kwTop, kwBottom) {
			s.Y = at
		} else {
			s.X = at
		}

		return s, ok
	}

	first, second := v[0], v[1]
	if isWord(first, kwTop, kwBottom) || isWord(second, kwLeft, kwRight) {
		first, second = second, first
	}
	var okX, okY bool
	s.X, okX = originEdge(first)
	s.Y, okY = originEdge(second)
	if len(v) < 3 {
		return s, okX && okY
	}
	var okZ bool
	s.Z, okZ = readLength(v[2])
	s.Depth = true

	return s, okX && okY && okZ
}

// readVisibility reads visibility's word.
func readVisibility(c Component) (values.Visibility, bool) {
	s := values.Visibility{Visible: isWord(c, kwVisible), Collapse: isWord(c, kwCollapse)}

	return s, s.Visible || s.Collapse || isWord(c, kwHidden)
}

// readZIndex reads auto or a whole number.
func readZIndex(c Component) (values.ZIndex, bool) {
	if isWord(c, kwAuto) {
		return values.ZIndex{Auto: true}, true
	}
	n, ok := readWhole(c)

	return values.ZIndex{N: n}, ok
}

// readBorderSpacing reads one or two lengths.
func readBorderSpacing(v []Component) (values.BorderSpacing, bool) {
	v = items(v)
	if len(v) == 0 {
		return values.BorderSpacing{}, false
	}
	horizontal, ok := readLength(v[0])
	s := values.BorderSpacing{horizontal, horizontal}
	if len(v) < 2 {
		return s, ok
	}
	var okVertical bool
	s[1], okVertical = readLength(v[1])

	return s, ok && okVertical
}

// alwaysWord reads whether a flag's one word is the one given.
func alwaysWord(word string) func(v []Component) bool {
	return func(v []Component) bool { return isWord(v[0], word) }
}
