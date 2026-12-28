package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // the colours of the tests' control
var (
	keyBlue = style.Hex("#0000ff")
	keyGold = style.Hex("#ffd700")
	keyRed  = style.Hex("#ff0000")
	keyGrey = style.Hex("#808080")
)

//nolint:gochecknoglobals // a variable of a kit, as programs declare theirs
var keyColor = style.Custom("test-key-color", keyBlue)

// key is a control as a kit makes one: its own style, a variable for what can change,
// then what the program adds.
func key(args ...ui.Arg) *ui.Node {
	args = append([]ui.Arg{ui.BaseStyle(keyStyle)}, args...)

	return html.Button(args...)
}

//nolint:gochecknoglobals // made once, as a kit's
var keyStyle = style.New(
	style.Width(style.Px(40)),
	style.BackgroundColor(style.Var(keyColor)),

	style.When(
		style.Hovered,
		style.BackgroundColor(keyGold),
	),
	style.When(
		style.Pressed,
		style.BackgroundColor(keyRed),
	),
	style.When(
		style.Disabled,
		style.BackgroundColor(keyGrey),
	),
)

func backgroundOf(t *testing.T, doc *ui.Document, n *ui.Node) string {
	t.Helper()
	doc.Layout(geom.V2(640, 400))
	value, _ := css.ComputedValue(doc, n, "background-color")

	return value
}

const (
	blueShown = "#0000ff"
	goldShown = "#ffd700"
	redShown  = "#ff0000"
	greyShown = "#808080"
)

func TestAStyleHoldsInEachOfItsStates(t *testing.T) {
	t.Parallel()

	for name, arg := range map[string]ui.Arg{
		"a base style":      ui.BaseStyle(keyStyle),
		"the program's own": ui.Styled(keyStyle),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := html.Button(arg)
			doc := usual.Document()
			doc.Body().Append(n)

			assert.Equal(t, blueShown, backgroundOf(t, doc, n))
			dom.SetState(n, dom.Hover, true)
			assert.Equal(t, goldShown, backgroundOf(t, doc, n), "hovered")
			dom.SetState(n, dom.Active, true)
			assert.Equal(t, redShown, backgroundOf(t, doc, n), "pressed, which is written later")
			n.SetAttr("disabled", "")
			assert.Equal(t, greyShown, backgroundOf(t, doc, n), "disabled")
			n.RemoveAttr("disabled")
			dom.SetState(n, dom.Hover|dom.Active, false)
			assert.Equal(t, blueShown, backgroundOf(t, doc, n), "as it was")
		})
	}
}

func TestAStyleAsksWhetherAnElementIsCheckedOrFocused(t *testing.T) {
	t.Parallel()
	box := style.New(
		style.BackgroundColor(keyBlue),
		style.When(
			style.Checked,
			style.BackgroundColor(keyGold),
		),
		style.When(
			style.Focused,
			style.BackgroundColor(keyRed),
		),
	)
	n := html.Div(ui.Check(), ui.TabIndex(0), ui.BaseStyle(box))
	l := liveDoc(t, n)
	l.frames(1)
	assert.Equal(t, blueShown, backgroundOf(t, l.doc, n))

	l.doc.SetChecked(n, true)
	l.frames(1)
	assert.Equal(t, goldShown, backgroundOf(t, l.doc, n), "checked")

	l.doc.Focus(n)
	l.frames(1)
	assert.Equal(t, redShown, backgroundOf(t, l.doc, n), "focused by the program")

	l.doc.SetChecked(n, false)
	l.doc.Blur()
	l.frames(1)
	assert.Equal(t, blueShown, backgroundOf(t, l.doc, n), "as it was")
}

func TestAWhenInAnotherAsksForBothStates(t *testing.T) {
	t.Parallel()
	both := style.New(
		style.BackgroundColor(keyBlue),
		style.When(
			style.Hovered,
			style.When(
				style.Pressed,
				style.BackgroundColor(keyGold),
			),
		),
	)
	n := html.Div(ui.Styled(both))
	doc := usual.Document()
	doc.Body().Append(n)

	dom.SetState(n, dom.Hover, true)
	assert.Equal(t, blueShown, backgroundOf(t, doc, n))
	dom.SetState(n, dom.Active, true)
	assert.Equal(t, goldShown, backgroundOf(t, doc, n))
}

