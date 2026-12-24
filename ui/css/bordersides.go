package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// specifiedBorderStyle is a border-*-style as declared: the style, and
// whether its word was hidden, which draws as none but wins where a table
// collapses its borders.
type specifiedBorderStyle struct {
	style  computed.BorderStyle
	hidden bool
}

// readBorderStyle reads a border-*-style: the style its word names, false for
// a word that is none.
func readBorderStyle(c Component) (specifiedBorderStyle, bool) {
	style, ok := borderStyles[strings.ToLower(c.Text)]

	return specifiedBorderStyle{style: style, hidden: isWord(c, kwHidden)}, ok
}

// resolveBorderStyle is s as computed: a keyword needs nothing of the element.
func (*ctx) resolveBorderStyle(s specifiedBorderStyle) specifiedBorderStyle {
	return s
}

// describedBorderStyle is the border style of one side, a flagged family: the
// style and its hidden mark stored side by side, inherited together, flipping
// halfway when animated, as the entry did.
func describedBorderStyle(side int) describedFlagged[specifiedBorderStyle, specifiedBorderStyle] {
	style := func(c *computed.Computed) *computed.BorderStyle { return sideOf(&c.BorderStyle, side) }
	hidden := func(c *computed.Computed) *bool { return sideOf(&c.BorderHidden, side) }

	return describedFlagged[specifiedBorderStyle, specifiedBorderStyle]{
		read:    one(readBorderStyle),
		resolve: (*ctx).resolveBorderStyle,
		store: func(c *computed.Computed, v specifiedBorderStyle) {
			*style(c) = v.style
			*hidden(c) = v.hidden
		},
		inherit: func(dst, src *computed.Computed) {
			*style(dst) = *style(src)
			*hidden(dst) = *hidden(src)
		},
		anim: anim{kind: discrete},
	}
}

// borderSideProps is border-<name>-width and border-<name>-style of the side,
// described: the width read as outline-width is (readWidth), in pixels on the element, the
// style read as its word with its hidden mark.
func borderSideProps(side int, name string) map[string]prop {
	width := onElement(
		func(c *computed.Computed) *float32 { return sideOf(&c.BorderWidth, side) },
		one(readWidth),
		(*ctx).resolveWidth,
		widths,
	)
	style := describedBorderStyle(side).lateProp()

	return map[string]prop{
		"border-" + name + "-width": width,
		"border-" + name + "-style": style,
	}
}
