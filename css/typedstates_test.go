package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/selector"
)

// statesPage is a document with elements of every state, place and kind a
// pseudo-class tells apart, in the order of the tree.
func statesPage() []*dom.Node {
	page := dom.NewElement(dom.Div)
	dom.Data(page).SetRoot(true)
	page.SetAttr("lang", "en-GB")

	states := []dom.State{
		dom.Hover, dom.Active, dom.Focus, dom.FocusVisible, dom.FocusWithin, dom.Target, dom.Open, dom.Modal,
		dom.PopoverOpen, dom.Disabled, dom.Checked, dom.Indeterminate, dom.Default, dom.PlaceholderShown, dom.Valid,
		dom.Invalid, dom.UserValid, dom.UserInvalid, dom.InRange, dom.OutOfRange,
	}
	for _, state := range states {
		field := dom.NewElement(dom.Input)
		dom.SetState(field, state, true)
		page.Append(field)
	}

	needed := dom.NewElement(dom.Textarea)
	needed.SetAttr("required", "")
	fixed := dom.NewElement(dom.Input)
	fixed.SetAttr("readonly", "")
	waiting := dom.NewElement(dom.Progress)
	link := dom.NewElement(dom.A)
	link.SetAttr("href", "/")
	rows := dom.NewElement(dom.Select)
	rows.SetAttr("multiple", "")
	page.Append(needed, fixed, waiting, link, rows)

	section := dom.NewElement(dom.Section)
	section.SetAttr("lang", "he")
	section.SetAttr("dir", "rtl")
	page.Append(section)
	for _, tag := range []dom.Tag{dom.H1, dom.P, dom.P, dom.H2, dom.P, dom.H3} {
		block := dom.NewElement(tag)
		alone := dom.NewElement(dom.Span)
		block.Append(alone)
		section.Append(block)
	}

	var all []*dom.Node
	dom.Walk(page, func(n *dom.Node) bool {
		all = append(all, n)
		return true
	})

	return all
}

func TestAStateAskedInGoIsItsPseudoClass(t *testing.T) {
	every := selector.Any()

	tests := map[string]selector.Selector{
		`:hover`:                  every.Hover(),
		`:active`:                 every.Active(),
		`:focus`:                  every.Focus(),
		`:focus-visible`:          every.FocusVisible(),
		`:focus-within`:           every.FocusWithin(),
		`:target`:                 every.Target(),
		`:open`:                   every.Open(),
		`:modal`:                  every.Modal(),
		`:popover-open`:           every.PopoverOpen(),
		`:enabled`:                every.Enabled(),
		`:disabled`:               every.Disabled(),
		`:checked`:                every.Checked(),
		`:indeterminate`:          every.Indeterminate(),
		`:-ember-listbox`:         every.ListBox(),
		`:default`:                every.Default(),
		`:required`:               every.Required(),
		`:optional`:               every.Optional(),
		`:read-only`:              every.ReadOnly(),
		`:read-write`:             every.ReadWrite(),
		`:placeholder-shown`:      every.PlaceholderShown(),
		`:valid`:                  every.Valid(),
		`:invalid`:                every.Invalid(),
		`:user-valid`:             every.UserValid(),
		`:user-invalid`:           every.UserInvalid(),
		`:in-range`:               every.InRange(),
		`:out-of-range`:           every.OutOfRange(),
		`:root`:                   every.Root(),
		`:scope`:                  every.Scope(),
		`:empty`:                  every.Empty(),
		`:first-child`:            every.FirstChild(),
		`:last-child`:             every.LastChild(),
		`:only-child`:             every.OnlyChild(),
		`:nth-child(2n+1)`:        every.NthChild(2, 1),
		`:nth-child(3)`:           every.NthChild(0, 3),
		`:nth-last-child(-n+2)`:   every.NthLastChild(-1, 2),
		`:first-of-type`:          every.FirstOfType(),
		`:last-of-type`:           every.LastOfType(),
		`:only-of-type`:           every.OnlyOfType(),
		`:nth-of-type(2)`:         every.NthOfType(0, 2),
		`:nth-last-of-type(2)`:    every.NthLastOfType(0, 2),
		`:link`:                   every.Link(),
		`:lang(en)`:               every.Lang("en"),
		`:dir(ltr)`:               every.Dir(selector.LTR),
		`:dir(rtl)`:               every.Dir(selector.RTL),
		`:heading`:                every.Heading(),
		`:heading(1, 3)`:          every.Heading(1, 3),
		`input:hover:not(:focus)`: selector.Tag("input").Hover().Not(every.Focus()),
		`section > p:first-of-type span:only-child`: selector.Tag("section").
			Child(selector.Tag("p").FirstOfType()).
			Descendant(selector.Tag("span").OnlyChild()),
	}

	for text, built := range tests {
		t.Run(text, func(t *testing.T) {
			parsed, err := css.ParseSelectors(text)
			require.NoError(t, err)
			read := parsed[0]

			assert.Equal(t, text, built.String())
			assert.Equal(t, text, css.SelectorText(built))
			assert.Equal(t, read.Specificity(), built.Specificity())

			elements := statesPage()
			matched := 0
			for i, e := range elements {
				want := read.Matches(e)
				assert.Equal(t, want, built.Matches(e), "%d: %s", i, e.TagName())
				if want {
					matched++
				}
			}
			assert.Positive(t, matched, "the page has none")
			assert.Less(t, matched, len(elements), "the page has nothing else")
		})
	}
}

func TestChangingTheLevelsGivenLeavesTheSelectorAsItWas(t *testing.T) {
	levels := []int{1, 2}
	heading := selector.Any().Heading(levels...)

	levels[0] = 5

	assert.Equal(t, ":heading(1, 2)", heading.String())
}
