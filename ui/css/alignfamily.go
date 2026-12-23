package css

import "github.com/lantervale/ember/ui/internal/computed"

// describedAlign is an alignment longhand described in three parts: read as
// the alignment its words name, by read (readalign.go: align-content's, the
// self-alignments' or justify-content's reading); resolved as it is, since an
// alignment needs nothing of the element; stored in the field get reads,
// flipping halfway when animated. The six alignment longhands of the table
// are one (alignField, selfAlignField, justifyContentField).
func describedAlign(
	get func(*computed.Computed) *computed.Align,
	read func(v []Component) (computed.Align, bool),
) described[computed.Align, computed.Align] {
	resolve := func(_ *ctx, a computed.Align) computed.Align { return a }

	return described[computed.Align, computed.Align]{
		read:    read,
		resolve: resolve,
		store:   get,
		how:     flips[computed.Align](),
	}
}
