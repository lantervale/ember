package properties

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// Logical names the physical property each logical one is in horizontal
// left-to-right lines, where a block's start is its top and an inline
// start its left. A logical declaration takes the place of the physical
// one its element's writing-mode and direction give it in the cascade
// (rules.Declaration.Flow), as in a browser. The shorthands of two sides
// (margin-inline…) are in Shorthands.
//
//nolint:gochecknoglobals,goconst // the logical properties' table
var Logical = func() map[string]string {
	m := map[string]string{
		"inline-size": "width", "block-size": "height",
		"min-inline-size": "min-width", "min-block-size": "min-height",
		"max-inline-size": "max-width", "max-block-size": "max-height",
		"inset-block-start": "top", "inset-block-end": "bottom",
		"inset-inline-start": "left", "inset-inline-end": "right",
		"overflow-inline": "overflow-x", "overflow-block": "overflow-y",
		"contain-intrinsic-inline-size": computed.PropContainIntrinsicWidth,
		"contain-intrinsic-block-size":  computed.PropContainIntrinsicHeight,
		"overscroll-behavior-inline":    computed.PropOverscrollX, "overscroll-behavior-block": computed.PropOverscrollY,
		"border-start-start-radius": "border-top-left-radius", "border-start-end-radius": "border-top-right-radius",
		"border-end-start-radius": "border-bottom-left-radius", "border-end-end-radius": "border-bottom-right-radius",
		"corner-start-start-shape": "corner-top-left-shape", "corner-start-end-shape": "corner-top-right-shape",
		"corner-end-start-shape": "corner-bottom-left-shape", "corner-end-end-shape": "corner-bottom-right-shape",
	}
	for side, physical := range map[string]string{
		"block-start": "top", "block-end": "bottom", "inline-start": "left", "inline-end": "right",
	} {
		m["margin-"+side] = "margin-" + physical
		m["padding-"+side] = "padding-" + physical
		m["border-"+side] = "border-" + physical
		m["scroll-padding-"+side] = "scroll-padding-" + physical
		m["scroll-margin-"+side] = "scroll-margin-" + physical
		for _, part := range []string{"width", "style", "color"} {
			m["border-"+side+"-"+part] = "border-" + physical + "-" + part
		}
	}
	return m
}()

// FlowShorthands are the shorthands of both inline sides, written as left
// then right, and of both block sides, written as top then bottom.
//
//nolint:gochecknoglobals // a fixed set
var FlowShorthands = func() map[string]bool {
	m := map[string]bool{
		computed.ShortPaddingInline:       true,
		computed.ShortMarginInline:        true,
		computed.ShortInsetInline:         true,
		computed.ShortScrollPaddingInline: true,
		computed.ShortScrollMarginInline:  true,
		computed.ShortPaddingBlock:        true,
		computed.ShortMarginBlock:         true,
		computed.ShortInsetBlock:          true,
		computed.ShortScrollPaddingBlock:  true,
		computed.ShortScrollMarginBlock:   true,
	}
	for name := range Shorthands {
		logicalCorners := strings.HasPrefix(name, "corner-block") || strings.HasPrefix(name, "corner-inline")
		if strings.HasPrefix(name, "border-inline") || strings.HasPrefix(name, "border-block") || logicalCorners {
			m[name] = true
		}
	}
	return m
}()

// horizontal reports whether the physical property name is of a left or
// a right side or corner.
func horizontal(name string) bool {
	return strings.Contains(name, "left") || strings.Contains(name, "right")
}

// Flow is what the physical property of a logical one depends on: an
// element's writing-mode and whether its direction is rtl.
type Flow struct {
	Mode computed.WritingMode
	RTL  bool
}

// FlowOf is the flow of the element whose style s is.
func FlowOf(s *computed.Computed) Flow { return Flow{Mode: s.Mode, RTL: s.Dir == computed.RTL} }

