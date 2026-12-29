package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// neutralDisclosure is an element of no known tag that opens and closes.
func neutralDisclosure(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.Disclose(),
			css.Style("display: block"),
		},
		args...,
	)

	return ui.Element("x-fold", given...)
}

// neutralDiscloser is an element of no known tag that opens another.
func neutralDiscloser(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.Discloser(),
			css.Style("display: block"),
		},
		args...,
	)

	return ui.Element("x-title", given...)
}

// onEachDisclosure runs check on a details with its summary and on two
// neutral elements given what they do: what one pair does, the other does.
func onEachDisclosure(t *testing.T, check func(t *testing.T, fold, title liner)) {
	t.Helper()
	t.Run("details", func(t *testing.T) { check(t, html.Details, html.Summary) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralDisclosure, neutralDiscloser) })
}

func TestAPressOnItsDiscloserOpensAndClosesADisclosure(t *testing.T) {
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		toggled := 0
		head := title(ui.Text("The old well"))
		inside := html.P(ui.Text("Bring three buckets."))
		n := fold(head, inside, ui.OnToggle(func() { toggled++ }))
		l := liveDoc(t, n)
		assert.False(t, l.doc.Open(n))
		assert.Positive(t, l.doc.BorderBox(head).H)
		assert.Zero(t, l.doc.BorderBox(inside).H, "closed")

		l.clickAt(head)
		assert.True(t, l.doc.Open(n))
		assert.Positive(t, l.doc.BorderBox(inside).H)
		assert.True(t, l.doc.Focused(head))
		assert.Equal(t, []*ui.Node{head}, l.clicks)

		l.key(input.KeyEnter)
		assert.False(t, l.doc.Open(n), "Enter")
		assert.Zero(t, l.doc.BorderBox(inside).H)

		l.key(input.KeySpace)
		assert.True(t, l.doc.Open(n), "Space")
		assert.Equal(t, 3, toggled)
	})
}

func TestAClosedDisclosureHidesEverythingButItsFirstDiscloser(t *testing.T) {
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		first := title(ui.Text("First"))
		second := title(ui.Text("Second"))
		shown := html.Div(css.Style("display: block !important"), ui.Text("inside"))
		n := fold(first, ui.Text("bare text"), second, shown)
		l := liveDoc(t, n)
		assert.InDelta(t, l.doc.BorderBox(first).H, l.doc.BorderBox(n).H, 0.01, "its bare text takes no room")
		assert.Zero(t, l.doc.BorderBox(second).H)
		assert.Zero(t, l.doc.BorderBox(shown).H, "whatever its display")

		l.doc.SetOpen(n, true)
		l.frames(2)
		assert.Positive(t, l.doc.BorderBox(second).H)
		assert.Positive(t, l.doc.BorderBox(shown).H)
	})
}

func TestTheBareTextOfADisclosureShowsOnlyWhileItIsOpen(t *testing.T) {
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		for _, display := range []string{"block", "inline", "flex", "contents"} {
			head := title(ui.Text("The old well"))
			n := fold(css.Style("display: "+display), head, ui.Text("Bring three buckets."))
			bare := n.Children()[1]
			l := liveDoc(t, html.Div(n))
			shown := func() bool {
				return len(l.doc.TextRects(bare, 0, 5)) > 0
			}
			assert.False(t, shown(), "closed, display %s", display)

			l.clickAt(head)
			assert.True(t, shown(), "open, display %s", display)

			l.clickAt(head)
			assert.False(t, shown(), "closed again, display %s", display)
		}
	})
}

func TestADisclosuresOpenAttributeAndStateFollowIt(t *testing.T) {
	const sheet = ":open { color: rgb(255, 0, 0) }"
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		n := fold(ui.Open(), title(ui.Text("The old well")))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, n)
		assert.True(t, l.doc.Open(n), "started open")
		assert.Equal(t, paintedRed, l.colorOf(t, n))

		l.doc.SetOpen(n, false)
		l.frames(2)
		_, open := n.Attr("open")
		assert.False(t, open)
		assert.NotEqual(t, paintedRed, l.colorOf(t, n))
	})
}

