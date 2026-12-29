package ui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// sheetsDoc is a box the tests' sheets size, under one sheet of the
// Document's own.
func sheetsDoc(opts ...ui.DocumentOption) (*ui.Document, *ui.Node) {
	box := html.Div(ui.ID("box"), ui.Class("box"))
	d := usual.Document(append(opts, css.CSS(`.box { width: 100px; height: 10px; }`))...)
	d.Body().Append(box)
	return d, box
}

func width(d *ui.Document, n *ui.Node) float32 {
	d.Layout(geom.V2(800, 600))
	return d.BorderBox(n).W
}

func TestASheetAddedLaterWinsByOrderAndLosesBySpecificity(t *testing.T) {
	d, box := sheetsDoc()
	require.InDelta(t, 100, width(d, box), 0.01)

	css.AddSheet(d, `.box { width: 200px; }`)
	assert.InDelta(t, 200, width(d, box), 0.01, "the same specificity, later in the order")

	css.AddSheet(d, `div { width: 300px; }`)
	assert.InDelta(t, 200, width(d, box), 0.01, "a weaker selector loses wherever it stands")
	assert.Empty(t, d.Warnings())
}

func TestASheetInsertedBeforeAnotherLosesToIt(t *testing.T) {
	d, box := sheetsDoc()
	first := d.StyleSheets()[0]
	early := css.InsertSheet(d, first, `.box { width: 200px; }`)
	assert.InDelta(t, 100, width(d, box), 0.01)
	assert.Equal(t, []*ui.Sheet{early, first}, d.StyleSheets())

	first.Remove()
	assert.InDelta(t, 200, width(d, box), 0.01, "a sheet the options gave is removed as any other")
}

func TestRemovingASheetRestoresTheLookBeforeIt(t *testing.T) {
	d, box := sheetsDoc()
	s := css.AddSheet(d, `.box { width: 200px; }`)
	require.InDelta(t, 200, width(d, box), 0.01)
	s.Remove()
	assert.InDelta(t, 100, width(d, box), 0.01)
	css.Replace(s, `.box { width: 300px; }`)
	assert.InDelta(t, 100, width(d, box), 0.01, "a removed sheet does nothing more")
}

func TestASheetIsReplacedDisabledAndPutUnderAMedia(t *testing.T) {
	d, box := sheetsDoc()
	s := css.AddSheet(d, `.box { width: 200px; }`)
	css.Replace(s, `.box { width: 250px; }`)
	assert.InDelta(t, 250, width(d, box), 0.01)
	assert.Equal(t, `.box { width: 250px; }`, css.Text(s))

	s.SetDisabled(true)
	assert.True(t, s.Disabled())
	assert.InDelta(t, 100, width(d, box), 0.01)
	assert.Len(t, d.Sheets(), 1)
	s.SetDisabled(false)
	assert.InDelta(t, 250, width(d, box), 0.01)

	css.SetMedia(s, "(min-width: 900px)")
	assert.Equal(t, "(min-width: 900px)", css.MediaText(s))
	assert.InDelta(t, 100, width(d, box), 0.01, "the viewport is 800 wide")
	d.Layout(geom.V2(1000, 600))
	assert.InDelta(t, 250, d.BorderBox(box).W, 0.01, "a resize answers the sheet's media as a rule's")

	wide := css.AddSheet(d, `.box { height: 44px; }`, css.InMedia("(max-width: 500px)"))
	d.Layout(geom.V2(400, 600))
	assert.InDelta(t, 44, d.BorderBox(box).H, 0.01)
	assert.Equal(t, "(max-width: 500px)", css.MediaText(wide))
}

func TestRulesAreInsertedAndDeletedOneAtATime(t *testing.T) {
	d, box := sheetsDoc()
	s := css.AddSheet(d, `/* two rules */ .box { width: 200px; } @media (min-width: 1px) { .box { height: 20px; } }`)
	assert.Equal(t, []string{`.box { width: 200px; }`, `@media (min-width: 1px) { .box { height: 20px; } }`}, s.Rules())

	require.NoError(t, css.InsertRule(s, 2, `.box { width: 210px; }`))
	assert.InDelta(t, 210, width(d, box), 0.01)
	require.NoError(t, css.InsertRule(s, 0, `.box { width: 220px; height: 30px }`))
	assert.InDelta(t, 210, width(d, box), 0.01, "a rule put first loses to those after it")
	assert.InDelta(t, 20, d.BorderBox(box).H, 0.01)

	require.NoError(t, s.DeleteRule(3))
	assert.InDelta(t, 200, width(d, box), 0.01)
	require.NoError(t, s.DeleteRule(1))
	assert.InDelta(t, 220, width(d, box), 0.01)
	assert.Equal(t, []string{`.box { width: 220px; height: 30px }`, `@media (min-width: 1px) { .box { height: 20px; } }`},
		s.Rules())
	assert.Equal(t, ".box { width: 220px; height: 30px }\n@media (min-width: 1px) { .box { height: 20px; } }", css.Text(s))
}

