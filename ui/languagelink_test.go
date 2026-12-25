package ui_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	// The tests inside package ui write their styles as text, through sheetText
	// and sheetFile, which read it with the reader the language plugs in at its
	// init: this import is what links the language into the test binary, for
	// the internal tests as for the external ones, whatever -run selects.
	_ "github.com/lantervale/ember/css"

	"github.com/lantervale/ember/internal/rules"
)

var errNoLanguage = errors.New("the language is not linked into ui's tests: a sheet of one rule reads as empty, " +
	"so every internal test that writes CSS text styles nothing; ui/languagelink_test.go imports it, keep that import")

// linked reports whether reader is the language's, which reads a rule from a
// text, and not the engine's reader of nothing, which reads every text as empty.
func linked(reader rules.Reader) error {
	sheet, _ := reader.Sheet("link", "a { color: red }", rules.Reading{})
	if len(sheet.Rules) == 0 {
		return errNoLanguage
	}

	return nil
}

func TestTheLanguageIsLinkedIntoTheTests(t *testing.T) {
	require.NoError(t, linked(rules.CurrentReader()))
}

// A reader that gives no rule is told apart from the language, with the message
// that says what to keep.
func TestAReaderOfNothingIsNotTheLanguage(t *testing.T) {
	err := linked(readerOfNothing{})

	require.ErrorIs(t, err, errNoLanguage)
	require.ErrorContains(t, err, "ui/languagelink_test.go")
}

// readerOfNothing reads every text as an empty sheet, as the engine's own reader does.
type readerOfNothing struct{ rules.Reader }

func (readerOfNothing) Sheet(string, string, rules.Reading) (*rules.Sheet, []rules.Warning) {
	return &rules.Sheet{}, nil
}
