package css //nolint:testpackage // reads computed styles off dom

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestLineBreakPicksItsRulesByTheLanguage(t *testing.T) {
	values := []string{"auto", "loose", "normal", "strict", "anywhere"}
	want := map[string][]computed.Strictness{
		"": {computed.StrictnessNormal, computed.StrictnessLoose, computed.StrictnessNormal, computed.StrictnessStrict,
			computed.StrictnessNormal},
		"ja-JP": {computed.StrictnessNormal, computed.StrictnessLooseCJK, computed.StrictnessNormalCJK,
			computed.StrictnessStrict,
			computed.StrictnessNormal},
		"zh-Hant": {computed.StrictnessNormalCJK, computed.StrictnessLooseCJK, computed.StrictnessNormalCJK,
			computed.StrictnessStrict, computed.StrictnessNormal},
		"KO": {computed.StrictnessNormal, computed.StrictnessLooseCJK, computed.StrictnessNormalCJK,
			computed.StrictnessNormal,
			computed.StrictnessNormal},
		"yue": {computed.StrictnessNormal, computed.StrictnessLoose, computed.StrictnessNormal, computed.StrictnessStrict,
			computed.StrictnessNormal},
	}
	for lang, strictness := range want {
		for i, v := range values {
			p := el(dom.P, "p")
			root := with(el(dom.Div, "root"), p)
			if lang != "" {
				root.SetAttr("lang", lang)
			}
			cascade.Compute(root, []*Sheet{sheet(t, "#p { line-break: "+v+"; }")})
			assert.Equal(t, strictness[i], styleOf(p).Strictness, "%s in %q", v, lang)
		}
	}
}

func TestALanguageChangedAboveRestylesHowLinesBreak(t *testing.T) {
	p := el(dom.P, "p")
	root := with(el(dom.Div, "root"), p)
	sheets := []*Sheet{sheet(t, "#p { line-break: loose; }")}
	clean := func(n *dom.Node) bool {
		dom.Data(n).Dirty = 0
		return true
	}
	cascade.Compute(root, sheets)
	root.Walk(clean)
	root.SetAttr("lang", "ja")
	cascade.Compute(root, sheets)
	assert.Equal(t, computed.StrictnessLooseCJK, styleOf(p).Strictness)
	root.Walk(clean)
	dom.SetLanguage(root, "zh")
	root.RemoveAttr("lang")
	cascade.Compute(root, sheets)
	assert.Equal(t, computed.StrictnessLooseCJK, styleOf(p).Strictness, "the Document's language")
}
