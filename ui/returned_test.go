package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

const returningSheet = `
	#card, #label { color: rgb(255, 0, 0); transition: color 10s linear }
	#card.blue, #label.blue { color: rgb(0, 0, 255) }
	.fades { animation: fade 10s linear }
	@keyframes fade { from { opacity: 0 } to { opacity: 1 } }
`

// returning is a page of two lists, the first holding a card with a label in it.
type returning struct {
	*live
	list, other, card, label, last *ui.Node
}

func returningPage(t *testing.T) *returning {
	t.Helper()

	r := &returning{
		list:  html.Div(ui.ID("list")),
		other: html.Div(ui.ID("other")),
		card:  html.Div(ui.ID("card")),
		label: html.Span(ui.ID("label"), ui.Text("Words")),
		last:  html.P(ui.ID("last")),
	}
	r.card.Append(r.label)
	r.list.Append(r.card, r.last)
	r.live = liveDocWith(t, []ui.DocumentOption{css.CSS(returningSheet)}, r.list, r.other)

	return r
}

// read has the page styled, as a script that asks for a style does.
func (r *returning) read() { r.moving(r.last) }

// moving is whether the colour of n is on its way.
func (r *returning) moving(n *ui.Node) bool {
	const there = "#0000ff"
	color, _ := css.ComputedValue(r.doc, n, "color")

	return color != there
}

// returns are what a page does to a card, in Go and as the script Chrome runs, and whether the
// colours of the card and of its label are on their way then. The answers are Chrome 158's.
func returns() []returnCase {
	blue := func(nodes ...*ui.Node) {
		for _, n := range nodes {
			n.AddClass("blue")
		}
	}

	return []returnCase{
		{
			"it stays",
			func(r *returning) { blue(r.card, r.label) },
			`blue(card, label)`,
			true, true,
		},
		{
			"out, changed and in",
			func(r *returning) {
				r.card.Remove()
				blue(r.card, r.label)
				r.list.Append(r.card)
			},
			`card.remove(); blue(card, label); list.append(card)`,
			false, false,
		},
		{
			"changed, out and in",
			func(r *returning) {
				blue(r.card, r.label)
				r.card.Remove()
				r.list.InsertBefore(r.card, r.last)
			},
			`blue(card, label); card.remove(); list.insertBefore(card, last)`,
			false, false,
		},
		{
			"a style read while it is out",
			func(r *returning) {
				r.card.Remove()
				r.read()
				blue(r.card, r.label)
				r.list.Append(r.card)
			},
			`card.remove(); read(); blue(card, label); list.append(card)`,
			false, false,
		},
		{
			"out for some frames",
			func(r *returning) {
				r.card.Remove()
				r.frames(3)
				blue(r.card, r.label)
				r.list.Append(r.card)
			},
			`card.remove(); list.offsetWidth; blue(card, label); list.append(card)`,
			false, false,
		},
		{
			"to another list",
			func(r *returning) {
				blue(r.card, r.label)
				r.other.Append(r.card)
			},
			`blue(card, label); other.append(card)`,
			false, false,
		},
		{
			"put in where it stands",
			func(r *returning) {
				blue(r.card, r.label)
				r.list.InsertBefore(r.card, r.last)
			},
			`blue(card, label); list.insertBefore(card, last)`,
			false, false,
		},
		{
			"out and in on its way",
			func(r *returning) {
				blue(r.card, r.label)
				r.read()
				r.card.Remove()
				r.list.Append(r.card)
			},
			`blue(card, label); read(); card.remove(); list.append(card)`,
			false, false,
		},
		{
			"its list out and in",
			func(r *returning) {
				blue(r.card, r.label)
				r.other.Append(r.list)
			},
			`blue(card, label); other.append(list)`,
			false, false,
		},
		{
			"its label alone out and in",
			func(r *returning) {
				blue(r.card, r.label)
				r.card.Append(r.label)
			},
			`blue(card, label); card.append(label)`,
			true, false,
		},
		{
			"changed once it is back",
			func(r *returning) {
				r.other.Append(r.card)
				r.read()
				blue(r.card, r.label)
			},
			`other.append(card); read(); blue(card, label)`,
			true, true,
		},
		{
			"moved",
			func(r *returning) {
				blue(r.card, r.label)
				dom.MoveBefore(r.other, r.card, nil)
			},
			`blue(card, label); other.moveBefore(card, null)`,
			true, true,
		},
		{
			"moved on its way",
			func(r *returning) {
				blue(r.card, r.label)
				r.read()
				dom.MoveBefore(r.list, r.last, r.card)
				dom.MoveBefore(r.list, r.card, r.last)
			},
			`blue(card, label); read(); list.moveBefore(last, card); list.moveBefore(card, last)`,
			true, true,
		},
		{
			"out and in, then moved",
			func(r *returning) {
				blue(r.card, r.label)
				r.list.Append(r.card)
				dom.MoveBefore(r.other, r.card, nil)
			},
			`blue(card, label); list.append(card); other.moveBefore(card, null)`,
			false, false,
		},
	}
}

type returnCase struct {
	name        string
	act         func(r *returning)
	script      string
	card, label bool
}

func TestAnElementPutInAgainMovesFromNothing(t *testing.T) {
	for _, c := range returns() {
		t.Run(c.name, func(t *testing.T) {
			r := returningPage(t)

			c.act(r)

			assert.Equal(t, c.card, r.moving(r.card), "the card")
			assert.Equal(t, c.label, r.moving(r.label), "its label")
		})
	}
}

func TestAnAnimationOfAnElementPutInAgainStartsAnew(t *testing.T) {
	for name, c := range map[string]struct {
		act  func(r *returning)
		anew bool
	}{
		"out and in":      {func(r *returning) { r.list.Append(r.card) }, true},
		"its list":        {func(r *returning) { r.other.Append(r.list) }, true},
		"moved":           {func(r *returning) { dom.MoveBefore(r.list, r.card, nil) }, false},
		"another element": {func(r *returning) { r.list.Append(r.last) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := returningPage(t)
			r.label.AddClass("fades")
			const half = 300
			r.frames(half)
			require.InDelta(t, 0.5, r.opacity(r.label), 0.05)

			c.act(r)
			r.frames(2)

			assert.Equal(t, c.anew, r.opacity(r.label) < 0.1, "%v", r.opacity(r.label))
		})
	}
}

func (r *returning) opacity(n *ui.Node) float64 {
	return float64(ui.ShownOpacity(n))
}
