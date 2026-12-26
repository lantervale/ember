//go:build chrome

package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui/css"
)

// Chrome takes every value the default look declares, and writes it back the same.
func TestChromeDeclaresTheDefaultLookAsWritten(t *testing.T) {
	sheet := css.LookInGo()
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	asked := map[string]bool{}
	for i := range sheet.Rules {
		declarations := sheet.Rules[i].Declarations()
		list := make([]*css.Declaration, len(declarations))
		for at := range declarations {
			list[at] = &declarations[at]
		}

		for _, declared := range css.DeclaredOf(list) {
			text := declared.Name + ": " + declared.Value
			if asked[text] {
				continue
			}
			asked[text] = true

			assert.Equal(t, declared.Value, session.Written(declared.Name, declared.Value), text)
		}
	}
}