func TestARuleWhoseSelectorIsNoneIsNotListed(t *testing.T) {
	d, _ := sheetsDoc()
	s := css.AddSheet(d, `p:no-such-class { color: red } .box { width: 200px; } [foo='bar' j] { color: red }
		no-such-element { color: red } @media (min-width: 1px) { p:no-such-class { color: red } }`)
	assert.Equal(t, []string{`.box { width: 200px; }`, `no-such-element { color: red }`,
		`@media (min-width: 1px) { p:no-such-class { color: red } }`}, s.Rules())
}

func TestARuleWhoseSelectorIsNoneIsNotInserted(t *testing.T) {
	d, _ := sheetsDoc()
	s := css.AddSheet(d, `.box { width: 200px; }`)
	for _, rule := range []string{`p:no-such-class { color: red }`, `::before::after { color: red }`,
		`::slotted() { color: red }`, `p, :no-such-class { color: red }`} {
		assert.Error(t, css.InsertRule(s, 0, rule), rule)
	}
	for _, rule := range []string{`no-such-element { color: red }`, `:is(p, :no-such-class) { color: red }`,
		`@media (min-width: 1px) { p:no-such-class { color: red } }`, `.box { p:no-such-class { color: red } }`,
		`@supports (color: red) { p:no-such-class { color: red } }`, `@container (width > 0) { p:no-such-class { } }`,
		`@layer base { p:no-such-class { color: red } }`} {
		assert.NoError(t, css.InsertRule(s, 0, rule), rule)
	}
	assert.Len(t, s.Rules(), 8)
}

func TestANestedRuleIsInsertedAndDeletedWhole(t *testing.T) {
	d, box := sheetsDoc()
	inner := html.Div(ui.Class("in"))
	box.Append(inner)
	s := css.AddSheet(d, `.box { width: 200px; .in { height: 2px; } }`)
	require.NoError(t, css.InsertRule(s, 1, `.box { @media (min-width: 1px) { width: 230px; } &.box { height: 40px; } }`))
	require.NoError(t, css.InsertRule(s, 0, `@scope (.box) { :scope { width: 240px; } .in { height: 3px; } }`))
	assert.InDelta(t, 240, width(d, box), 0.01, "a scoped rule wins a tie of weight by proximity, before the order")
	assert.InDelta(t, 40, d.BorderBox(box).H, 0.01)
	assert.InDelta(t, 2, d.BorderBox(inner).H, 0.01, "an @scope's root weighs nothing in its selectors")
	matched := css.MatchedRules(d, box)
	require.Greater(t, len(matched), 3)
	assert.Equal(t, []string{".box.box", ":scope", ".box"},
		[]string{matched[0].Selector, matched[1].Selector, matched[2].Selector}, "the strongest first, nested or not")
	assert.Equal(t, []string{"(.box)"}, matched[1].Scopes, "a tool sees the scope a rule stands in")
	assert.Equal(t, []string{"(min-width: 1px)"}, matched[2].Media)
	assert.Equal(t, []string{`@scope (.box) { :scope { width: 240px; } .in { height: 3px; } }`,
		".box {\n  width: 200px;\n  & .in { height: 2px; }\n}",
		".box {\n  @media (min-width: 1px) {\n  width: 230px;\n}\n  &.box { height: 40px; }\n}"}, s.Rules(),
		"a rule holding rules as CSSOM writes it")

	require.NoError(t, s.DeleteRule(0))
	assert.InDelta(t, 230, width(d, box), 0.01, "the nested @media's declarations stand after the rule's own")
	require.NoError(t, s.DeleteRule(1))
	assert.InDelta(t, 200, width(d, box), 0.01)
	assert.InDelta(t, 10, d.BorderBox(box).H, 0.01)
	assert.Empty(t, d.Warnings())
}

func TestARuleUIReadsPartOfIsTakenAndOneThatIsNoRuleIsAnError(t *testing.T) {
	d, box := sheetsDoc()
	s := css.AddSheet(d, ``)
	require.NoError(t, css.InsertRule(s, 0, `.box { width: 120px; no-such-property: 1; }`))
	assert.InDelta(t, 120, width(d, box), 0.01)
	require.Len(t, d.Warnings(), 1)
	assert.ErrorContains(t, d.Warnings()[0], "no-such-property")

	for _, bad := range []string{``, `.box {`, `.box`, `.a { } .b { }`, `width: 1px`} {
		assert.Error(t, css.InsertRule(s, 0, bad), "%q", bad)
	}
	require.ErrorIs(t, css.InsertRule(s, 5, `.box { }`), ui.ErrNoRule)
	require.ErrorIs(t, css.InsertRule(s, -1, `.box { }`), ui.ErrNoRule)
	require.ErrorIs(t, s.DeleteRule(1), ui.ErrNoRule)
	assert.Len(t, s.Rules(), 1)
	require.NoError(t, css.InsertRule(s, 1, `@layer one, two;`), "a statement at-rule is one rule")
}

