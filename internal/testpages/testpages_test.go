package testpages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/testpages"
)

func TestAPageIsBuiltWithoutItsScriptsAndSheets(t *testing.T) {
	t.Parallel()
	const page = `<!DOCTYPE html><html lang="en"><head>
<style>p { color: red }</style><script>let x = 1</script></head>
<body><!-- a comment --><p class="lead">Text <b>bold</b></p><custom-card></custom-card>
<style>b { color: blue }</style></body></html>`

	root, sheets := testpages.Built(t, page)

	assert.Equal(t, []string{"p { color: red }", "b { color: blue }"}, sheets)
	assert.Equal(t, dom.HTML, dom.TagOf(root))
	lang, _ := root.Attr("lang")
	assert.Equal(t, "en", lang)
	var names []string
	dom.Walk(root, func(n *dom.Node) bool {
		if !n.IsText() {
			names = append(names, n.TagName())
		}

		return true
	})
	assert.Equal(t, []string{"html", "head", "body", "p", "b", "custom-card"}, names)
	assert.Equal(t, len(names), testpages.ElementCount(root))
}

func TestThePagesKeepTheirSize(t *testing.T) {
	t.Parallel()
	article, _ := testpages.Article(60)
	pages := map[string]struct {
		text     string
		elements int
	}{
		"the article":            {article, 5628},
		"the design tokens":      {testpages.TokenPage(400, false), 5203},
		"the page of attributes": {testpages.HintedPage(500), 5505},
	}

	for name, page := range pages {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, _ := testpages.Built(t, page.text)

			assert.Equal(t, page.elements, testpages.ElementCount(root))
		})
	}
}
