package ui_test

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// markedSheet has the selectors that read an element from another: before it, beside it,
// above it, by its place and by what it holds.
const markedSheet = `
li { --v: 1px; }
.a { color: rgb(1, 2, 3); }
.b { padding-left: 3px; }
.c { display: none; }
.d { --v: 4px; font-size: 20px; }
.a + li { margin-left: 5px; }
.b ~ .d { border-left: 2px solid red; }
.c .a { opacity: 0.5; }
ul.d > li { width: calc(100px + var(--v)); }
li:nth-child(3n) { padding-top: 1px; }
li:nth-last-child(5) { padding-top: 2px; }
li:nth-child(2 of .a) { height: 9px; }
li:has(.b) { padding-right: 4px; }
li:has(+ .d) { margin-right: 6px; }
ul:has(> .c) { padding-bottom: 7px; }
li:empty { min-height: 2px; }
[data-n="1"] { text-indent: 3px; }
.e::before { content: "x"; }
ul { counter-reset: rows; }
li { counter-increment: rows; }
.b { counter-increment: rows 90; }
.e::after { content: counter(rows); }
ul.e { container-type: inline-size; width: 300px; }
ul.a.e { width: 150px; }
@container (min-width: 200px) { .d { height: 12px; } li:has(.a) { margin-top: 1px; } }
`

// markedPage is a list of many rows, some holding a list of many rows themselves.
func markedPage(r *rand.Rand) *ui.Node {
	outer := html.Ul()
	for i := range 40 + r.IntN(20) {
		row := html.Li(ui.Text(fmt.Sprint(i)))
		if i%9 == 0 {
			inner := html.Ul()
			for j := range 34 + r.IntN(10) {
				inner.Append(html.Li(ui.Text(fmt.Sprint(j))))
			}
			row.Append(inner)
		}
		outer.Append(row)
	}

	return outer
}

// copied is a new tree like n's.
func copied(n *ui.Node) *ui.Node {
	if n.IsText() {
		return dom.NewText(n.Text())
	}
	c := dom.NewElement(dom.TagOf(n))
	for _, class := range dom.ClassNames(n) {
		c.AddClass(class)
	}
	if number, has := n.Attr("data-n"); has {
		c.SetAttr("data-n", number)
	}
	for _, child := range n.Children() {
		c.Append(copied(child))
	}

	return c
}

// listElements are n and the elements below it, in order.
func listElements(n *ui.Node) []*ui.Node {
	all := []*ui.Node{n}
	for below := range n.Descendants() {
		if !below.IsText() {
			all = append(all, below)
		}
	}

	return all
}

// change makes one change to an element of the page, or takes one out, or puts one back.
func change(r *rand.Rand, page *ui.Node, out []*ui.Node) []*ui.Node {
	all := listElements(page)
	n := all[r.IntN(len(all))]
	class := string("abcde"[r.IntN(5)])

	switch r.IntN(8) {
	case 0, 1, 2:
		if n.HasClass(class) {
			n.RemoveClass(class)
		} else {
			n.AddClass(class)
		}
	case 3:
		n.SetAttr("data-n", fmt.Sprint(r.IntN(3)))
	case 4:
		if n != page {
			n.AddClass(class)
			parent := n.Parent()
			n.Remove()
			parent.Append(n)
		}
	case 5:
		if n != page && len(all) > 60 {
			n.AddClass(class)
			n.Remove()
			out = append(out, n)
		}
	case 6:
		if len(out) > 0 {
			back := out[len(out)-1]
			out = out[:len(out)-1]
			page.InsertBefore(back, dom.ChildAt(page, r.IntN(dom.ChildCount(page))))
		}
	default:
		if first := dom.FirstChild(n); first != nil && first.IsText() {
			first.SetText(fmt.Sprint("text ", r.IntN(100)))
		}
	}

	return out
}

