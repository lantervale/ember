package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

func TestTheProgramPrintsWhatTheGuideShows(t *testing.T) {
	want, err := os.ReadFile("output.txt")
	assert.NoError(t, err)

	got := report()

	assert.Equal(t, string(want), got)
}

func TestASelectorPicksTheElementsItNames(t *testing.T) {
	doc := shop()

	tests := []struct {
		selector selector.Selector
		want     string
	}{
		{selector.Class("item").Not(selector.Class("off")), "lantern, rope, buy"},
		{selector.ID("menu").Child(selector.Class("item")).Disabled(), "buy"},
		{selector.Tag("ul").Has(selector.Child, selector.Class("off")), "menu"},
		{selector.Any().Checked(), "gift"},
		{selector.Class("off").Next(selector.Class("item")), "rope"},
	}
	for _, tt := range tests {
		t.Run(tt.selector.String(), func(t *testing.T) {
			picked := pickedBy(doc, tt.selector)

			assert.Equal(t, tt.want, picked)
		})
	}
}

func TestAMethodGivesANewSelectorAndLeavesTheOldOne(t *testing.T) {
	item := selector.Class("item")

	hovered := item.Hover()

	assert.Equal(t, ".item", item.String())
	assert.Equal(t, ".item:hover", hovered.String())
}

func TestAnElementIsNotHoveredWithNoPointer(t *testing.T) {
	doc := shop()

	assert.Empty(t, pickedBy(doc, selector.Class("item").Hover()))
}

func TestAPartCountsAsATypeInItsWeight(t *testing.T) {
	before := selector.Class("item").Before()

	assert.Equal(t, selector.Specificity{0, 1, 1}, before.Specificity())
}

// pickedBy is the names of the elements of the page s matches, as the
// program prints them.
func pickedBy(doc *ui.Document, s selector.Selector) string {
	line := describe(doc, s)
	_, after, _ := strings.Cut(line, "]  ")

	return after
}

// This program links no CSS parser, so it is where a style attribute goes unread.
func TestAStyleAttributeWithoutTheLanguageIsToldOnce(t *testing.T) {
	first := html.Div(ui.Attr("style", "width: 40px"))
	second := html.Div(ui.Attr("style", "height: 2px"))
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			html.Controls(),
		),
	)
	doc.Body().Append(first, second)

	doc.Layout(geom.V2(400, 300))
	first.SetAttr("style", "width: 50px")
	doc.Layout(geom.V2(400, 300))

	warnings := doc.Warnings()
	require.Len(t, warnings, 1)
	assert.ErrorContains(t, warnings[0], "import")
	assert.ErrorContains(t, warnings[0], "github.com/lantervale/ember/css")
}
