package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

const (
	shortTextWrap     = "text-wrap"
	propTextWrapStyle = "text-wrap-style"
)

var (
	_ = writesShorthand(shortTextWrap, textWrapText)
	_ = specifiedForm(shortTextWrap, textWrapForm)
)

// textWrapText is a text-wrap of its mode and its style, in as few words as say them:
// the style alone where the lines wrap, the mode alone where the style is auto.
func textWrapText(v []string) string {
	mode, style := v[0], v[1]
	switch {
	case style == kwAuto:
		return mode
	case mode == kwWrap:
		return style
	default:
		return mode + " " + style
	}
}

// textWrapForm is a specified text-wrap as Chrome serializes it, from the longhands it
// sets.
func textWrapForm(v []Component) string {
	out := map[string][]Component{}
	if err := expandAnyOrder(properties.Shorthands[shortTextWrap], items(v), out); err != nil {
		return specified("", v)
	}

	mode, style := kwWrap, kwAuto
	if given, ok := out[computed.PropTextWrapMode]; ok {
		mode = lowerWord(given[0])
	}
	if given, ok := out[propTextWrapStyle]; ok {
		style = lowerWord(given[0])
	}

	return textWrapText([]string{mode, style})
}
