package css

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/ui/internal/defaultlook"
)

// setting is what a rule gives one longhand.
type setting struct {
	value     any
	keyword   rules.Keyword
	flow      bool
	important bool
}

// sameRule is what counts of a rule, whether it was written in Go or in CSS.
type sameRule struct {
	selectors []string
	weights   []selectors.Specificity
	media     []string
	settings  map[string]setting
}

// The default look written in Go is that of the CSS it was written from, kept in
// testdata: the same selectors with the same weights, giving the same longhands the
// same values, in the same order.
func TestTheDefaultLookIsThatOfItsSheet(t *testing.T) {
	const family = 1
	plain, browser := writtenLook(t, "default.css"), writtenLook(t, "browser.css")
	both := append(append([]sameRule{}, plain...), browser...)

	tests := map[string]struct {
		sheet *Sheet
		want  []sameRule
	}{
		"a game's":                         {defaultlook.Of(false, false), plain},
		"a browser's":                      {defaultlook.Of(true, false), both},
		"a game's of its own family":       {defaultlook.Of(false, true), plain[family:]},
		"a browser's of its own family":    {defaultlook.Of(true, true), both[family:]},
		"a game's, written and read again": {parsed(t, Default()), plain},
		"the browser's part, read again":   {parsed(t, BrowserDefault()), browser},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := rulesOf(t, test.sheet)

			require.Len(t, got, len(test.want))
			for i, want := range test.want {
				assert.Equal(t, want, got[i])
			}
		})
	}
}

// Every element of the default look has the computed values of the CSS, as a page's
// script reads them.
func TestEveryElementsComputedValuesAreThoseOfTheSheet(t *testing.T) {
	inGo := defaultlook.Of(true, false)
	inText := parsed(t, lookText(t, "default.css")+lookText(t, "browser.css"))
	inText.Hints = inGo.Hints

	for tag := dom.HTML; tag.String() != ""; tag++ {
		t.Run(tag.String(), func(t *testing.T) {
			assert.Equal(t, lookComputed(inText, tag), lookComputed(inGo, tag))
		})
	}
}

// Every element of the default look declares what the CSS does, a shorthand as one:
// a copy writes it on the element (ember#1156). The elements still apart are
// listed with what keeps them so; one that comes to agree must leave the list.
func TestEveryElementDeclaresWhatTheSheetDoes(t *testing.T) {
	stillApart := map[string]string{
		"html":     "user-select is auto in the text and initial, the same, in Go; Chrome has no such rule",
		"button":   "the fold's text side keeps background: none whole beside the later background-color (ember#1171)",
		"input":    "the fold's text side keeps background: none whole beside the later background-color (ember#1171)",
		"select":   "the fold's text side keeps background: none whole beside the later background-color (ember#1171)",
		"textarea": "the fold's text side keeps background: none whole beside the later background-color (ember#1171)",
	}
	inGo := defaultlook.Of(true, false)
	inText := parsed(t, lookText(t, "default.css")+lookText(t, "browser.css"))
	inText.Hints = inGo.Hints

	for tag := dom.HTML; tag.String() != ""; tag++ {
		t.Run(tag.String(), func(t *testing.T) {
			text, inGo := lookDeclared(inText, tag), lookDeclared(inGo, tag)
			if why, apart := stillApart[tag.String()]; apart {
				assert.NotEqual(t, text, inGo, "agrees now: take it off the list (%s)", why)

				return
			}
			assert.Equal(t, text, inGo)
		})
	}
}

// Every rule of the default look declares what the CSS does, those of states and of
// pseudo-elements among them, which no element of a page shows at rest. Where the
// text side does not write a value as Chrome does, or Go says the same in other
// words (6px for left 6px, initial for auto, no direction for to bottom), inGoAs has what Go declares.
func TestEveryRuleDeclaresWhatTheSheetDoes(t *testing.T) {
	inGoAs := map[Declared]string{
		{Name: "border", Value: "0"}:                                "0px",
		{Name: "border", Value: "1px solid currentcolor"}:           "1px solid",
		{Name: "background-position", Value: "left 6px center"}:     "6px center",
		{Name: "outline", Value: "2px solid rgb(0, 117, 255)"}:      "rgb(0, 117, 255) solid 2px",
		{Name: "box-shadow", Value: "0 2px 6px rgba(0, 0, 0, 0.2)"}: "rgba(0, 0, 0, 0.2) 0px 2px 6px",
		{Name: "user-select", Value: "auto"}:                        "initial",
	}

	inGo := defaultlook.Of(true, false)
	inText := parsed(t, lookText(t, "default.css")+lookText(t, "browser.css"))
	require.Len(t, inGo.Rules, len(inText.Rules))

	for i := range inText.Rules {
		text, inGo := &inText.Rules[i].Rule, &inGo.Rules[i].Rule
		t.Run(selectorsWritten(text), func(t *testing.T) {
			want := ruleDeclared(text)
			for at, declared := range want {
				if value, given := inGoAs[declared]; given {
					want[at].Value = value
				}
				want[at].Value = quotedURL(want[at].Value)
				want[at].Value = strings.Replace(want[at].Value, "(to bottom, ", "(", 1)
			}

			assert.Equal(t, want, ruleDeclared(inGo))
		})
	}
}