// Whatever a program says of a control wins over what the control's kit gave it, in every
// state, with no weight to count.
func TestTheProgramAlwaysWinsOverABaseStyle(t *testing.T) {
	t.Parallel()
	ofClass := css.CSS(".mine { background-color: #ff0000 }")
	ofTag := css.CSS("button { background-color: #ff0000 }")
	ofAll := css.CSS(":where(*) { background-color: #ff0000 }")
	typed := ui.Styles(style.Sheet("app", style.Rule(selector.Class("mine"), style.BackgroundColor(keyRed))))

	for name, c := range map[string]struct {
		options []ui.DocumentOption
		args    []ui.Arg
	}{
		"a class":             {[]ui.DocumentOption{ofClass}, []ui.Arg{ui.Class("mine")}},
		"a class, in Go":      {[]ui.DocumentOption{typed}, []ui.Arg{ui.Class("mine")}},
		"a rule on its tag":   {[]ui.DocumentOption{ofTag}, nil},
		"a rule of no weight": {[]ui.DocumentOption{ofAll}, nil},
		"a setting":           {nil, []ui.Arg{ui.Styled(style.BackgroundColor(keyRed))}},
		"a style":             {nil, []ui.Arg{ui.Styled(style.New(style.BackgroundColor(keyRed)))}},
		"its style attribute": {nil, []ui.Arg{css.Style("background-color: #ff0000")}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := key(c.args...)
			doc := usual.Document(c.options...)
			doc.Body().Append(n)

			assert.Equal(t, redShown, backgroundOf(t, doc, n))
			dom.SetState(n, dom.Hover, true)
			assert.Equal(t, redShown, backgroundOf(t, doc, n), "hovered")
			assert.InDelta(t, 40, doc.BorderBox(n).W, 0.01, "what the program says nothing of stays")
		})
	}
}

func TestAnImportantBaseStyleLosesToTheProgramToo(t *testing.T) {
	t.Parallel()
	important := style.New(rules.Important(style.BackgroundColor(keyBlue)))
	n := html.Button(ui.BaseStyle(important), ui.Class("mine"))
	doc := usual.Document(css.CSS(".mine { background-color: #ff0000 }"))
	doc.Body().Append(n)

	assert.Equal(t, redShown, backgroundOf(t, doc, n))
}

func TestAVariableReachesABaseStyle(t *testing.T) {
	t.Parallel()
	danger := style.New(style.Set(keyColor, keyRed))

	for name, set := range map[string]func(n *ui.Node) *ui.Node{
		"set on the control":   func(n *ui.Node) *ui.Node { ui.SetStyled(n, danger); return html.Div(n) },
		"set on what holds it": func(n *ui.Node) *ui.Node { return html.Div(ui.Styled(danger), n) },
	} {
		n := key()
		doc := usual.Document()
		doc.Body().Append(set(n))

		assert.Equal(t, redShown, backgroundOf(t, doc, n), name)
	}
}

func TestABaseStyleWinsOverTheDefaultLook(t *testing.T) {
	t.Parallel()
	look := style.Sheet("look",
		style.Rule(
			selector.Tag("button").Class("mine").Attr(selector.Attr("type")),
			style.BackgroundColor(keyRed),
		),
	)
	n := key(ui.Class("mine"), ui.Type("submit"))
	doc := ui.NewDocument(ui.Defaults(html.Defaults(), look))
	doc.Body().Append(n)

	assert.Equal(t, blueShown, backgroundOf(t, doc, n))
}

func TestOfTwoBaseStylesTheLaterWinsPropertyByProperty(t *testing.T) {
	t.Parallel()
	variant := style.New(style.BackgroundColor(keyRed))
	n := key(ui.BaseStyle(variant))
	doc := usual.Document()
	doc.Body().Append(n)

	assert.Equal(t, redShown, backgroundOf(t, doc, n))
	assert.InDelta(t, 40, doc.BorderBox(n).W, 0.01, "the first one's width")
}

func TestAStyleBuildsOnAnother(t *testing.T) {
	t.Parallel()
	wide := style.New(keyStyle, style.Width(style.Px(90)))
	n := html.Button(ui.Styled(wide))
	doc := usual.Document()
	doc.Body().Append(n)

	assert.Equal(t, blueShown, backgroundOf(t, doc, n))
	assert.InDelta(t, 90, doc.BorderBox(n).W, 0.01)
	dom.SetState(n, dom.Hover, true)
	assert.Equal(t, goldShown, backgroundOf(t, doc, n))
}

func TestElementsOfOneStyleShareTheComputedOne(t *testing.T) {
	t.Parallel()
	list := html.Div()
	for range 5 {
		list.Append(key())
	}
	doc := usual.Document()
	doc.Body().Append(list)
	keys := list.Children()
	dom.SetState(keys[1], dom.Hover, true)
	dom.SetState(keys[3], dom.Hover, true)

	doc.Layout(geom.V2(640, 400))

	at := func(i int) any { return dom.Data(keys[i]).Style }
	assert.Same(t, at(0), at(2))
	assert.Same(t, at(0), at(4))
	assert.Same(t, at(1), at(3), "the two hovered")
	assert.NotSame(t, at(0), at(1))
}

func TestAValueItsPropertyRefusesIsLeftOutOfAStyleWithAWarning(t *testing.T) {
	t.Parallel()
	n := html.Div(ui.Styled(style.New(style.Width(style.Px(-5)), style.Height(style.Px(20)))))
	doc := usual.Document()
	doc.Body().Append(n)
	doc.Layout(geom.V2(640, 400))

	assert.InDelta(t, 624, doc.BorderBox(n).W, 0.01, "the width of the page")
	assert.InDelta(t, 20, doc.BorderBox(n).H, 0.01)
	assert.Contains(t, fmt.Sprint(doc.Warnings()), "width")
}

