package main

import (
	"fmt"
	"os"
	"os/exec"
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

func TestASizeIsSaidWhereNothingElseChanged(t *testing.T) {
	was := written(
		"Row|Row||1 kit-box|display: flex|width: 92px",
		"Card|Row||1 kit-press|color: red|width: 92px",
	)
	is := written(
		"Row|Row||1 kit-box|display: flex|width: 398px",
		"Card|Row||1 kit-press|color: blue|width: 398px",
	)

	found, err := differences(was, is)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"[] color: red -> blue | Card | in Row",
		"[] width: 92px -> 398px | Row | in Row",
	}, found.lines())
}

const breaksEnv = "KITDIFF_TEST_BREAKS"

// TestMain is the program of the styles too, for the test that has it break.
func TestMain(m *testing.M) {
	if os.Getenv(breaksEnv) != "" {
		fmt.Fprintln(os.Stdout, "Card\tRow\t\t1 kit-press\tcolor: red")
		os.Exit(3)
	}

	os.Exit(m.Run())
}

func TestTwoProgramsThatBreakAlikeAreNoComparison(t *testing.T) {
	program := func() *exec.Cmd {
		breaking := exec.CommandContext(t.Context(), os.Args[0])
		breaking.Env = append(os.Environ(), breaksEnv+"=1")

		return breaking
	}

	found, err := between(program(), program())

	assert.Equal(t, 1, found.elements)
	assert.Empty(t, found.changes)
	require.Error(t, err)
}
