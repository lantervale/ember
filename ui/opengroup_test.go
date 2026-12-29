package ui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// questions is a page of a few details, each of which says as it is heard of.
type questions struct {
	live   *live
	around *ui.Node
	heard  []string
}

func newQuestions(t *testing.T, folds ...*ui.Node) *questions {
	t.Helper()
	q := &questions{}
	q.around = html.Div(
		ui.OnAttributeWritten(func(e ui.Event) { q.heard = append(q.heard, "written "+e.Node.ID()) }),
	)
	for _, fold := range folds {
		ui.OnToggle(func() { q.heard = append(q.heard, "toggled "+fold.ID()) }).Apply(fold)
		q.around.Append(fold)
	}
	q.live = liveDoc(t, q.around)
	q.heard = nil

	return q
}

func question(id, name string, args ...ui.Arg) *ui.Node {
	fold := html.Details(ui.ID(id), ui.Attr("name", name), html.Summary(ui.Text(id)), html.P(ui.Text("inside")))
	for _, arg := range args {
		arg.Apply(fold)
	}

	return fold
}

// open are the ids of the open ones, as their attribute says it and as the Document does.
func (q *questions) open(t *testing.T) string {
	t.Helper()
	var ids []string
	for _, fold := range q.around.Children() {
		_, says := fold.Attr("open")
		assert.Equal(t, says, q.live.doc.Open(fold), fold.ID())
		if says {
			ids = append(ids, fold.ID())
		}
	}

	return strings.Join(ids, " ")
}

func (q *questions) takeHeard() []string {
	heard := q.heard
	q.heard = nil

	return heard
}

func TestADetailsAPersonOpensClosesTheOtherOfItsName(t *testing.T) {
	a, b := question("a", "g"), question("b", "g", ui.Open())
	apart, unnamed := question("c", "G", ui.Open()), question("d", "", ui.Open())
	q := newQuestions(t, a, b, apart, unnamed, question("e", "", ui.Open()))
	assert.Equal(t, "b c d e", q.open(t), "a name counts as written, and none is no name")

	q.live.clickAt(a.Children()[0])
	assert.Equal(t, "a c d e", q.open(t))
	assert.Equal(t, []string{"written a", "written b", "toggled a", "toggled b"}, q.takeHeard())

	q.live.clickAt(a.Children()[0])
	assert.Equal(t, "c d e", q.open(t), "none has to be open")
	assert.Equal(t, []string{"written a", "toggled a"}, q.takeHeard())
}

func TestOfTheDetailsOfOneNameTheFirstStartsOpen(t *testing.T) {
	q := newQuestions(t, question("a", "g"), question("b", "g", ui.Open()), question("c", "g", ui.Open()))

	assert.Equal(t, "b", q.open(t))
}

func TestADetailsAProgramOpensClosesTheOther(t *testing.T) {
	open := func(fold *ui.Node) { fold.SetAttr("open", "") }
	for _, c := range []struct {
		name  string
		act   func(q *questions, a, b, c *ui.Node)
		want  string
		heard []string
	}{
		{
			"by its attribute", func(_ *questions, a, _, _ *ui.Node) { open(a) },
			"a", []string{"toggled a", "written b", "toggled b"},
		},
		{
			"after the open one", func(_ *questions, _, _, c *ui.Node) { open(c) },
			"c", []string{"toggled c", "written b", "toggled b"},
		},
		{
			"by SetOpen, which says nothing", func(q *questions, a, _, _ *ui.Node) { q.live.doc.SetOpen(a, true) },
			"a", []string{"written a", "written b"},
		},
		{
			"having closed the open one itself", func(_ *questions, a, b, _ *ui.Node) {
				b.RemoveAttr("open")
				open(a)
			},
			"a", []string{"toggled a", "toggled b"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			first, second, third := question("a", "g"), question("b", "g", ui.Open()), question("c", "g")
			q := newQuestions(t, first, second, third)

			c.act(q, first, second, third)
			q.live.frames(2)

			assert.Equal(t, c.want, q.open(t))
			assert.Equal(t, c.heard, q.takeHeard())
		})
	}
}

func TestADetailsThatJoinsAGroupClosesItself(t *testing.T) {
	for _, first := range []bool{true, false} {
		t.Run(fmt.Sprintf("put first %v", first), func(t *testing.T) {
			held, named := question("held", "g", ui.Open()), question("named", "z", ui.Open())
			q := newQuestions(t, named, held)
			assert.Equal(t, "named held", q.open(t))

			named.SetAttr("name", "g")
			q.live.frames(2)
			assert.Equal(t, "held", q.open(t), "it took the name")

			put := question("put", "g", ui.Open())
			if first {
				q.around.InsertBefore(put, named)
			} else {
				q.around.Append(put)
			}
			q.live.frames(2)
			assert.Equal(t, "held", q.open(t), "it came in open")

			held.Remove()
			put.SetAttr("open", "")
			q.live.frames(2)
			assert.Equal(t, "put", q.open(t), "the one that was open is gone")
		})
	}
}
