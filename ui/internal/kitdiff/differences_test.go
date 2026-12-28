package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func written(lines ...string) *strings.Reader {
	return strings.NewReader(strings.ReplaceAll(strings.Join(lines, "\n"), "|", "\t") + "\n")
}

func TestEachChangeIsSaidOnceWithWhereItIs(t *testing.T) {
	was := written(
		"Button|Row||1 kit-press|color: red|width: 10px",
		"Button|Row|Caps|1 kit-press|color: red",
		"Button|Menu||1 kit-press|color: red",
		"Card|Row||1 kit-press|color: red",
		"Card|Row||2 kit-text|color: red",
	)
	is := written(
		"Button|Row||1 kit-press|color: blue|width: 12px|new: 1",
		"Button|Row|Caps|1 kit-press|color: red",
		"Button|Menu||1 kit-press|color: blue",
		"Card|Row||1 kit-press|color: blue",
		"Card|Row||2 kit-text|color: red",
	)

	found, err := differences(was, is)

	require.NoError(t, err)
	assert.Equal(t, 5, found.elements)
	assert.Equal(t, []string{
		"[] color: red -> blue | Button | in Menu, Row",
		"[] color: red -> blue | Card | in Row",
	}, found.lines())
}

func TestWhatFollowsTheColourIsNotSaidAgain(t *testing.T) {
	was := written("Label|Row||1 kit-text|color: red|outline-color: red|border-top-color: red")
	is := written("Label|Row||1 kit-text|color: blue|outline-color: blue|border-top-color: green")

	found, err := differences(was, is)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"[] border-top-color: red -> green | Label | in Row",
		"[] color: red -> blue | Label | in Row",
	}, found.lines())
}

func TestAnElementOnOneSideIsAChange(t *testing.T) {
	was := written("Card|Row||1 kit-press|color: red", "Card|Row||2 kit-text|color: red")
	is := written("Card|Row||1 kit-press|color: red", "Row|Row||1 kit-box|color: red")

	found, err := differences(was, is)

	require.NoError(t, err)
	assert.Contains(t, found.lines(), "[] the element: 2 kit-text ->  | Card > 2 kit-text | in Row")
	assert.Contains(t, found.lines(), "[] the element:  -> 1 kit-box | Row | in Row")
}