func TestAutomationPressesADiscloserNamedByItsText(t *testing.T) {
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		n := fold(title(ui.Text("Old well")), html.P(ui.Text("inside")))
		l := liveDoc(t, n)
		require.Equal(t, []string{"Old well"}, l.roles(automation.RoleButton))

		l.act(t, "old-well", automation.ActPress)

		assert.True(t, l.doc.Open(n))
	})
}

func TestADiscloserOpensOnlyWhatItIsAChildOf(t *testing.T) {
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		inner := title(ui.Text("Inner"))
		nested := fold(inner, ui.Text("deep"))
		n := fold(ui.Open(), title(ui.Text("Outer")), nested)
		alone := title(ui.Text("Alone"))
		l := liveDoc(t, n, alone)

		l.clickAt(inner)
		assert.True(t, l.doc.Open(nested))
		assert.True(t, l.doc.Open(n), "the outer one stays open")

		l.clickAt(alone)
		assert.Equal(t, []*ui.Node{inner, alone}, l.clicks, "alone, it only clicks")
	})
}

func TestDiscloseReadsBackAndGivesNoLook(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(html.Details()), ui.BehaviourOf(neutralDisclosure()))
	assert.Equal(t, ui.BehaviourOf(html.Summary()), ui.BehaviourOf(neutralDiscloser()))
	assert.Equal(t, "disclosure", ui.BehaviourOf(neutralDisclosure()).String())
	assert.Equal(t, "discloser", ui.BehaviourOf(neutralDiscloser()).String())

	bare := ui.Element("x-bare", ui.Discloser(), ui.Text("Well"))
	word := html.Span(ui.Text("Well"))
	liveDoc(t, html.Div(bare), html.Div(word))
	assert.InDelta(t, dom.BorderBoxOf(word).W, dom.BorderBoxOf(bare).W, 0.01, "no triangle")
}

func TestADiscloserWithNothingToOpenOnlyClicks(t *testing.T) {
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		alone := title(ui.Text("Alone"))
		inBlock := title(ui.Text("In a block"))
		inButton := title(ui.Text("In a button"))
		first := title(ui.Text("First"))
		second := title(ui.Text("Second"))
		deeper := title(ui.Text("Deeper"))
		n := fold(ui.Open(), first, second, html.Div(deeper))
		l := liveDoc(t, alone, html.Div(inBlock), html.Button(inButton), n)

		for _, head := range []*ui.Node{alone, inBlock, inButton, second, deeper} {
			l.clicks = nil
			l.clickAt(head)
			l.key(input.KeyEnter)

			require.Len(t, l.clicks, 2, "%s: the click, then Enter", head.Text())
			assert.Same(t, head, l.clicks[0])
			assert.Same(t, head, l.clicks[1])
			assert.True(t, l.doc.Open(n), "%s opens and closes nothing", head.Text())
		}

		l.clickAt(first)
		assert.False(t, l.doc.Open(n), "the first one does")
	})
}

func TestTheBareTextFollowsSetOpenAndTheOpenAttribute(t *testing.T) {
	ways := map[string]func(l *live, n *ui.Node, on bool){
		"SetOpen": func(l *live, n *ui.Node, on bool) {
			l.doc.SetOpen(n, on)
		},
		"attribute": func(_ *live, n *ui.Node, on bool) {
			if on {
				n.SetAttr("open", "")
				return
			}
			n.RemoveAttr("open")
		},
	}
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		for way, set := range ways {
			t.Run(way, func(t *testing.T) {
				n := fold(title(ui.Text("The old well")), ui.Text("Bring three buckets."))
				bare := n.Children()[1]
				after := html.Div(ui.Text("after"))
				l := liveDoc(t, n, after)
				closed := l.doc.BorderBox(after).Y

				for range 2 {
					set(l, n, true)
					l.frames(2)
					assert.True(t, l.doc.Open(n))
					assert.NotEmpty(t, l.doc.TextRects(bare, 0, 5), "open")
					assert.Greater(t, l.doc.BorderBox(after).Y, closed)

					set(l, n, false)
					l.frames(2)
					assert.False(t, l.doc.Open(n))
					assert.Empty(t, l.doc.TextRects(bare, 0, 5), "closed")
					assert.InDelta(t, closed, l.doc.BorderBox(after).Y, 0.01)
				}
			})
		}
	})
}