// Physical is the property a logical declaration stands for in f, name
// being the one it stands for in horizontal left-to-right lines.
func (f Flow) Physical(name string) string {
	if as, ok := flowNames[f][name]; ok {
		return as
	}
	return name
}

// Written is the inverse of Physical: the name, in horizontal
// left-to-right lines, of a logical declaration standing for name in f;
// the longhand whose value a shorthand's expansion holds for it.
func (f Flow) Written(name string) string {
	if as, ok := flowWritten[f][name]; ok {
		return as
	}
	return name
}

// Place is the longhand d gives its value to in f, name being one it names.
func (f Flow) Place(name string, d *rules.Declaration) string {
	if !d.Flow() {
		return name
	}
	return f.Physical(name)
}

// Key is the longhand of d's expansion holding what d gives name in f.
func (f Flow) Key(name string, d *rules.Declaration) string {
	if !d.Flow() {
		return name
	}
	return f.Written(name)
}

// sides are the physical sides block-start, block-end, inline-start and
// inline-end stand on in f.
func (f Flow) sides() [4]string {
	is, ie := "left", "right"
	if f.Mode.Vertical() {
		is, ie = "top", "bottom"
		if f.Mode.Upward() {
			is, ie = ie, is
		}
	}
	if f.RTL {
		is, ie = ie, is
	}
	switch {
	case !f.Mode.Vertical():
		return [4]string{"top", "bottom", is, ie}
	case f.Mode.BlockFromRight():
		return [4]string{"right", "left", is, ie}
	}
	return [4]string{"left", "right", is, ie}
}

//nolint:gochecknoglobals // a fixed set
var axisSwaps = map[string]string{
	"width": "height", "height": "width", "min-width": "min-height", "min-height": "min-width",
	"max-width": "max-height", "max-height": "max-width", "overflow-x": "overflow-y", "overflow-y": "overflow-x",
	computed.PropOverscrollX: computed.PropOverscrollY, computed.PropOverscrollY: computed.PropOverscrollX,
}

// flowName is name, a property of a side, a corner or an axis as
// horizontal left-to-right lines have it, in f.
func flowName(f Flow, name string) string {
	if f.Mode.Vertical() {
		if as, ok := axisSwaps[name]; ok {
			return as
		}
	}
	side := f.sides()
	to := map[string]string{"top": side[0], "bottom": side[1], "left": side[2], "right": side[3]}
	parts := strings.Split(name, "-")
	var turned []int
	for i, p := range parts {
		if as, ok := to[p]; ok {
			parts[i] = as
			turned = append(turned, i)
		}
	}
	if len(turned) == 2 && horizontal(parts[turned[0]]) {
		// a corner is named by its top or bottom side first
		parts[turned[0]], parts[turned[1]] = parts[turned[1]], parts[turned[0]]
	}
	return strings.Join(parts, "-")
}

// flowNames and flowWritten are Flow's Physical and Written over every
// property ui knows, for each flow.
//
//nolint:gochecknoglobals // derived from the properties
var flowNames, flowWritten = func() (map[Flow]map[string]string, map[Flow]map[string]string) {
	names, written := map[Flow]map[string]string{}, map[Flow]map[string]string{}
	for mode := computed.HorizontalTB; mode <= computed.SidewaysLR; mode++ {
		for _, rtl := range []bool{false, true} {
			f := Flow{Mode: mode, RTL: rtl}
			to, from := map[string]string{}, map[string]string{}
			add := func(name string) {
				if as := flowName(f, name); as != name {
					to[name], from[as] = as, name
				}
			}
			for name := range Known {
				add(name)
			}
			for name := range Shorthands {
				add(name)
			}
			names[f], written[f] = to, from
		}
	}
	return names, written
}()

// Physical is the property name stands for in f: a logical one's
// physical one.
func Physical(name string, f Flow) string {
	as, ok := Logical[name]
	if !ok {
		return name
	}
	return f.Physical(as)
}
