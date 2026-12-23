package counterstyles_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/counterstyles"
)

func predefined() *counterstyles.Set {
	digits := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	decimal := counterstyles.NewRule(
		"decimal",
		counterstyles.System(computed.CounterNumeric, 0),
		counterstyles.Symbols(digits...),
	)
	letters := counterstyles.NewRule(
		"letters",
		counterstyles.System(computed.CounterAlphabetic, 0),
		counterstyles.Symbols("a", "b", "c"),
	)

	return counterstyles.NewSet(nil, decimal, letters)
}

func over(rules ...*counterstyles.Rule) *counterstyles.Set {
	return counterstyles.NewSet(predefined(), rules...)
}

func TestARuleTakesWhatItLeavesOutFromTheStyleItExtends(t *testing.T) {
	bracket := counterstyles.NewRule(
		"bracket",
		counterstyles.Extends("letters"),
		counterstyles.Prefix("("),
		counterstyles.Suffix(") "),
	)
	padded := counterstyles.NewRule(
		"padded",
		counterstyles.Extends("bracket"),
		counterstyles.Pad(3, "·"),
		counterstyles.Prefix(""),
	)
	s := over(bracket, padded)

	assert.Equal(t, "(b) ", s.Marker("bracket", 2))
	assert.Equal(t, "··b) ", s.Marker("padded", 2), "an empty prefix is one it gives")
	assert.Equal(t, "b. ", s.Marker("letters", 2), "the style extended keeps its own")
}

func TestARuleExtendsTheOneThatRedefinesAPredefinedStyle(t *testing.T) {
	letters := counterstyles.NewRule("letters", counterstyles.Symbols("L"))
	extending := counterstyles.NewRule("extending", counterstyles.Extends("letters"))

	assert.Equal(t, "LL", over(extending, letters).Represent("extending", 2))
}

func TestWhatDefinesNoStyleCountsInDecimal(t *testing.T) {
	first := counterstyles.NewRule("first", counterstyles.Extends("second"))
	second := counterstyles.NewRule("second", counterstyles.Extends("first"))
	few := counterstyles.NewRule(
		"few",
		counterstyles.System(computed.CounterNumeric, 0),
		counterstyles.Symbols("0"),
	)
	both := counterstyles.NewRule(
		"both",
		counterstyles.Extends("letters"),
		counterstyles.Symbols("x"),
	)
	s := over(first, second, few, both)

	for _, name := range []string{"first", "second", "few", "both", "unknown"} {
		assert.Equal(t, "2", s.Represent(name, 2), name)
	}
}

func TestAValueOutOfReachIsWrittenByTheFallbacks(t *testing.T) {
	short := counterstyles.NewRule(
		"short",
		counterstyles.System(computed.CounterFixed, 1),
		counterstyles.Symbols("one"),
		counterstyles.Fallback("letters"),
	)
	circular := counterstyles.NewRule(
		"circular",
		counterstyles.Symbols("*"),
		counterstyles.Ranges([2]int{1, 1}),
		counterstyles.Fallback("circular"),
	)
	s := over(short, circular)

	assert.Equal(t, "one", s.Represent("short", 1))
	assert.Equal(t, "b", s.Represent("short", 2))
	assert.Equal(t, "-1", s.Represent("short", -1), "letters write nothing below 1")
	assert.Equal(t, "2", s.Represent("circular", 2))
}

func TestTheLastDescriptorOfAKindWins(t *testing.T) {
	counting := counterstyles.NewRule(
		"counting",
		counterstyles.Extends("letters"),
		counterstyles.System(computed.CounterCyclic, 0),
		counterstyles.Symbols("x"),
		counterstyles.Symbols("y", "z"),
		counterstyles.Ranges([2]int{1, 1}),
		counterstyles.Ranges(),
	)
	last := counterstyles.NewRule("counting", counterstyles.Symbols("*"))

	assert.Equal(t, "y", over(counting).Represent("counting", 3))
	assert.Equal(t, "***", over(counting, last).Represent("counting", 3), "the last rule of a name too")
}

func TestANegativeValueStandsBetweenItsSigns(t *testing.T) {
	accounting := counterstyles.NewRule(
		"accounting",
		counterstyles.Extends("decimal"),
		counterstyles.Negative("(", ")"),
	)

	assert.Equal(t, "(12)", over(accounting).Represent("accounting", -12))
}

func TestAnAnonymousStyleIsKnownToEverySet(t *testing.T) {
	style := &computed.CounterStyle{
		Name:     counterstyles.AnonymousPrefix + `cyclic "+" "-")`,
		System:   computed.CounterCyclic,
		Symbols:  []string{"+", "-"},
		Suffix:   " ",
		Fallback: "decimal",
	}
	counterstyles.KeepAnonymous(style)

	assert.Equal(t, "- ", over().Marker(style.Name, 2))
	assert.Equal(t, "2. ", over().Marker(counterstyles.AnonymousPrefix+"unheard)", 2))
}
