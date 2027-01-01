package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// The units of a font in a keyframe, em, ch, lh, are of the font the element shows, as in
// Chrome: at half of a move of font-size from 10px to 20px an em is 15px in every keyframe.
// Where the animations of an element move its font, the declarations of a keyframe are
// worked out in three groups, each under what the ones before it show.

// fontGroup is which longhands show what those of a group are worked out under.
type fontGroup int

const (
	// ofFont are the font's own, under the parent's font.
	ofFont fontGroup = iota
	// ofLine is line-height, under the font the element shows.
	ofLine
	// ofRest are the others, under that font and its line height.
	ofRest
	fontGroups
)

//nolint:gochecknoglobals // derived from the properties
var (
	sizeIndex = properties.Index[computed.PropFontSize]
	lineIndex = properties.Index[computed.PropLineHeight]
)

func fontGroupOf(name string) fontGroup {
	index, known := properties.Index[name]
	switch {
	case known && index <= sizeIndex:
		return ofFont
	case known && index == lineIndex:
		return ofLine
	}

	return ofRest
}

// shownFont is what the animations of an element have its font and line height show, by the
// longhand: none where they move neither.
type shownFont []override

// shownFontOf is the font n shows where a keyframe of running moves it.
func shownFontOf(n *dom.Node, running []*animation) shownFont {
	var font shownFont
	shown := dom.Data(n).Style
	for _, an := range running {
		an.declares(func(d *rules.Declaration) bool {
			for _, name := range properties.Longhands(d.Name()) {
				if fontGroupOf(name) == ofRest {
					continue
				}
				index := properties.Index[name]
				known := slices.ContainsFunc(font, func(o override) bool { return o.index == index })
				if !known {
					font = append(font, override{index: index, src: shown})
				}
			}

			return false
		})
	}

	return font
}

// under is what of the font the longhands of group are worked out under.
func (f shownFont) under(group fontGroup) []override {
	switch group {
	case ofFont:
		return nil
	case ofLine:
		end := slices.IndexFunc(f, func(o override) bool { return o.index == lineIndex })
		if end < 0 {
			return f
		}

		return slices.Delete(slices.Clone(f), end, end+1)
	case ofRest, fontGroups:
	}

	return f
}

// keyframeStyles are the styles the declarations of a keyframe work out, by the group of
// the longhands read from each, worked out as they are asked for, with the frame of each.
type keyframeStyles struct {
	font   shownFont
	work   func(font []override) (*computed.Computed, *frame)
	styles [fontGroups]*computed.Computed
	frames [fontGroups]*frame
}

// of is the style to read the longhand name from, and what it was worked out of.
func (k *keyframeStyles) of(name string) (*computed.Computed, *frame) {
	group := ofFont
	if len(k.font) > 0 {
		group = fontGroupOf(name)
	}
	if k.styles[group] == nil {
		k.styles[group], k.frames[group] = k.work(k.font.under(group))
	}

	return k.styles[group], k.frames[group]
}

// movesUnits reports whether o sets what the values of other longhands are worked out by: a
// custom property, the font or the line height.
func (o override) movesUnits() bool {
	return o.custom != "" || o.does == 0 && o.index <= lineIndex
}
