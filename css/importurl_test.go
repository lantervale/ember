package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
)

// importRule is the one rule of a sheet a browser reads.
func importRule(t *testing.T, prelude string) *css.Sheet {
	t.Helper()
	parts, _ := css.ParseRules("t.css", "@import "+prelude+";", css.Browser())
	require.Len(t, parts, 1)

	return parts[0]
}

func TestAnImportWithWrongModifiersIsNoRule(t *testing.T) {
	t.Parallel()

	for _, prelude := range []string{
		"",
		"foo",
		`url("a.css" cross-origin(anonymous) cross-origin(anonymous))`,
		`url("a.css" cross-origin(anonymous) referrer-policy(no-referrer) cross-origin(anonymous))`,
		`url(a.css cross-origin(anonymous))`,
		`url("a.css" crossorigin(anonymous))`,
		`url("a.css" cross-origin())`,
	} {
		assert.True(t, css.Refused(importRule(t, prelude)), prelude)
	}
}

func TestAnImportWithItsModifiersIsWrittenInTheirOrder(t *testing.T) {
	t.Parallel()

	const address = `url("a.css"`
	for prelude, want := range map[string]string{
		address + ` cross-origin(anonymous))`: address + ` cross-origin(anonymous))`,
		address + ` referrer-policy(no-referrer) cross-origin(anonymous))`: address +
			` cross-origin(anonymous) referrer-policy(no-referrer))`,
		address + ` referrer-policy(origin) integrity("sha384-x")) layer(a) print`: address +
			` integrity("sha384-x") referrer-policy(origin)) layer(a) print`,
		`"a.css"  screen`:        `"a.css"  screen`,
		`url(a.css) layer print`: `url(a.css) layer print`,
	} {
		rule := importRule(t, prelude)

		assert.False(t, css.Refused(rule), prelude)
		assert.Equal(t, "@import "+want+";", css.RuleWritten(rule))
	}
}

func TestAnImportThatDoesNotApplyIsStillARule(t *testing.T) {
	t.Parallel()

	rule := importRule(t, `"a.css" supports(no-such: 1)`)

	assert.False(t, css.Refused(rule))
}
