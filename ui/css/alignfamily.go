//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// describedAlign is an alignment longhand described in three parts: its language
// the alignment its words name (readalign.go: align-content's, the
// self-alignments' or justify-content's reading); resolved as it is, since an
// alignment needs nothing of the element; stored in the field get reads,
// flipping halfway when animated. The six alignment longhands of the table
// are one (alignField, selfAlignField, justifyContentField).
func describedAlign(
	get func(*computed.Computed) *computed.Align,
) described[computed.Align, computed.Align] {
	resolve := func(_ *ctx, a computed.Align) computed.Align { return a }

	return described[computed.Align, computed.Align]{
		resolve: resolve,
		store:   get,
		how:     flips[computed.Align](),
	}
}
