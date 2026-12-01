package css

import "github.com/lantervale/ember/ui/internal/style"

// column-wrap, written from the style it shows while an animation flips
// it.

var _ = writes("column-wrap", columnWrapText, whileMoving)

//nolint:gochecknoglobals // lookup tables
var (
	columnWraps = map[string]style.ColumnWrap{
		kwAuto: style.ColumnWrapAuto, kwNowrap: style.ColumnWrapNowrap, kwWrap: style.ColumnWrapWrap,
	}
	columnWrapNames = map[style.ColumnWrap]string{
		style.ColumnWrapAuto: kwAuto, style.ColumnWrapNowrap: kwNowrap, style.ColumnWrapWrap: kwWrap,
	}
)

func columnWrapText(s *style.Computed) string { return columnWrapNames[s.ColumnWrap] }
