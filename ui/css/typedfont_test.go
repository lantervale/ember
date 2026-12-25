package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// fontKeywords are the keywords of the cascade the font shorthand is given in Go,
// by the text of each.
func fontKeywords() map[string]style.Group {
	return map[string]style.Group{
		"inherit":      style.Font(style.Inherit),
		"initial":      style.Font(style.Initial),
		"unset":        style.Font(style.Unset),
		"revert":       style.Font(style.Revert),
		"revert-layer": style.Font(style.RevertLayer),
	}
}

// A font given a keyword in Go is every longhand its text gives, each with that
// keyword, and is written as those longhands, and computes as its text does.
func TestAFontGivenAKeywordInGoIsTheLonghandsOfItsText(t *testing.T) {
	t.Parallel()

	for keyword, group := range fontKeywords() {
		t.Run(keyword, func(t *testing.T) {
			t.Parallel()
			written, warns := css.ParseInline("font: " + keyword)
			require.Empty(t, warns)
			require.Len(t, group, len(written))

			for i, declaration := range group {
				assert.Equal(t, written[i].Name(), declaration.Name())
				assert.Equal(t, written[i].Keyword(), declaration.Keyword())
				assert.Equal(t, written[i].MayInherit(), declaration.MayInherit())

				said, err := css.RuleText(style.Rule(selector.Any(), declaration))
				require.NoError(t, err)
				assert.Equal(t, "* { "+declaration.Name()+": "+keyword+"; }", said)
			}

			inGo, _ := cascade.SheetOf("item", style.Rule(selector.Tag("p"), group))
			inText, _ := css.Parse("item", "p { font: "+keyword+"; }")
			for _, declaration := range group {
				name := declaration.Name()
				assert.Equal(t, computedUnder(inText, name), computedUnder(inGo, name), name)
			}
		})
	}
}
