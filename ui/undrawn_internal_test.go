package ui

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// besideScripts reads what stands round an element in each way a selector can.
const besideScripts = `
	x-gone { display: none !important; }
	.gone { display: none; }
	.row { display: flex; gap: 3px; }
	.inline { display: inline-block; }
	div:nth-child(2n) { padding-left: 5px; }
	div:nth-last-child(3) { padding-top: 2px; }
	span:first-child { padding-left: 7px; }
	div:last-child { margin-left: 4px; }
	div:only-child { margin-top: 3px; }
	.on + div { padding-right: 6px; }
	.on ~ span { padding-left: 11px; }
	:empty + span { padding-right: 2px; }
	div:empty { height: 9px; }
	div:has(> .on) { margin-bottom: 5px; }
	div:has(+ .on) { padding-bottom: 8px; }
	[data-on] + div { margin-top: 6px; }
	div:nth-child(2 of .on) { padding-top: 13px; }
	.mark::before { content: "* "; }
`

// ofPage is an element of HTML as a program that reads web pages makes it.
func ofPage(name string, args ...Arg) *Node {
	n := dom.NewElementNS("http://www.w3.org/1999/xhtml", name)
	for _, a := range args {
		a.Apply(n)
	}

	return n
}

// scriptedPage is a random page in which some elements are named undrawn.
type scriptedPage struct {
	d       *Document
	r       *rand.Rand
	undrawn string
	all     []*Node
}

func newScriptedPage(seed uint64, undrawn string) *scriptedPage {
	p := &scriptedPage{
		d:       usualDocument(sheetText(besideScripts)),
		r:       rand.New(rand.NewPCG(seed, 1656)),
		undrawn: undrawn,
	}
	p.d.Body().Append(p.grown(4, "div"))

	return p
}

func (p *scriptedPage) grown(depth int, name string) *Node {
	made := p.one(name)
	if name == p.undrawn {
		return made
	}
	for range p.r.IntN(depth + 1) {
		made.Append(p.grown(depth-1, p.name()))
	}

	return made
}

// name is the name of an element to make, the undrawn one time in three.
func (p *scriptedPage) name() string {
	names := []string{p.undrawn, "div", "span"}

	return names[p.r.IntN(len(names))]
}

// one is an element of that name that holds a word or nothing.
func (p *scriptedPage) one(name string) *Node {
	made := ofPage(name)
	if p.r.IntN(3) > 0 {
		made.Append(dom.NewText(fmt.Sprint("word ", len(p.all), " ")))
	}
	p.all = append(p.all, made)

	return made
}

// step does one thing to the page, the same for the same seed.
func (p *scriptedPage) step() {
	n := p.all[p.r.IntN(len(p.all))]
	classes := []string{"on", "on", "on", "gone", "row", "inline", "mark"}
	switch p.r.IntN(8) {
	case 0, 1:
		turn(n, classes[p.r.IntN(len(classes))])
	case 2:
		turnOn(n)
	case 3:
		n.SetText([]string{"", "other words "}[p.r.IntN(2)])
	case 4:
		n.Remove()
	case 5:
		p.put(n)
	case 6, 7:
		p.move(n)
	}
}

// move puts n at the end of another element, an undrawn one too, unless n holds that.
func (p *scriptedPage) move(n *Node) {
	to := p.all[p.r.IntN(len(p.all))]
	for above := to; above != nil; above = above.Parent() {
		if above == n {
			return
		}
	}

	to.Append(n)
}

// put places a new element beside n, or in it at the end.
func (p *scriptedPage) put(n *Node) {
	parent := n.Parent()
	if parent != nil && p.r.IntN(2) == 0 {
		parent.InsertBefore(p.one(p.name()), n)

		return
	}
	if n.TagName() != p.undrawn {
		n.Append(p.one(p.name()))
	}
}

// neverDraws reports whether n is in the page and is an undrawn element, or in one.
func (p *scriptedPage) neverDraws(n *Node) bool {
	undrawn := false
	for ; n != nil; n = n.Parent() {
		undrawn = undrawn || n.TagName() == p.undrawn
		if n == p.d.Body() {
			return undrawn
		}
	}

	return false
}

// copied is the text of the page, as select all and copy give it.
func (p *scriptedPage) copied() string {
	p.d.SelectAll()

	return p.d.Selection().Text
}

// TestAPageWithScriptsIsAsOneWithHiddenElementsInTheirPlace changes random pages step by
// step, with an element never drawn, of another kind for each page, wherever another has one
// that is display: none.
func TestAPageWithScriptsIsAsOneWithHiddenElementsInTheirPlace(t *testing.T) {
	size := geom.V2(400, 300)
	scripts := 0
	for seed := range uint64(60) {
		kinds := dom.UndrawnNames()
		kind := kinds[seed%uint64(len(kinds))]
		page, like := newScriptedPage(seed, kind), newScriptedPage(seed, "x-gone")
		for step := range 40 {
			page.step()
			like.step()
			page.d.Layout(size)
			like.d.Layout(size)

			for i, n := range page.all {
				at := fmt.Sprintf("seed %d, step %d, %s %d", seed, step, n.TagName(), i)
				require.Equal(t, dom.BorderBoxOf(like.all[i]), dom.BorderBoxOf(n), at)
				if !page.neverDraws(n) {
					continue
				}
				scripts++
				data := dom.Data(n)
				require.Nil(t, data.Style, at)
				require.Zero(t, data.Dirty, at)
				require.Nil(t, data.Placed, at)
				require.Nil(t, page.d.tree.Of[n], at)
			}
			require.Equal(t, like.copied(), page.copied(), "seed %d, step %d", seed, step)
		}
	}
	assert.Greater(t, scripts, 1000)
}

// An app may name an element of its own as it likes: it is drawn, and so is one of another
// namespace.
func TestOnlyAnElementOfAPageIsNeverDrawn(t *testing.T) {
	d := usualDocument()
	own := Element("title", Text("Quest"))
	fed := dom.NewElementNS("http://www.w3.org/2005/Atom", "title")
	fed.Append(dom.NewText("News"))
	read := ofPage("title", Text("Page"))
	d.Body().Append(own, fed, read)

	d.Layout(geom.V2(400, 300))

	assert.Positive(t, d.BorderBox(own).W)
	assert.Positive(t, d.BorderBox(fed).W)
	assert.Zero(t, d.BorderBox(read))
}

func TestAScriptAddedLaysNothingOutAgain(t *testing.T) {
	d := usualDocument()
	d.Body().Append(Div(Text("words")))
	d.Layout(geom.V2(400, 300))

	d.Body().Append(
		dom.NewOfKind(dom.KindComment, "", "what it runs"),
		ofPage("script", Text("run()")),
	)

	assert.Zero(t, dom.Data(d.Body()).Dirty&dom.DirtyLayout)
}
