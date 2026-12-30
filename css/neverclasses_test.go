package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// chromesOwn are the names Chrome knows and that style nothing in ui, but for :defined.
func chromesOwn() []string {
	return []string{
		":defined",
		"::details-content",
		"::file-selector-button",
		":-webkit-autofill",
		":-webkit-drag",
		":-webkit-full-page-media",
		":-webkit-full-screen",
		":-webkit-full-screen-ancestor",
		":active-view-transition",
		":active-view-transition-type(slide, fade)",
		":buffering",
		":current",
		":fullscreen",
		":future",
		":interest-source",
		":interest-target",
		":muted",
		":past",
		":paused",
		":picture-in-picture",
		":playing",
		":seeking",
		":stalled",
		":target-after",
		":target-before",
		":target-current",
		":volume-locked",
		":xr-overlay",
	}
}

func TestARuleOfANameChromeKnowsIsPutInASheetAndInAGroup(t *testing.T) {
	t.Parallel()
	for _, name := range chromesOwn() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := usual.Document()
			sheet := css.AddSheet(d, "")

			require.NoError(t, css.InsertRule(sheet, 0, "div"+name+" { color: red }"))
			require.NoError(t, css.InsertRule(sheet, 1, "@media all { div"+name+" { color: red } }"))

			assert.Contains(t, sheet.Rule(0), "div"+name+" {")
			assert.Contains(t, sheet.Rule(1), "div"+name+" {")
			assert.Empty(t, d.Warnings())
		})
	}
}

func TestANameChromeKnowsIsReadInAStyleRuleOfAPage(t *testing.T) {
	t.Parallel()
	for _, name := range chromesOwn() {
		sheet, warnings := css.Parse("", "main { div"+name+" { color: red } }", css.Browser())

		assert.Empty(t, warnings, name)
		assert.NotEmpty(t, sheet.Rules, name)
	}
}

func TestANameThatStylesNothingLeavesTheElementAsItIs(t *testing.T) {
	t.Parallel()
	for _, name := range chromesOwn() {
		if name == ":defined" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "1px", widthUnder(t, "div"+name+" { width: 9px }"))
			assert.Equal(t, "9px", widthUnder(t, "div"+name+", div { width: 9px }"), "the others of its rule stand")
		})
	}
}

func TestAnElementIsInNoneOfTheStatesUIHasNot(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "9px", widthUnder(t, "div:not(:fullscreen) { width: 9px }"))
	assert.Equal(t, "9px", widthUnder(t, "div:not(:muted, :playing) { width: 9px }"))
}

// Pages hide what is not built yet by :not(:defined): nothing may stay hidden for it.
func TestEveryElementIsDefined(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "9px", widthUnder(t, "div:defined { width: 9px }"))
	assert.Equal(t, "1px", widthUnder(t, "div:not(:defined) { width: 9px }"))
}

// widthUnder is the width of a div 1px wide by its tag, once the sheet has rule too.
func widthUnder(t *testing.T, rule string) string {
	t.Helper()
	item := html.Div()
	d := usual.Document(css.CSS("div { width: 1px }\n" + rule))
	d.Body().Append(item)
	d.Layout(geom.V2(200, 200))
	width, ok := css.ComputedValue(d, item, "width")
	require.True(t, ok)

	return width
}

// whatFollows are selectors with something after a pseudo-element that takes it, or does not.
func whatFollows() map[string]bool {
	return map[string]bool{
		"a::file-selector-button:hover":               true,
		"a::file-selector-button:hover:active":        true,
		"a::file-selector-button:FOCUS":               true,
		"a::file-selector-button:not(:hover, :focus)": true,
		"a::file-selector-button:not(:hover:focus)":   true,
		"a::file-selector-button:is(:hover)":          true,
		"a::file-selector-button:not(.x)":             false,
		"a::file-selector-button:not()":               false,
		"a::file-selector-button:disabled":            false,
		"a::file-selector-button:first-child":         false,
		"a::file-selector-button::before":             false,
		"a::file-selector-button::details-content":    false,
		"a::file-selector-button.x":                   false,
		"a::file-selector-button b":                   false,
		"a::file-selector-button()":                   false,
		"a:file-selector-button":                      false,
		"a::details-content:hover::before":            true,
		"a::details-content:disabled":                 true,
		"a::details-content:lang(en)":                 true,
		"a::details-content::after::marker":           true,
		"a::details-content::file-selector-button":    true,
		"a::details-content::details-content":         true,
		"a::details-content:not(.x)":                  false,
		"a::details-content:heading":                  false,
		"a::details-content:empty":                    false,
		"a::details-content::before:hover":            false,
		"a::details-content::part(x)":                 false,
		"a::details-content::slotted(b)":              false,
		"a::details-content > b":                      false,
		"a::part(x)::file-selector-button:hover":      true,
		"a::part(x)::details-content::before":         true,
		"a::part(x)::cue":                             true,
		"a::part(x):muted":                            true,
		"a::part(x):not(.x)":                          false,
		"a::part(x):current":                          false,
		"a::part(x)::before:hover":                    false,
		"::slotted(b)::before":                        true,
		"::slotted(b):before":                         true,
		"::slotted(b)::before::marker":                true,
		"a::part(x):before":                           true,
		"a::part(x):hover:after":                      true,
		"a::part(x):marker":                           false,
		"a::details-content:first-line":               true,
		"a::file-selector-button:before":              false,
		"a::slotted(b.x)::file-selector-button:hover": true,
		"::slotted(b)::details-content::before":       true,
		"::slotted(b)::picker(select)":                true,
		"::slotted(b)::view-transition-group(x)":      true,
		"::slotted(b)::first-line":                    false,
		"::slotted(b)::selection":                     false,
		"::slotted(b)::part(x)":                       false,
		"::slotted(b)::slotted(i)":                    false,
		"::slotted(b)::before:hover":                  false,
		"::slotted(b):hover":                          false,
		"::slotted(b) i":                              false,
		":active-view-transition-type( A , b )":       true,
		":ACTIVE-view-transition-type(a)":             true,
		":active-view-transition-type(none)":          true,
		":active-view-transition-type":                false,
		":active-view-transition-type()":              false,
		":active-view-transition-type(a,)":            false,
		":active-view-transition-type(a b)":           false,
		":active-view-transition-type(*)":             false,
		":active-view-transition-type(1)":             false,
		"a:not(::file-selector-button)":               false,
		"a:has(::details-content)":                    false,
	}
}

func TestWhatMayFollowAPseudoElement(t *testing.T) {
	t.Parallel()
	for selector, read := range whatFollows() {
		_, err := css.ParseSelectors(selector)

		assert.Equal(t, read, err == nil, "%s: %v", selector, err)
	}
}