// A page of long lists, changed at random between reads and layouts, is as one built fresh
// is, and after each layout nothing of it is left marked.
func TestPagesOfLongListsRestyleAsFreshOnes(t *testing.T) {
	t.Parallel()
	const pages, changes = 12, 60
	size := geom.V2(500, 400)

	for seed := range uint64(pages) {
		r := rand.New(rand.NewPCG(seed, 5))
		doc := usual.Document(css.CSS(markedSheet))
		page := markedPage(r)
		doc.Body().Append(page)
		doc.Layout(size)

		var out []*ui.Node
		for step := range changes {
			for range 1 + r.IntN(3) {
				out = change(r, page, out)
			}
			all := listElements(page)
			if r.IntN(2) == 0 {
				css.ComputedValue(doc, all[r.IntN(len(all))], "opacity")
			}
			if r.IntN(3) == 0 {
				continue
			}
			doc.Layout(size)

			fresh := usual.Document(css.CSS(markedSheet))
			like := copied(page)
			fresh.Body().Append(like)
			fresh.Layout(size)
			for i, want := range listElements(like) {
				at := fmt.Sprintf("seed %d, step %d, element %d, %v", seed, step, i, dom.ClassNames(all[i]))
				got, wanted := dom.Data(all[i]), dom.Data(want)
				require.Equal(t, wanted.Style == nil, got.Style == nil, at)
				require.True(t, wanted.Style == nil || wanted.Style.Equal(got.Style), at)
				require.Equal(t, dom.BorderBoxOf(want), dom.BorderBoxOf(all[i]), at)
				if got.Style != nil {
					require.Zero(t, got.Dirty, "%s is left marked", at)
				}
				require.False(t, dom.ListsMarked(all[i]), "%s keeps a list", at)
			}
		}
	}
}

// A marked element taken out is let go once a frame is drawn, though its list is hidden.
func TestAMarkedElementTakenOutIsLetGo(t *testing.T) {
	for _, display := range []string{"block", "none"} {
		list := html.Ul()
		list.SetAttr("style", "display: "+display)
		for range 50 {
			list.Append(html.Li())
		}
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(".a { color: red; }")}, list)

		gone := func() weak.Pointer[ui.Node] {
			row := dom.ChildAt(list, 20)
			row.AddClass("a")
			row.Remove()

			return weak.Make(row)
		}()
		l.frames(2)
		l.doc.Body().Append(html.P(ui.Text("new"))) // what the last layout dropped is kept until the next
		l.frames(2)
		runtime.GC()
		runtime.GC()

		assert.Nil(t, gone.Value(), display)
		runtime.KeepAlive(l)
	}
}

// One row changed among very many has no more nodes looked at than among few, by a read
// before the frame and by the frame after it, unless a selector reads it from beside.
func TestARowChangedAmongManyVisitsNoMoreThanAmongFew(t *testing.T) {
	type visits struct{ read, readAgain, frame int }
	visited := func(rows int, sheet string) visits {
		list := html.Ul()
		for range rows {
			list.Append(html.Li())
		}
		doc := usual.Document(css.CSS(sheet))
		doc.Body().Append(list)
		doc.Layout(geom.V2(400, 300))
		children := list.Children()
		row, other := children[rows/2], children[rows/3]
		counted := func(work func()) int {
			before := ui.Visited(doc)
			work()

			return ui.Visited(doc) - before
		}
		read := func() { css.ComputedValue(doc, other, "position") }

		row.SetAttr("style", "color: red")
		first := counted(read)
		other.SetAttr("style", "color: red")
		again := counted(read)
		row.SetAttr("style", "color: blue")
		frame := counted(func() { doc.Layout(geom.V2(400, 300)) })

		return visits{read: first, readAgain: again, frame: frame}
	}
	const plain = "li { color: green; } ul:has(.never) { color: red; }"

	few, many := visited(100, plain), visited(20_000, plain)
	assert.Equal(t, few, many)
	assert.LessOrEqual(t, max(many.read, many.readAgain, many.frame), 6)

	beside := visited(100, "[style] + li { width: 10px; }")
	assert.Greater(t, beside.read, 100, "a selector that reads from beside")
}

// A row that no one marked follows the one before it, which is, whichever of the marked
// rows was marked first.
func TestARowBesideAMarkedOneFollowsWhicheverWasMarkedFirst(t *testing.T) {
	for _, order := range [][]int{{10, 30}, {30, 10}} {
		doc := usual.Document(css.CSS("li { width: 10px; } .a + li { width: 20px; } .b { color: red; }"))
		list := html.Ul()
		for range 100 {
			list.Append(html.Li())
		}
		doc.Body().Append(list)
		doc.Layout(geom.V2(400, 300))
		rows := list.Children()

		for _, at := range order {
			rows[at].AddClass(map[int]string{10: "a", 30: "b"}[at])
		}
		doc.Layout(geom.V2(400, 300))

		assert.InDelta(t, 20, doc.BorderBox(rows[11]).W, 0.01, "marked in the order %v", order)
		assert.InDelta(t, 10, doc.BorderBox(rows[31]).W, 0.01)
	}
}
