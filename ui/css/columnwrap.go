//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// column-wrap, written from the style it shows while an animation flips
// it.

var _ = writes("column-wrap", columnWrapText, whileMoving)

//nolint:gochecknoglobals // lookup tables
var (
	columnWraps = map[string]computed.ColumnWrap{
		kwAuto: computed.ColumnWrapAuto, kwNowrap: computed.ColumnWrapNowrap, kwWrap: computed.ColumnWrapWrap,
	}
	columnWrapNames = map[computed.ColumnWrap]string{
		computed.ColumnWrapAuto: kwAuto, computed.ColumnWrapNowrap: kwNowrap, computed.ColumnWrapWrap: kwWrap,
	}
)

func columnWrapText(s *computed.Computed) string { return columnWrapNames[s.ColumnWrap] }
