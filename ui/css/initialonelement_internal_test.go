package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
)

// The engine holds these initial values as typed ones: each is the one the
// language reads of the initial value's text.
func TestAnInitialValueOfTheElementIsWhatTheLanguageReads(t *testing.T) {
	t.Parallel()
	var compared []string
	for _, name := range properties.Order {
		initial := properties.Known[name].Initial
		if initial != "currentcolor" && name != "color" {
			continue
		}
		byKeyword, byText := el(dom.P, "keyword"), el(dom.P, "text")
		root := page(byKeyword, byText)
		styles := sheet(t, `
p { color-scheme: dark; color: red; }
#keyword { `+name+`: initial; }
#text { `+name+`: `+initial+`; }`)

		cascade.Compute(root, []*Sheet{styles})

		assert.Empty(t, differing(styleOf(byText), styleOf(byKeyword)), name)
		compared = append(compared, name)
	}

	assert.Contains(t, compared, "color")
	assert.Contains(t, compared, "column-rule-color")
	assert.Contains(t, compared, "border-top-color")
}