// quotedURL is value with the address of a url() in quotes, as Chrome writes it.
func quotedURL(value string) string {
	address, isURL := strings.CutPrefix(value, "url(data:")
	if !isURL {
		return value
	}

	return `url("data:` + strings.TrimSuffix(address, ")") + `")`
}

// ruleDeclared is what r declares, a shorthand as one.
func ruleDeclared(r *rules.Rule) []Declared {
	declarations := r.Declarations()
	list := make([]*Declaration, len(declarations))
	for i := range declarations {
		list[i] = &declarations[i]
	}

	return DeclaredOf(list)
}

func selectorsWritten(r *rules.Rule) string {
	var written []string
	for _, selector := range r.Selectors() {
		written = append(written, selectorWritten(selector))
	}

	return strings.Join(written, ", ")
}

// lookDeclared are what the rules of the default look agent declare for an element
// of the tag.
func lookDeclared(agent *Sheet, tag dom.Tag) []Declared {
	element, tr := underTheLook(agent, tag)
	declared, _ := tr.Declared(element)

	return DeclaredOf(declared)
}

// lookComputed are the computed values of an element of the tag, open and right to
// left, under the default look agent. The font Go stands without its quotes, which a
// family written in Go has only where its name needs them.
func lookComputed(agent *Sheet, tag dom.Tag) map[string]string {
	element, tr := underTheLook(agent, tag)

	computed := map[string]string{}
	for _, property := range Inspect(tr.Element(element)).Computed() {
		computed[property.Name] = strings.ReplaceAll(property.Value, `"Go"`, "Go")
	}

	return computed
}

// underTheLook is an element of the tag, open and right to left, in a page styled by
// the default look agent, and the styles of that page.
func underTheLook(agent *Sheet, tag dom.Tag) (*dom.Node, *cascade.Transitions) {
	was := cascade.DefaultLookPlug
	cascade.DefaultLookPlug = func(cascade.LookAsked) *Sheet { return agent }
	defer func() { cascade.DefaultLookPlug = was }()

	element := attrs(dom.NewElement(tag), "dir", "rtl", "open", "")
	root := page(element)
	tr := cascade.NewTransitions()
	tr.BrowserSheets()
	tr.Compute(root, nil)

	return element, tr
}

func writtenLook(t *testing.T, file string) []sameRule {
	t.Helper()

	return rulesOf(t, parsed(t, lookText(t, file)))
}

func lookText(t *testing.T, file string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("..", "..", "internal", "agent", "testdata", file))
	require.NoError(t, err)

	return string(text)
}

func parsed(t *testing.T, text string) *Sheet {
	t.Helper()
	sheet, warns := Parse("look.css", text)
	require.Empty(t, warns)

	return sheet
}

func rulesOf(t *testing.T, sheet *Sheet) []sameRule {
	t.Helper()
	all := make([]sameRule, len(sheet.Rules))
	for i := range sheet.Rules {
		r := &sheet.Rules[i]
		same := sameRule{settings: map[string]setting{}}
		for _, sel := range r.Selectors() {
			same.selectors = append(same.selectors, selectorWritten(sel)+lookWritten(r.Look()))
			same.weights = append(same.weights, r.Weight(sel))
		}
		for _, at := range r.Media {
			same.media = append(same.media, sheet.Media[at].Written())
		}
		for _, d := range r.Declarations() {
			addSettings(t, same.settings, &d)
		}
		all[i] = same
	}

	return all
}

// addSettings adds what d gives each longhand it sets, over what it had: initial
// is the longhand's first value, which a shorthand in CSS gives those it leaves out.
func addSettings(t *testing.T, settings map[string]setting, d *Declaration) {
	t.Helper()
	for _, name := range properties.Longhands(d.Name()) {
		given := setting{keyword: d.Keyword(), flow: d.Flow(), important: d.Important()}
		initial, known := initialsRead()[name]
		switch {
		case given.keyword == rules.Initial && known:
			given.keyword, given.value = rules.NoKeyword, initial
		case given.keyword == rules.NoKeyword:
			given.value = valueFor(t, d, name)
		}
		settings[name] = given
	}
}

// valueFor is the value d gives the longhand name, read now where the cascade reads
// it on each element, as a logical property's.
func valueFor(t *testing.T, d *Declaration, name string) any {
	t.Helper()
	value, read := d.SpecifiedFor(name)
	if read {
		return value
	}

	require.NotNil(t, d.Source(), "%s of a rule in Go has no value", name)
	written := sourceOf(d).vals
	if name != d.Name() {
		written = items(sourceOf(d).longhands[name])
	}
	value, read = readLonghand(name, written)
	if read {
		return value
	}

	text := join(written)
	require.NotEmpty(t, text, "%s of %s", name, declarationText(d))

	return text
}