func TestARunTimeSheetIsReadAsTheDocumentsOthers(t *testing.T) {
	d, box := sheetsDoc(ui.BrowserSheets())
	s := css.AddSheet(d, `@supports (display: grid) { .box { width: -webkit-calc(50px + 20px); } }`,
		ui.From("https://cdn.test/css/site.css"))
	assert.InDelta(t, 70, width(d, box), 0.01)
	assert.Empty(t, d.Warnings())
	assert.True(t, d.Sheets()[1].Browser())
	assert.Equal(t, "https://cdn.test/css/site.css", d.Sheets()[1].From())
	assert.Equal(t, "https://cdn.test/css/site.css", s.From())

	require.NoError(t, css.InsertRule(s, 1, `@layer low { .box { width: 80px; min-height: 33px; } }`))
	assert.InDelta(t, 70, width(d, box), 0.01, "a layer's rule loses to one in none")
	assert.InDelta(t, 33, d.BorderBox(box).H, 0.01)
	assert.Equal(t, "https://cdn.test/art/a.png", d.Sheets()[1].URL("../art/a.png"))

	plain, _ := sheetsDoc()
	css.AddSheet(
		plain,
		`@supports (display: grid) { .box { width: 1px; } } @font-face { font-family: "X"; src: url(x.ttf) }`,
	)
	plain.Layout(geom.V2(800, 600))
	require.Len(t, plain.Warnings(), 2)
	assert.ErrorContains(t, plain.Warnings()[0], "@supports is not supported")
	assert.ErrorContains(t, plain.Warnings()[1], "@font-face")
}

func TestTheInspectorNamesARunTimeSheetsRule(t *testing.T) {
	d, box := sheetsDoc()
	s := css.AddSheet(d, "\n.box { width: 200px; }", ui.From("https://cdn.test/a.css"))
	require.NoError(t, css.InsertRule(s, 1, `@media (min-width: 1px) { #box { height: 20px; } }`))
	d.Layout(geom.V2(800, 600))
	matches := css.MatchedRules(d, box)
	require.GreaterOrEqual(t, len(matches), 3)
	assert.Equal(t, "#box", matches[0].Selector)
	assert.Equal(t, []string{"(min-width: 1px)"}, matches[0].Media)
	assert.Equal(t, "https://cdn.test/a.css", matches[0].Sheet.From())
	assert.Equal(t, "style", matches[0].Sheet.Name)
	assert.Equal(t, ".box", matches[1].Selector)
	assert.Equal(t, 2, matches[1].Pos.Line)
	value, ok := css.ComputedValue(d, box, "width")
	assert.True(t, ok)
	assert.Equal(t, "200px", value)

	require.NoError(t, css.InsertRule(s, 2, `#box { width: 77px; color: #f00; }`))
	value, _ = css.ComputedValue(d, box, "width")
	assert.Equal(t, "77px", value, "a sheet changed since the last frame is read as it now stands")
	assert.Equal(t, "#box", css.MatchedRules(d, box)[0].Selector)
	assert.InDelta(t, 77, width(d, box), 0.01)
}

func TestManyChangesBetweenTwoFramesAreOneRestyle(t *testing.T) {
	d, box := sheetsDoc()
	for i := range 400 {
		d.Body().Append(html.Div(ui.Class(fmt.Sprint("c", i)), ui.Text("row")))
	}
	d.Layout(geom.V2(800, 600))
	s := css.AddSheet(d, ``)
	before := ui.Restyled(d)
	began := time.Now()
	for i := range 1000 {
		require.NoError(t, css.InsertRule(s, i, fmt.Sprintf(`.c%d { color: #%03x; padding-left: %dpx; }`, i, i, i%7)))
	}
	inserted := time.Since(began)
	require.NoError(t, css.InsertRule(s, 1000, `.box { width: 333px; }`))
	began = time.Now()
	assert.InDelta(t, 333, width(d, box), 0.01)
	frame := time.Since(began)
	assert.LessOrEqual(t, ui.Restyled(d)-before, 410, "every element is styled once, not once a rule")
	t.Logf("1000 rules inserted in %v, the frame after in %v", inserted, frame)
	assert.Less(t, inserted, 500*time.Millisecond)
	assert.Less(t, frame, 500*time.Millisecond)

	before = ui.Restyled(d)
	d.Layout(geom.V2(800, 600))
	assert.Equal(t, before, ui.Restyled(d), "a frame after no change styles nothing")
}
