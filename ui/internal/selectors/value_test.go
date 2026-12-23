package selectors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/selectors"
)

func TestTwoSelectorsBuiltOnOneAreApart(t *testing.T) {
	x := selectors.Class("x")
	y := selectors.Class("y")

	tests := []struct {
		name  string
		build func(on, with selectors.Selector) selectors.Selector
		withX string
		withY string
	}{
		{
			name: "class",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Class(with.String()[1:])
			},
			withX: ".x",
			withY: ".y",
		},
		{
			name: "id",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.ID(with.String()[1:])
			},
			withX: "#x",
			withY: "#y",
		},
		{
			name: "attribute",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Attr(selectors.Attr(with.String()[1:]))
			},
			withX: "[x]",
			withY: "[y]",
		},
		{
			name: "is",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Is(with)
			},
			withX: ":is(.x)",
			withY: ":is(.y)",
		},
		{
			name: "where",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Where(with)
			},
			withX: ":where(.x)",
			withY: ":where(.y)",
		},
		{
			name: "not",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Not(with)
			},
			withX: ":not(.x)",
			withY: ":not(.y)",
		},
		{
			name: "has",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Has(selectors.Child, with)
			},
			withX: ":has(> .x)",
			withY: ":has(> .y)",
		},
		{
			name: "child",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Child(with)
			},
			withX: " > .x",
			withY: " > .y",
		},
		{
			name: "descendant",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Descendant(with)
			},
			withX: " .x",
			withY: " .y",
		},
		{
			name: "next",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Next(with)
			},
			withX: " + .x",
			withY: " + .y",
		},
		{
			name: "later",
			build: func(on, with selectors.Selector) selectors.Selector {
				return on.Later(with)
			},
			withX: " ~ .x",
			withY: " ~ .y",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			base := selectors.Tag("li")
			text := "li"

			// Each turn builds on a longer selector: a slice grown by append
			// has room to share only at some lengths.
			for range 6 {
				weight := base.Specificity()

				first := test.build(base, x)
				second := test.build(base, y)

				assert.Equal(t, text+test.withX, first.String())
				assert.Equal(t, text+test.withY, second.String())
				assert.Equal(t, text, base.String())
				assert.Equal(t, weight, base.Specificity())

				base = first
				text += test.withX
			}

			assert.Equal(t, ".x", x.String())
			assert.Equal(t, ".y", y.String())
		})
	}
}

func TestASelectorJoinedToTwoOthersIsLeftAsItWas(t *testing.T) {
	item := selectors.Class("list").Child(selectors.Class("item"))

	menu := selectors.ID("menu").Child(item)
	page := selectors.Tag("main").Descendant(item)
	deeper := menu.Child(selectors.Tag("a"))

	assert.Equal(t, ".list > .item", item.String())
	assert.Equal(t, "#menu > .list > .item", menu.String())
	assert.Equal(t, "main .list > .item", page.String())
	assert.Equal(t, "#menu > .list > .item > a", deeper.String())
}

func TestChangingTheListGivenLeavesTheSelectorAsItWas(t *testing.T) {
	given := []selectors.Selector{selectors.Class("x")}

	is := selectors.Tag("li").Is(given...)
	not := selectors.Tag("li").Not(given...)
	has := selectors.Tag("li").Has(selectors.Child, given...)

	given[0] = selectors.Class("y")

	assert.Equal(t, "li:is(.x)", is.String())
	assert.Equal(t, "li:not(.x)", not.String())
	assert.Equal(t, "li:has(> .x)", has.String())
}
