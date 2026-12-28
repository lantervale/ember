//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// Which elements an :nth-child(… of S) matches, how it is written back and
// which are refused, held to Chrome.
func TestNthChildOfASelectorIsChromes(t *testing.T) {
	asked := []string{
		":nth-child(2 of .a)", ":nth-child(odd of .a)", ":nth-child(even of .a, .b)", ":nth-child(-n+2 of :not(.a))",
		":nth-last-child(1 of .a)", ":nth-last-child(2n+1 of li.b)", ":nth-child(1 of ul > .b)",
		":nth-child(2 of .a + li)", ":nth-child(1 of :nth-child(even of .a))", "li:nth-child(1 of *)",
		".b:nth-child(1 of .a)", ":nth-child(1 of :has(b))", ":not(:nth-child(odd of .a))",
		":is(:nth-child(1 of .b), :nth-last-child(1 of .b))", ":nth-child(2 of .none, .b)", ":nth-child(n of .a) b",
		":NTH-CHILD( 2N + 1 of .a , .b )", ":nth-child(1 OF .a)", ":nth-child(1 of.a)",
		":nth-child(1 of .a, ::before)", ":nth-child(1 of .a, ::part(x))",
		":nth-child(1 of)", ":nth-child(of .a)", ":nth-child(1 of .a,)", ":nth-child(1 of :bogus)",
		":nth-child(1 of ::before)", ":nth-child(1 .a)", ":nth-child(1 of > .a)", ":nth-of-type(1 of .a)",
		":nth-last-of-type(1 of .a)", ":nth-child(1 of .a of .b)", ":has(:nth-child(1 of :has(b)))",
	}
	d := usual.Document(css.CSS("li { width: 10px }"))
	list := html.Ul()
	var items []*ui.Node
	for i, class := range []string{"a", "b", "a b", "", "a", "b", "a b", "a", "", "b", "a"} {
		item := html.Li(ui.ID(fmt.Sprintf("i%d", i)), ui.Class(strings.Fields(class)...))
		if i%3 == 0 {
			item.Append(html.B(ui.Text("x")))
		}
		items = append(items, item)
		list.Append(item)
	}
	d.Body().Append(list)
	d.Layout(geom.V2(300, 300))

	given, err := json.Marshal(asked)
	require.NoError(t, err)
	found, err := uichrome.Eval(d, geom.V2(300, 300), fmt.Sprintf(`
		const sheet = document.head.appendChild(document.createElement("style")).sheet;
		const all = [...document.querySelectorAll("li, b")];
		const asked = %s.map(selector => {
			try { sheet.insertRule(selector + "{}", 0); } catch { return {text: "", on: []}; }
			const text = sheet.cssRules[0].selectorText;
			return {text, on: all.map((n, i) => n.matches(selector) ? i : -1).filter(i => i >= 0)};
		});
		return asked;`, given))
	require.NoError(t, err)
	var chrome []struct {
		Text string `json:"text"`
		On   []int  `json:"on"`
	}
	require.NoError(t, json.Unmarshal(found, &chrome))
	require.Len(t, chrome, len(asked))

	var all []*ui.Node
	for _, item := range items {
		all = append(all, item)
		all = append(all, item.Children()...)
	}
	for i, selector := range asked {
		on := []int{}
		written := ""
		parsed, refused := css.ParseSelectors(selector)
		if refused == nil {
			written = css.SelectorText(parsed[0])
		}
		for k, n := range all {
			if slices.ContainsFunc(parsed, func(s css.Selector) bool { return s.Matches(n) }) {
				on = append(on, k)
			}
		}

		assert.Equal(t, chrome[i].Text, written, "%s, written back", selector)
		assert.Equal(t, chrome[i].On, on, "%s", selector)
	}
}
