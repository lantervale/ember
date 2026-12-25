//go:build chrome

package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/style"
)

// inChrome are the values Chrome writes otherwise: it keeps an alpha on 8 bits (#1195).
//
//nolint:gochecknoglobals // test data
var inChrome = map[string]string{
	"rgba(255, 255, 255, 0.025)": "rgba(255, 255, 255, 0.024)",
}

// Chrome takes every value kit's look declares, in Go or in CSS text, and writes
// those in Go back the same.
func TestChromeTakesTheKitsLook(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	inGo := declaredInGo()
	assert.Greater(t, len(inGo), 200)
	for declared, component := range inGo {
		want, otherwise := inChrome[declared.Value]
		if !otherwise {
			want = declared.Value
		}
		written := session.Written(declared.Name, declared.Value)
		assert.Equal(t, want, written, "%s, %s: %s", component, declared.Name, declared.Value)
	}

	inText := declaredInText(t)
	assert.Greater(t, len(inText), len(inGo))
	for declared, component := range inText {
		taken := session.Takes(declared.Name, declared.Value)
		assert.True(t, taken, "%s, %s: %s", component, declared.Name, declared.Value)
	}
}

// declaredInGo are the values of the look's typed rules, each with a component that
// declares it.
func declaredInGo() map[css.Declared]string {
	values := map[css.Declared]string{}
	for component, rules := range kit.TypedRules() {
		for i := range rules {
			addDeclared(values, component, rules[i].Declarations())
		}
	}

	return values
}

// declaredInText are the values of the whole look as a Document reads it, from its
// CSS text.
func declaredInText(t *testing.T) map[css.Declared]string {
	t.Helper()
	values := map[css.Declared]string{}
	for component, text := range kit.LooksInGo() {
		sheet, warnings := css.Parse(component, text)
		require.Empty(t, warnings)
		for i := range sheet.Rules {
			addDeclared(values, component, sheet.Rules[i].Declarations())
		}
	}

	return values
}

func addDeclared(values map[css.Declared]string, component string, declarations []style.Declaration) {
	list := make([]*css.Declaration, len(declarations))
	for i := range declarations {
		list[i] = &declarations[i]
	}
	for _, declared := range css.DeclaredOf(list) {
		values[declared] = component
	}
}
