package css

import (
	"errors"

	"github.com/lantervale/ember/ui/internal/style"
)

const (
	propTextTransform = "text-transform"
	kwFullWidth       = "full-width"
	kwFullSizeKana    = "full-size-kana"
	kwMathAuto        = "math-auto"
)

var (
	_ = writes(propTextTransform, func(s *style.Computed) string { return s.TextTransform.String() }, always)
	_ = specifiedForm(propTextTransform, textTransformForm)
)

var errTextTransform = errors.New("expected none, math-auto, or capitalize, uppercase or lowercase with " +
	"full-width and full-size-kana, each once")

//nolint:gochecknoglobals // the cases text-transform names
var textCases = map[string]style.TextCase{"capitalize": style.Capitalize, "uppercase": style.Uppercase,
	"lowercase": style.Lowercase}

// readTextTransform reads none, math-auto, or a case, full-width and
// full-size-kana, each at most once, in any order.
func readTextTransform(v []Component) (style.TextTransform, error) {
	given := items(v)
	if len(given) == 1 && isWord(given[0], kwNone, kwMathAuto) {
		if isWord(given[0], kwMathAuto) {
			return style.TextTransform{Case: style.MathAuto}, nil
		}
		return style.TextTransform{}, nil
	}

	var tt style.TextTransform
	for _, c := range given {
		word := lowerWord(c)
		textCase, isCase := textCases[word]
		switch {
		case c.Kind != Ident:
			return style.TextTransform{}, errTextTransform
		case isCase && tt.Case == style.NoTransform:
			tt.Case = textCase
		case word == kwFullWidth && !tt.FullWidth:
			tt.FullWidth = true
		case word == kwFullSizeKana && !tt.FullSizeKana:
			tt.FullSizeKana = true
		default:
			return style.TextTransform{}, errTextTransform
		}
	}
	if tt == (style.TextTransform{}) {
		return style.TextTransform{}, errTextTransform
	}

	return tt, nil
}

func checkTextTransform(v []Component) error {
	_, err := readTextTransform(v)

	return err
}

// textTransformOf is text-transform's computed value.
func textTransformOf(_ *ctx, v []Component) style.TextTransform {
	tt, _ := readTextTransform(v)

	return tt
}

// textTransformForm is a specified text-transform as Chrome serializes
// it: the case, then full-width, then full-size-kana.
func textTransformForm(v []Component) string {
	tt, err := readTextTransform(v)
	if err != nil {
		return specified("", v)
	}

	return tt.String()
}
