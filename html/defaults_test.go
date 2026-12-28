package html_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// threeSets are the sets of a program that wants the whole look, in their order.
func threeSets() ui.DocumentOption {
	return ui.Defaults(html.Defaults(), kit.Base(), html.Controls())
}

// The three sets hold the rules of the whole look, each once, but for those of ui's own
// boxes, which a Document always has. Base is agent's here, as the tests
// inside ui read it: the kit's says the same in its own words, held to it below.
func TestTheSetsShareOutTheWholeLook(t *testing.T) {
	t.Parallel()
	whole := ruleTexts(t, agent.RootFamily(), agent.Default(), agent.BrowserDefault())
	defaults, controls := rules.SetOf(html.Defaults()), rules.SetOf(html.Controls())

	shared := ruleTexts(t,
		agent.Own(),
		defaults.Family,
		defaults.Runs,
		rules.SetOf(agent.Base()).Runs,
		controls.Runs,
		controls.Browsers,
	)

	assert.ElementsMatch(t, whole, shared)
	assert.Len(t, defaults.Hints, len(agent.Hints()))
}

func ruleTexts(t *testing.T, all ...[]rules.Run) []string {
	t.Helper()
	var texts []string
	for _, run := range slices.Concat(all...) {
		for _, rule := range run.Rules {
			text, err := css.RulesText(run.Media, []rules.Rule{rule})
			require.NoError(t, err)
			texts = append(texts, text)
		}
	}

	return texts
}

// The kit writes its base in its own words, and the tests inside ui read agent's.
func TestTheKitsBaseGivesTheLookOfAgents(t *testing.T) {
	t.Parallel()
	pageFont := ui.GenericFamilies(ui.Families{Initial: []string{"Go Mono"}})
	agents := ui.Defaults(html.Defaults(), agent.Base(), html.Controls())
	kinds := map[string][]ui.DocumentOption{
		"a game's":                      nil,
		"a page's":                      {ui.BrowserSheets()},
		"a game's of its own family":    {pageFont},
		"a page's of its own family":    {ui.BrowserSheets(), pageFont},
		"in the dark":                   {ui.BrowserSheets(), css.CSS(":root { color-scheme: dark }")},
		"where the colours are forced":  {ui.BrowserSheets(), ui.ForcedColors()},
		"with controls of no look":      {css.CSS("* { appearance: none }")},
		"with a select of its own look": {ui.BrowserSheets(), css.CSS("select { appearance: base-select }")},
	}

	for name, options := range kinds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fromAgent := sampler(append(slices.Clone(options), agents)...)
			fromKit := sampler(append(slices.Clone(options), threeSets())...)
			require.Greater(t, len(fromAgent.elements), 500)

			for name, element := range fromAgent.elements {
				want := computed(fromAgent.doc, element)
				got := computed(fromKit.doc, fromKit.elements[name])
				require.Equal(t, want, got, "%s", name)
			}
		})
	}
}

// samples are elements of a Document, by what they are.
type samples struct {
	doc      *ui.Document
	elements map[string]*ui.Node
}

// sampler is a Document of options with an element of every tag, in every state its
// look reads, laid out.
func sampler(options ...ui.DocumentOption) samples {
	s := samples{
		doc:      ui.NewDocument(options...),
		elements: map[string]*ui.Node{},
	}
	for tag := dom.Div; tag.String() != ""; tag++ {
		for _, attributes := range sampledAttributes(tag.String()) {
			s.add(tag, attributes)
		}
	}
	s.addNested()
	s.doc.Layout(geom.V2(800, 600))

	return s
}

func (s *samples) add(tag dom.Tag, attributes []string) {
	element := dom.NewElement(tag)
	for i := 0; i < len(attributes); i += 2 {
		element.SetAttr(attributes[i], attributes[i+1])
	}
	s.elements[fmt.Sprint(tag, attributes)] = element
	s.doc.Body().Append(element)
}