func TestADisclosureTellsThatItsOpenAttributeOpenedOrClosedIt(t *testing.T) {
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		var told []bool
		n := fold(title(ui.Text("The old well")), ui.Text("Bring three buckets."))
		l := liveDoc(t, n)
		ui.OnToggle(func() { told = append(told, l.doc.Open(n)) }).Apply(n)

		n.SetAttr("open", "")
		l.frames(3)
		assert.Equal(t, []bool{true}, told, "set, once")

		n.SetAttr("open", "open")
		l.frames(3)
		assert.Equal(t, []bool{true}, told, "another value changes nothing")

		n.RemoveAttr("open")
		l.frames(3)
		assert.Equal(t, []bool{true, false}, told, "removed")

		n.SetAttr("open", "")
		n.RemoveAttr("open")
		l.frames(3)
		assert.Equal(t, []bool{true, false}, told, "set and removed between two frames")
	})
}

func TestADisclosureSaysNothingOfStartingOpenNorOfSetOpen(t *testing.T) {
	onEachDisclosure(t, func(t *testing.T, fold, title liner) {
		toggled := 0
		n := fold(ui.Open(), title(ui.Text("The old well")), ui.OnToggle(func() { toggled++ }))
		l := liveDoc(t, n)
		l.frames(2)
		assert.Zero(t, toggled, "started open")

		l.doc.SetOpen(n, false)
		l.frames(2)
		l.doc.SetOpen(n, true)
		l.frames(2)
		assert.Zero(t, toggled, "SetOpen")
	})
}

func TestASummaryStandsFirstWhereverItIsWritten(t *testing.T) {
	above := html.Button(ui.Text("Above"))
	head := html.Summary(ui.Text("The old well"))
	below := html.Button(ui.Text("Below"))
	n := html.Details(ui.Text("\n"), html.Div(above), head, html.Div(below))
	l := liveDoc(t, n)
	assert.Zero(t, l.doc.BorderBox(above).H, "closed")
	top := l.doc.BorderBox(head).Y

	l.clickAt(head)
	assert.InDelta(t, top, l.doc.BorderBox(head).Y, 0.01, "the summary stays")
	assert.Greater(t, l.doc.BorderBox(above).Y, l.doc.BorderBox(head).Y)
	assert.Greater(t, l.doc.BorderBox(below).Y, l.doc.BorderBox(above).Y)

	for _, next := range []*ui.Node{above, below} {
		l.key(input.KeyTab)
		assert.True(t, l.doc.Focused(next), "Tab goes on in the order shown")
	}
}

func TestASummaryFollowsTheChangesRoundIt(t *testing.T) {
	first := html.Summary(ui.Text("First"))
	text := html.P(ui.Text("Bring three buckets."))
	n := html.Details(ui.Open(), text, first)
	l := liveDoc(t, n)
	assert.Greater(t, l.doc.BorderBox(text).Y, l.doc.BorderBox(first).Y)

	second := html.Summary(ui.Text("Second"))
	n.Append(second)
	l.frames(2)
	assert.Greater(t, l.doc.BorderBox(second).Y, l.doc.BorderBox(text).Y, "a second one stands where it is written")

	first.Remove()
	l.frames(2)
	assert.Greater(t, l.doc.BorderBox(text).Y, l.doc.BorderBox(second).Y, "now the first")
}

func TestANeutralDisclosureKeepsTheOrderItIsWrittenIn(t *testing.T) {
	text := html.Div(ui.Text("Bring three buckets."))
	head := neutralDiscloser(ui.Text("The old well"))
	liveDoc(t, neutralDisclosure(ui.Open(), text, head))

	assert.Greater(t, dom.BorderBoxOf(head).Y, dom.BorderBoxOf(text).Y)
}
