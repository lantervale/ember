package css

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// setting is what a rule gives one longhand.
type setting struct {
	value     any
	keyword   rules.Keyword
	flow      bool
	important bool
}

// sameRule is what counts of a rule, whether it was written in Go or in CSS.
type sameRule struct {
	selectors []string
	weights   []selectors.Specificity
	media     []string
	settings  map[string]setting
}

// The default look written in Go is that of the CSS it was written from, kept in
// testdata: the same selectors with the same weights, giving the same longhands the
// same values, in the same order.
func TestTheDefaultLookIsThatOfItsSheet(t *testing.T) {
	const family = 1
	plain, browser := writtenLook(t, "default.css"), writtenLook(t, "browser.css")
	both := append(append([]sameRule{}, plain...), browser...)

	tests := map[string]struct {
		sheet *Sheet
		want  []sameRule
	}{
		"a game's":                         {userAgent(), plain},
		"a browser's":                      {browserAgent(), both},
		"a game's of its own family":       {ownFamilyAgent(false), plain[family:]},
		"a browser's of its own family":    {ownFamilyAgent(true), both[family:]},
		"a game's, written and read again": {parsed(t, Default()), plain},
		"the browser's part, read again":   {parsed(t, BrowserDefault()), browser},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := rulesOf(t, test.sheet)

			require.Len(t, got, len(test.want))
			for i, want := range test.want {
				assert.Equal(t, want, got[i])
			}
		})
	}
}

func writtenLook(t *testing.T, file string) []sameRule {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("..", "internal", "agent", "testdata", file))
	require.NoError(t, err)

	return rulesOf(t, parsed(t, string(text)))
}

func parsed(t *testing.T, text string) *Sheet {
	t.Helper()
	sheet, warns := Parse("look.css", text)
	require.Empty(t, warns)

	return sheet
}

func rulesOf(t *testing.T, sheet *Sheet) []sameRule {
	t.Helper()
	all := make([]sameRule, len(sheet.Rules))
	for i := range sheet.Rules {
		r := &sheet.Rules[i]
		same := sameRule{settings: map[string]setting{}}
		for _, sel := range r.Selectors() {
			same.selectors = append(same.selectors, selectorWritten(sel)+lookWritten(r.Look()))
			same.weights = append(same.weights, r.Weight(sel))
		}
		for _, at := range r.Media {
			same.media = append(same.media, sheet.Media[at].Written())
		}
		for _, d := range r.Declarations() {
			addSettings(t, same.settings, &d)
		}
		all[i] = same
	}

	return all
}

// addSettings adds what d gives each longhand it sets, over what it had.
func addSettings(t *testing.T, settings map[string]setting, d *Declaration) {
	t.Helper()
	for _, name := range longhandsOf(d.Name()) {
		given := setting{keyword: d.Keyword(), flow: d.Flow(), important: d.Important()}
		if given.keyword == rules.NoKeyword {
			given.value = valueFor(t, d, name)
		}
		settings[name] = given
	}
}

// valueFor is the value d gives the longhand name, read now where the cascade reads
// it on each element, as a logical property's.
func valueFor(t *testing.T, d *Declaration, name string) any {
	t.Helper()
	value, read := d.SpecifiedFor(name)
	if read {
		return value
	}

	require.NotNil(t, d.Source(), "%s of a rule in Go has no value", name)
	written := sourceOf(d).vals
	if name != d.Name() {
		written = items(sourceOf(d).longhands[name])
	}
	value, read = readLonghand(name, written)
	if read {
		return value
	}

	text := join(written)
	require.NotEmpty(t, text, "%s of %s", name, declarationText(d))

	return text
}
