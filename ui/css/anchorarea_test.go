package css //nolint:testpackage // tests the unexported grammar and serialisation of position-area

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPositionAreaTakesTwoKeywordsOfAxesThatGoTogether(t *testing.T) {
	valid := []string{
		"none",
		"center",
		"span-all center",
		"left top",
		"self-y-end x-start",
		"block-start span-inline-end",
		"span-self-inline-start self-block-end",
		"start end",
		"span-self-start self-end",
		"start center",
		"span-all self-x-start",
	}
	invalid := []string{
		"none none",
		"start none",
		"top left top",
		"left right",
		"left left",
		"left block-start",
		"top inline-end",
		"inline-start self-block-start",
		"block-start start",
		"start self-end",
		"x-start start",
		"foobar",
		"start hidden",
	}

	for _, src := range valid {
		assert.NoError(t, checkPositionArea(componentsOf(src)), src)
	}
	for _, src := range invalid {
		assert.Error(t, checkPositionArea(componentsOf(src)), src)
	}
}

func TestPositionAreaIsSpecifiedInItsCanonicalOrder(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"none", "none"},
		{"Span-Left", "span-left"},
		{"center center", "center"},
		{"span-all span-all", "span-all"},
		{"span-all center", "span-all center"},
		{"top left", "left top"},
		{"left top", "left top"},
		{"inline-start block-end", "block-end inline-start"},
		{"self-inline-end span-self-block-start", "span-self-block-start self-inline-end"},
		{"end start", "end start"},
		{"start start", "start"},
		{"left span-all", "left"},
		{"span-all block-start", "block-start"},
		{"center left", "left center"},
		{"top center", "center top"},
		{"center block-end", "block-end center"},
		{"inline-end center", "center inline-end"},
		{"start span-all", "start span-all"},
		{"center self-end", "center self-end"},
	} {
		assert.Equal(t, c.want, specified("position-area", componentsOf(c.src)), c.src)
	}
}

func TestPositionAreaComputesToItsShortestLogicalForm(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"none", "none"},
		{"top left", "left top"},
		{"block-start inline-end", "start end"},
		{"inline-start block-start", "start"},
		{"span-self-inline-end self-block-start", "self-start span-self-end"},
		{"block-end span-all", "block-end"},
		{"center block-end", "end center"},
		{"span-inline-start center", "center span-start"},
		{"start span-all", "block-start"},
		{"span-all span-self-end", "span-self-inline-end"},
		{"self-end center", "self-end center"},
		{"end start", "end start"},
	} {
		assert.Equal(t, c.want, areaText(componentsOf(c.src), true), c.src)
	}
}
