package css

import (
	"errors"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propTextTransform = "text-transform"
	kwFullWidth       = "full-width"
	kwFullSizeKana    = "full-size-kana"
	kwMathAuto        = "math-auto"
)

var (
	_ = writes(propTextTransform, func(s *computed.Computed) string { return s.TextTransform.String() }, always)
	_ = specifiedForm(propTextTransform, textTransformForm)
)

var errTextTransform = errors.New("expected none, math-auto, or capitalize, uppercase or lowercase with " +
	"full-width and full-size-kana, each once")

//nolint:gochecknoglobals // the cases text-transform names
var textCases = map[string]computed.TextCase{"capitalize": computed.Capitalize, "uppercase": computed.Uppercase,
	"lowercase": computed.Lowercase}

// readTextTransform reads none, math-auto, or a case, full-width and
// full-size-kana, each at most once, in any order.
func readTextTransform(v []Component) (computed.TextTransform, error) {
	given := items(v)
	if len(given) == 1 && isWord(given[0], kwNone, kwMathAuto) {
		if isWord(given[0], kwMathAuto) {
			return computed.TextTransform{Case: computed.MathAuto}, nil
		}
		return computed.TextTransform{}, nil
	}

	var tt computed.TextTransform
	for _, c := range given {
		word := lowerWord(c)
		textCase, isCase := textCases[word]
		switch {
		case c.Kind != Ident:
			return computed.TextTransform{}, errTextTransform
		case isCase && tt.Case == computed.NoTransform:
			tt.Case = textCase
		case word == kwFullWidth && !tt.FullWidth:
			tt.FullWidth = true
		case word == kwFullSizeKana && !tt.FullSizeKana:
			tt.FullSizeKana = true
		default:
			return computed.TextTransform{}, errTextTransform
		}
	}
	if tt == (computed.TextTransform{}) {
		return computed.TextTransform{}, errTextTransform
	}

	return tt, nil
}

func checkTextTransform(v []Component) error {
	_, err := readTextTransform(v)

	return err
}

// textTransformOf is text-transform's computed value.
func textTransformOf(_ *ctx, v []Component) computed.TextTransform {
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
