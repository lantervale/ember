package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/conditions"
)

// answered is an element that is no element: what a reader asks, answered from
// maps, with no style, no tree and no context.
type answered struct {
	customs    map[string]string
	attributes map[string]string
	wide       bool
	night      bool
}

func (a answered) settledCustom(name string) (computed.Custom, bool) {
	text, set := a.customs[name]

	return computed.Custom{Value: text}, set
}

func (a answered) parentCustom(name string) (computed.Custom, bool) {
	return a.settledCustom(name)
}

func (a answered) isRoot() bool { return false }

func (a answered) Custom(name string) (any, bool) {
	custom, set := a.settledCustom(name)

	return parsedVar(customValueText(custom.Value)), set
}

func (a answered) Environment(name string) (any, bool) {
	if name != "gap" {
		return nil, false
	}

	return parsedVar("7px"), true
}

func (a answered) Attribute(name string) (string, bool) {
	text, set := a.attributes[name]

	return text, set
}

func (a answered) SiblingPlace() (int, int) { return 2, 5 }

func (a answered) registration(string) *registration { return nil }

func (a answered) function(string) *customFunction { return nil }

func (a answered) dark() bool { return a.night }

func (a answered) units(*Dim) *Units { return &Units{Em: 10, Rem: 16} }

func (a answered) mediumMatches(*conditions.List) bool { return a.wide }

func (a answered) path() string { return "path" }

func TestAReaderNeedsOnlyTheAnswersOfItsElement(t *testing.T) {
	t.Parallel()

	on := answered{
		customs:    map[string]string{"--size": "4px", "--on": "yes"},
		attributes: map[string]string{"data-size": "12"},
		wide:       true,
	}
	cases := map[string]struct {
		written string
		want    string
		invalid bool
		// own is set where the value is not the custom properties' alone
		own bool
	}{
		"no function":            {written: "3px", want: "3px"},
		"a custom property":      {written: "var(--size)", want: "4px"},
		"inside another":         {written: "calc(var(--size) + 1px)", want: "calc(4px + 1px)"},
		"a fallback":             {written: "var(--none, 9px)", want: "9px"},
		"a fallback of its own":  {written: "var(--none, var(--size))", want: "4px"},
		"nothing to stand for":   {written: "var(--none)", invalid: true},
		"the environment":        {written: "env(gap)", want: "7px", own: true},
		"an attribute":           {written: "attr(data-size px)", want: "12px", own: true},
		"a missing attribute":    {written: "attr(data-none px, 1px)", want: "1px", own: true},
		"a condition on a style": {written: "if(style(--on: yes): 1px; else: 2px)", want: "1px", own: true},
		"another condition":      {written: "if(style(--on: no): 1px; else: 2px)", want: "2px", own: true},
		"a condition on a page":  {written: "if(media(width > 1px): 1px; else: 2px)", want: "1px", own: true},
		"an unknown function":    {written: "--none()", invalid: true, own: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			at := &reading{}
			got, ok := reader{reading: at, on: on}.substitute(componentsOf(tc.written))

			assert.Equal(t, !tc.invalid, ok)
			assert.Equal(t, tc.own, at.beyondVars)
			if ok {
				assert.Equal(t, tc.want, join(trim(got)))
			}
		})
	}
}

func TestAReaderCountsTheElementsAmongItsSiblings(t *testing.T) {
	t.Parallel()

	read := reader{reading: &reading{}, on: answered{}}
	got := read.elementMath(componentsOf("sibling-index() sibling-count()"), propWidth)

	numbers := items(got)
	require.Len(t, numbers, 2)
	assert.InDelta(t, 2, numbers[0].Num, 0)
	assert.InDelta(t, 5, numbers[1].Num, 0)
}

func TestAReaderComputesATypedValue(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		syntax, written, want string
		night                 bool
	}{
		"a length of the font":    {syntax: "<length>", written: "2em", want: "20px"},
		"a sum of lengths":        {syntax: "<length>", written: "calc(1em + 1px)", want: "11px"},
		"a list":                  {syntax: "<length>#", written: "1px, 1em", want: "1px, 10px"},
		"an angle":                {syntax: "<angle>", written: "0.5turn", want: "180deg"},
		"a rounded integer":       {syntax: "<integer>", written: "calc(2.6)", want: "3"},
		"a colour of the day":     {syntax: "<color>", written: "light-dark(red, blue)", want: "rgb(255, 0, 0)"},
		"a colour of the night":   {syntax: "<color>", written: "light-dark(red, blue)", want: "rgb(0, 0, 255)", night: true},
		"a value of another type": {syntax: "<length>", written: "red"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			wanted, err := parseSyntax(tc.syntax)
			require.NoError(t, err)
			read := reader{reading: &reading{}, on: answered{night: tc.night}}

			got, ok := read.typed(wanted, componentsOf(tc.written))

			assert.Equal(t, tc.want != "", ok)
			assert.Equal(t, tc.want, got)
		})
	}
}
