package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// hashesFollow checks that the hashes n keeps are those of its names.
func hashesFollow(t *testing.T, n *dom.Node, after string) {
	t.Helper()
	for _, c := range dom.ClassesOf(n) {
		assert.Equal(t, dom.NameHash('c', c.Name), c.Hash, after)
	}
	for _, a := range dom.AttributesOf(n) {
		assert.Equal(t, dom.NameHash('a', a.Name), a.Hash, after)
	}
	if n.ID() != "" {
		assert.Equal(t, dom.NameHash('i', n.ID()), dom.IDHash(n), after)
	}
}

func TestTheHashesFollowTheNames(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	steps := []struct {
		name string
		do   func()
	}{
		{"an id", func() { n.SetAttr("id", "one") }},
		{"another id", func() { n.SetAttr("id", "two") }},
		{"a class list", func() { n.SetAttr("class", "a b c") }},
		{"a class added", func() { n.AddClass("d") }},
		{"a class added again", func() { n.AddClass("a") }},
		{"a class taken from the middle", func() { n.RemoveClass("b") }},
		{"an attribute", func() { n.SetAttr("data-x", "1") }},
		{"two more", func() { n.SetAttr("data-y", "1"); n.SetAttr("data-z", "1") }},
		{"an attribute's value changed", func() { n.SetAttr("data-x", "2") }},
		{"an attribute taken from the middle", func() { n.RemoveAttr("data-y") }},
		{"a shorter class list", func() { n.SetAttr("class", "e") }},
		{"no class", func() { n.SetAttr("class", "") }},
	}
	for _, step := range steps {
		step.do()
		hashesFollow(t, n, step.name)
	}
}
