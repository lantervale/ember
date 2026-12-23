//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/selectors"
)

// strictness is the rules Chrome breaks the element's lines by: those
// of line-break's value in its language, as ICU's locales have them.
// Chinese, Japanese and Korean take the CJK rules of normal and loose,
// Chinese those of normal for auto too, and Korean has no strict rules.
func (x *ctx) strictness() computed.Strictness {
	lang := ""
	if x.node != nil {
		lang, _, _ = strings.Cut(strings.ToLower(selectors.Language(x.node)), "-")
	}
	cjk := lang == "ja" || lang == "zh" || lang == "ko"
	switch x.c.LineBreak {
	case computed.LineBreakAuto:
		if lang == "zh" {
			return computed.StrictnessNormalCJK
		}
	case computed.LineBreakNormal:
		if cjk {
			return computed.StrictnessNormalCJK
		}
	case computed.LineBreakStrict:
		if lang != "ko" {
			return computed.StrictnessStrict
		}
	case computed.LineBreakLoose:
		if cjk {
			return computed.StrictnessLooseCJK
		}
		return computed.StrictnessLoose
	case computed.LineBreakAnywhere:
	}
	return computed.StrictnessNormal
}
