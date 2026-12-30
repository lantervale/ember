//go:build chrome

package css_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// randomRules writes rules of random selectors, lists that hold nothing or nothing valid among them.
type randomRules struct{ random *rand.Rand }

func (r randomRules) one(of ...string) string { return of[r.random.IntN(len(of))] }

// list is what a pseudo-class is given, none and invalid ones included.
func (r randomRules) list(depth int) string {
	parts := make([]string, r.random.IntN(4))
	for i := range parts {
		if r.random.IntN(3) == 0 {
			parts[i] = r.one("", " ", "/**/", ":bogus", "::before", ".a::after", ".a >", "> .a", "1", "no|p", "|b", "&")
		} else {
			parts[i] = r.complex(depth - 1)
		}
	}

	return strings.Join(parts, ",")
}

func (r randomRules) compound(depth int) string {
	of := r.one("", "", "*", "p", "b", "div", "#i")
	simple := of + r.one("", ".a", ".b", ".c", "[title]", ":first-of-type", ":empty")
	if depth <= 0 || simple != "" && r.random.IntN(2) == 0 {
		return cmp.Or(simple, ".a")
	}

	holds := r.one(":is(", ":is(", ":where(", ":where(", ":not(", ":has(", ":nth-child(odd of ")
	list := r.list(depth)
	if strings.HasPrefix(holds, ":nth") && strings.Contains(list, "::") {
		// Chrome takes a pseudo-element here but not everywhere, and ember does everywhere.
		list = ".b"
	}

	return simple + holds + list + ")" + r.one("", "", ".b", ":not(.c)")
}

func (r randomRules) complex(depth int) string {
	s := r.compound(depth)
	for range r.random.IntN(3) {
		s += r.one(" ", " > ", " + ", " ~ ") + r.compound(depth)
	}

	return s
}

// rule is a rule that sets declared: by itself, nested in another, in a scope or behind a question.
func (r randomRules) rule(declared string) string {
	body := " { " + declared + " }"
	switch r.random.IntN(8) {
	case 0:
		return r.complex(2) + " { " + r.one("", "& ", "&", "> ", "+ ") + r.complex(1) + body + " }"
	case 1:
		return r.complex(1) + " { " + r.complex(1) + ", &" + body + " }"
	case 2:
		return "@scope (" + r.complex(1) + ") { " + r.complex(1) + body + " }"
	case 3:
		return "@scope (.a) to (" + r.complex(1) + ") { " + r.complex(1) + body + " }"
	case 4:
		return "@supports selector(" + r.complex(2) + ") { .b" + body + " }"
	}

	return r.complex(2) + r.one("", "", ", "+r.complex(1)) + body
}

// matchingPage has the elements that random selectors are tried on.
func matchingPage() *ui.Document {
	d := usual.Document(ui.BrowserSheets())
	d.Body().Append(
		html.Div(
			ui.ID("i"),
			ui.Class("a"),
			html.P(
				ui.Class("b"),
				html.B(ui.Class("a", "c"), ui.Text("x")),
				html.B(),
			),
			html.P(ui.Class("a", "b"), ui.Attr("title", "t")),
			html.Div(
				ui.Class("c"),
				html.P(ui.Class("a"), html.B(ui.Class("b"))),
			),
		),
		html.P(
			ui.Class("c"),
			html.B(ui.Attr("title", "u"), ui.Class("a", "b", "c")),
		),
		html.Div(
			html.Div(
				ui.Class("b"),
				html.P(html.B(ui.Text("y"))),
			),
		),
	)

	return d
}

// elementsIn are the elements under n, in the order of the page.
func elementsIn(n *ui.Node) []*ui.Node {
	var all []*ui.Node
	for _, child := range n.Children() {
		if !child.IsText() {
			all = append(all, child)
			all = append(all, elementsIn(child)...)
		}
	}

	return all
}

// rulesOn are the rules that style n, by their numbers.
func rulesOn(d *ui.Document, n *ui.Node) []int {
	on := []int{}
	for _, property := range css.ComputedStyle(d, n) {
		number, ours := strings.CutPrefix(property.Name, "--r")
		if !ours || property.Value == "" {
			continue
		}
		if i, err := strconv.Atoi(number); err == nil {
			on = append(on, i)
		}
	}
	slices.Sort(on)

	return on
}

// TestRandomSelectorsMatchWhatChromeMatches asks Chrome which elements rules of random selectors
// style. The other random pages hold ember to itself, and miss what it reads wrong each time, as it
// did an empty :is() (#2158).
func TestRandomSelectorsMatchWhatChromeMatches(t *testing.T) {
	const rules = 1500
	r := randomRules{rand.New(rand.NewPCG(20, 26))}
	written := make([]string, rules)
	var sheet strings.Builder
	for i := range written {
		name := fmt.Sprintf("--r%d", i)
		written[i] = r.rule(name + ": 1")
		sheet.WriteString("@property " + name + " { syntax: \"*\"; inherits: false }\n")
		sheet.WriteString(written[i] + "\n")
	}

	d := matchingPage()
	given, err := json.Marshal(sheet.String())
	require.NoError(t, err)
	size := geom.V2(300, 300)
	found, err := uichrome.Eval(d, size, fmt.Sprintf(`
		const sheet = document.head.appendChild(document.createElement("style"));
		sheet.textContent = %s;
		const rules = Array.from({length: %d}, (_, i) => i);
		return [...document.body.querySelectorAll("*")].map(n => {
			const style = getComputedStyle(n);
			return rules.filter(i => style.getPropertyValue("--r" + i) !== "");
		});`, given, rules))
	require.NoError(t, err)
	var chrome [][]int
	require.NoError(t, json.Unmarshal(found, &chrome))

	css.AddSheet(d, sheet.String(), ui.AsBrowser())
	d.Layout(size)
	all := elementsIn(d.Body())
	require.Len(t, chrome, len(all))

	matched := 0
	for k, n := range all {
		matched += len(chrome[k])
		ours := rulesOn(d, n)
		for i, rule := range written {
			if inChrome := slices.Contains(chrome[k], i); inChrome != slices.Contains(ours, i) {
				t.Errorf("element %d, which Chrome matches %v:\n\t%s", k, inChrome, rule)
			}
		}
	}
	require.Greater(t, matched, rules/3, "the rules match too little to tell")
}
