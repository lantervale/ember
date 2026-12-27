package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// Measure only: what the trace says of a class read above its subject, of
// a sibling and of a child added.
func TestTheRestyleTraceNamesWhatReached(t *testing.T) {
	root, list := dom.NewElement(dom.Div), dom.NewElement(dom.Div)
	list.SetID("list")
	list.AddClass("box")
	root.Append(list)
	for range 60 {
		item := dom.NewElement(dom.Div)
		item.AddClass("item")
		list.Append(item)
	}
	tr := NewTransitions()
	sheets := []*Sheet{sheet(t, ".open .item { width: 1px } .first ~ .item { height: 1px } .open { color: red }")}
	tr.Compute(root, sheets)
	t.Log(strings.Join(tr.WholeRestyles(), "\n"))

	list.AddClass("open")
	tr.Compute(root, sheets)
	got := strings.Join(tr.WholeRestyles(), "\n")
	t.Log(got)
	assert.Contains(t, got, "div > div#list.box.open [.open")
	assert.Contains(t, got, "60 under")

	list.Children()[0].AddClass("first")
	tr.Compute(root, sheets)
	got = strings.Join(tr.WholeRestyles(), "\n")
	t.Log(got)
	assert.Contains(t, got, "siblings after it, whole: 59 under")

	list.Append(dom.NewElement(dom.Div))
	tr.Compute(root, sheets)
	got = strings.Join(tr.WholeRestyles(), "\n")
	t.Log(got)
	assert.Contains(t, got, "children changed")
	tr.Compute(root, sheets)
	assert.Empty(t, tr.WholeRestyles())
}

func TestTheRestyleTraceNamesTheReadersAndTheAnswers(t *testing.T) {
	root, list := dom.NewElement(dom.Div), dom.NewElement(dom.Div)
	root.Append(list)
	for range 60 {
		item := dom.NewElement(dom.Div)
		item.AddClass("item")
		list.Append(item)
	}
	tr := NewTransitions()
	sheets := []*Sheet{sheet(t, "div:has(.open) .item { width: 1px } div:has(.shut) .rare { width: 1px }")}
	tr.Compute(root, sheets)
	t.Log(strings.Join(tr.WholeRestyles(), "\n"))

	list.Children()[0].AddClass("open")
	tr.Compute(root, sheets)
	got := strings.Join(tr.WholeRestyles(), "\n")
	t.Log(got)
	assert.Contains(t, got, "part :has read by (60 elements) div:has(.open) .item")
	assert.Contains(t, got, "part has turned false>true")

	list.Children()[1].AddClass("open")
	tr.Compute(root, sheets)
	got = strings.Join(tr.WholeRestyles(), "\n")
	t.Log(got)
	assert.Contains(t, got, "0 turned")
}