func TestAStyleAsksForAttributesAndPlaces(t *testing.T) {
	t.Parallel()
	row := style.New(
		style.BackgroundColor(keyBlue),
		style.When(
			style.Even,
			style.BackgroundColor(keyGrey),
		),
		style.When(
			style.Attribute("aria-selected", "true"),
			style.BackgroundColor(keyGold),
		),
		style.When(
			style.First,
			style.When(
				style.Last,
				style.BackgroundColor(keyRed),
			),
		),
	)
	rows := html.Div()
	for range 3 {
		rows.Append(html.Div(ui.BaseStyle(row)))
	}
	doc := usual.Document()
	doc.Body().Append(rows)
	kids := rows.Children()

	assert.Equal(t, blueShown, backgroundOf(t, doc, kids[0]))
	assert.Equal(t, greyShown, backgroundOf(t, doc, kids[1]))
	assert.Equal(t, blueShown, backgroundOf(t, doc, kids[2]))

	kids[1].SetAttr("aria-selected", "true")
	assert.Equal(t, goldShown, backgroundOf(t, doc, kids[1]))

	first, second, third := kids[0], kids[1], kids[2]
	second.RemoveAttr("aria-selected")
	first.Remove()
	assert.Equal(t, blueShown, backgroundOf(t, doc, second), "first now")
	assert.Equal(t, greyShown, backgroundOf(t, doc, third), "second now")

	second.Remove()
	assert.Equal(t, redShown, backgroundOf(t, doc, third), "alone, the first and the last")
}

// A part reads what the control it is in says of itself, by a variable the control's own
// states set, and so does the control.
func TestAVariableSetInAStateReachesTheControlAndItsParts(t *testing.T) {
	t.Parallel()
	button := style.New(
		style.BackgroundColor(style.Var(keyColor)),
		style.When(
			style.Hovered,
			style.Set(keyColor, keyGold),
		),
	)
	part := html.Span(ui.BaseStyle(style.New(style.BackgroundColor(style.Var(keyColor)))))
	n := html.Button(ui.BaseStyle(button), part)
	doc := usual.Document()
	doc.Body().Append(n)

	assert.Equal(t, blueShown, backgroundOf(t, doc, part))
	dom.SetState(n, dom.Hover, true)
	assert.Equal(t, goldShown, backgroundOf(t, doc, n))
	assert.Equal(t, goldShown, backgroundOf(t, doc, part))
	dom.SetState(n, dom.Hover, false)
	assert.Equal(t, blueShown, backgroundOf(t, doc, part))
}

func TestTheRulesOfAnElementNameItsBaseStyle(t *testing.T) {
	t.Parallel()
	n := key(ui.Styled(style.Height(style.Px(20))))
	doc := usual.Document()
	doc.Body().Append(n)
	doc.Layout(geom.V2(640, 400))

	var origins []css.Origin
	for _, m := range css.MatchedRules(doc, n) {
		if m.Sheet == nil {
			origins = append(origins, m.Origin)
		}
	}

	assert.Equal(t, []css.Origin{css.Inline, css.BaseStyle}, origins, "the strongest first")
}

// BenchmarkAThousandButtons is a list of a thousand buttons styled for the first time,
// by a class and by a style.New, and one of them hovered then left.
func BenchmarkAThousandButtons(b *testing.B) {
	const buttons = 1000
	button := selector.Class("key")
	byClass := ui.Styles(style.Sheet("kit",
		style.Rule(button, style.Width(style.Px(40)), style.BackgroundColor(style.Var(keyColor))),
		style.Rule(button.Hover(), style.BackgroundColor(keyGold)),
		style.Rule(button.Active(), style.BackgroundColor(keyRed)),
		style.Rule(button.Disabled(), style.BackgroundColor(keyGrey)),
	))

	for _, way := range []struct {
		name string
		arg  func() ui.Arg
	}{
		{"class", func() ui.Arg { return ui.Class("key") }},
		{"style", func() ui.Arg { return ui.BaseStyle(keyStyle) }},
	} {
		page := func() (*ui.Document, *ui.Node) {
			list := html.Div()
			for range buttons {
				list.Append(html.Button(way.arg()))
			}
			doc := usual.Document(byClass)
			doc.Body().Append(list)
			doc.Layout(geom.V2(640, 400))

			return doc, list
		}

		b.Run("first/"+way.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				page()
			}
		})
		b.Run("hover/"+way.name, func(b *testing.B) {
			b.ReportAllocs()
			doc, list := page()
			one := list.Children()[buttons/2]
			on := false
			for b.Loop() {
				on = !on
				dom.SetState(one, dom.Hover, on)
				doc.Layout(geom.V2(640, 400))
			}
		})
	}
}
