package style

import "github.com/lantervale/ember/internal/computed"

// CaptionPlace is what CaptionSide takes: where a table's caption stands.
type CaptionPlace = computed.CaptionSide

// The places of a caption.
const (
	CaptionTop    = computed.CaptionTop
	CaptionBottom = computed.CaptionBottom
)

// CaptionSideValue is what CaptionSide is given: a CaptionPlace, a keyword of the
// cascade, or a late value.
type CaptionSideValue interface {
	CaptionPlace | Keyword | *Late[CaptionPlace]
}

// CaptionSide is whether a table's caption stands above it or below.
//
//go:noinline
func CaptionSide[V CaptionSideValue](value V) Declaration {
	return declare[CaptionPlace]("caption-side", value)
}
