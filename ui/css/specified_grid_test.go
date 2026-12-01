package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/css"
)

func TestTheTrackListsGridTemplateSetsAreSpaced(t *testing.T) {
	declaration := `grid-template: [header-top] "a a a" [header-bottom] [main-top] "b b b" 1fr [main-bottom]` +
		` / auto 1fr auto`

	got := longhandsOf(t, declaration)

	assert.Contains(t, got, css.Longhand{
		Name:  "grid-template-rows",
		Value: "[header-top] auto [header-bottom main-top] 1fr [main-bottom]",
	})
	assert.Contains(t, got, css.Longhand{
		Name:  "grid-template-columns",
		Value: "auto 1fr auto",
	})
}
