package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propTextAlignLast = "text-align-last"
	propTextJustify   = "text-justify"
)

var (
	_ = writes(propTextAlignLast, func(s *computed.Computed) string { return s.AlignLast }, always)
	_ = writes(propTextJustify, func(s *computed.Computed) string { return s.Justify }, always)
)

//nolint:gochecknoglobals // the keywords of text-align-last and text-justify
var (
	alignLastWords = []string{kwAuto, kwStart, kwEnd, kwLeft, kwRight, kwCenter, kwJustify, "match-parent"}
	justifyWords   = []string{kwAuto, kwNone, "inter-word", "inter-character", "distribute"}
)

// lowerKeyword is a keyword's computed value: itself, in lower case.
func lowerKeyword(_ *ctx, v []Component) string {
	return strings.ToLower(v[0].Text)
}

// justifyOf is text-justify's computed value: distribute, its old name,
// is inter-character.
func justifyOf(x *ctx, v []Component) string {
	word := lowerKeyword(x, v)
	if word == "distribute" {
		return "inter-character"
	}

	return word
}
