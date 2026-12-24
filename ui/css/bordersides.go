//ember:token-free
package css

import (
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// resolveBorderStyle is s as computed: a keyword needs nothing of the element.
func (*ctx) resolveBorderStyle(s values.BorderStyle) values.BorderStyle {
	return s
}

// describedBorderStyle is the border style of one side, a flagged family: the
// style and its hidden mark stored side by side, inherited together, flipping
// halfway when animated, as the entry did.
func describedBorderStyle(side int) describedFlagged[values.BorderStyle, values.BorderStyle] {
	style := func(c *computed.Computed) *computed.BorderStyle { return sideOf(&c.BorderStyle, side) }
	hidden := func(c *computed.Computed) *bool { return sideOf(&c.BorderHidden, side) }

	return describedFlagged[values.BorderStyle, values.BorderStyle]{
		resolve: (*ctx).resolveBorderStyle,
		store: func(c *computed.Computed, v values.BorderStyle) {
			*style(c) = v.Style
			*hidden(c) = v.Hidden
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
	style := describedBorderStyle(side).lateProp(reads(one(readBorderStyle)))

	return map[string]prop{
		"border-" + name + "-width": width,
		"border-" + name + "-style": style,
	}
}
