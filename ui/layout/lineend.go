package layout

import (
	"github.com/rivo/uniseg"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// endIsShaped reports whether Chrome shapes word k, the last of a line that breaks at the
// space after it, again without that space: where the block's alignment needs to know where
// the line ends, or where shaping the line's start again (started) took all of the word.
func (c *inlineContent) endIsShaped(k int, started bool) bool {
	return needsLineEnd(c.owner.st) || started && uniseg.GraphemeClusterCount(c.pieces[k].text) == 1
}

// needsLineEnd reports whether Chrome looks for the exact end of the lines of a block styled
// st to align them: left and start do not ask, whatever the direction.
func needsLineEnd(st *computed.Computed) bool {
	if atLineEnd(st.TextAlign) {
		return true
	}
	last, named := st.AlignLast.Side()

	return named && atLineEnd(last)
}

func atLineEnd(side computed.TextAlign) bool {
	switch side {
	case computed.End, computed.Center, computed.Right, computed.Justify, computed.BlockCenter, computed.BlockRight:
		return true
	case computed.Start, computed.Left, computed.BlockLeft:
	}

	return false
}

// spaceEndOf is what word k gains ending a line that breaks at the space after it, shaped
// without that space, which stays its context. gained is what it gained starting the
// line, 0 where it does not.
func (c *inlineContent) spaceEndOf(k int, gained float32) float32 {
	p := &c.pieces[k]
	fonts, ok := c.fonts.(box.WholeFonts)
	if !ok || !p.amid {
		return 0
	}
	trail, after := beside(c.pieces, k, 1, p.whole)
	if trail == "" {
		return 0
	}

	lead, before := beside(c.pieces, k, -1, p.whole)
	if gained != 0 {
		lead, before = "", before+lead
	}
	alone := fonts.AdvanceAmid(c.fontOf(p), unshown(p.text), lead, "", before, trail+after)

	return alone - p.shaped - gained
}