// addNested are the elements whose look reads what they stand in, in one order for every
// Document: a tree shares its line with the elements before it.
func (s *samples) addNested() {
	trees := map[string][]dom.Tag{
		"lists":    {dom.Ul, dom.Ol, dom.Menu, dom.Ul, dom.Li},
		"table":    {dom.Table, dom.Tbody, dom.Tr, dom.Td, dom.P},
		"heads":    {dom.Table, dom.Thead, dom.Tr, dom.Th},
		"choices":  {dom.Select, dom.Optgroup, dom.Option},
		"fields":   {dom.Fieldset, dom.Legend},
		"details":  {dom.Details, dom.Summary},
		"ruby":     {dom.Ruby, dom.Rt},
		"headings": {dom.Section, dom.Article, dom.H1},
		"code":     {dom.Pre, dom.Code, dom.Kbd},
	}
	for _, name := range slices.Sorted(maps.Keys(trees)) {
		parent := s.doc.Body()
		for depth, tag := range trees[name] {
			element := dom.NewElement(tag)
			s.elements[fmt.Sprint(name, depth, tag)] = element
			parent.Append(element)
			parent = element
		}
	}
}

func sampledAttributes(tag string) [][]string {
	all := [][]string{
		nil,
		{"hidden", ""},
		{"dir", "rtl"},
		{"dir", "auto"},
		{"open", ""},
		{"popover", ""},
		{"role", "menu"},
		{"disabled", ""},
		{"align", "center"},
		{"style", "font-size: 30px; letter-spacing: 2px"},
	}
	switch tag {
	case "input":
		for _, kind := range []string{
			"text", "search", "password", "number", "checkbox", "radio", "range", "color",
			"button", "submit", "reset", "file", "date", "hidden",
		} {
			all = append(all, []string{"type", kind}, []string{"type", kind, "disabled", ""})
		}
		all = append(all, []string{"type", "checkbox", "checked", ""}, []string{"type", "checkbox", "switch", ""})
	case "select":
		all = append(all, []string{"multiple", ""}, []string{"size", "4"})
	case "table":
		all = append(all, []string{"border", "1", "cellpadding", "4"})
	case "a":
		all = append(all, []string{"href", "#"})
	}

	return all
}

func computed(doc *ui.Document, element *ui.Node) string {
	var written strings.Builder
	for _, property := range css.ComputedStyle(doc, element) {
		fmt.Fprintf(&written, "%s: %s\n", property.Name, property.Value)
	}

	return written.String()
}

// A game that takes the look of bare controls must not grow a browser's behaviours.
func TestOnlyADocumentReadAsABrowsersHasABrowsersRules(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		options []ui.DocumentOption
		want    string
	}{
		"a game's": {nil, "border-box"},
		"a page's": {[]ui.DocumentOption{ui.BrowserSheets()}, "content-box"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			element := html.Div()
			doc := ui.NewDocument(append(test.options, threeSets())...)
			doc.Body().Append(element)
			doc.Layout(geom.V2(100, 100))

			sizing, _ := css.ComputedValue(doc, element, "box-sizing")

			assert.Equal(t, test.want, sizing)
		})
	}
}

func TestTheControlsBringABrowsersRulesToAPageAlone(t *testing.T) {
	t.Parallel()
	browsers := rules.SetOf(html.Controls()).Browsers
	require.NotEmpty(t, browsers)

	game := ui.NewDocument(ui.Defaults(html.Defaults(), html.Controls()))
	page := ui.NewDocument(ui.Defaults(html.Defaults(), html.Controls()), ui.BrowserSheets())

	assert.Len(t, page.DefaultSheets(), len(game.DefaultSheets())+1)
}

func TestABrowsersRulesStandAfterEverySet(t *testing.T) {
	t.Parallel()
	mine := style.Sheet("mine")

	page := ui.NewDocument(ui.Defaults(html.Defaults(), html.Controls(), mine), ui.BrowserSheets())

	sheets := page.DefaultSheets()
	last := len(sheets) - 1
	require.Positive(t, last)
	assert.Equal(t, "mine", sheets[last-1].Name)
	assert.Len(t, sheets[last].Rules, len(rules.SetOf(html.Controls()).Browsers[0].Rules))
}

func TestTheSetsSayNothingWrong(t *testing.T) {
	t.Parallel()

	doc := ui.NewDocument(threeSets(), ui.BrowserSheets())

	assert.Empty(t, doc.Warnings())
}
