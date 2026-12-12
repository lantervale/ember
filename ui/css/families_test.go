package css //nolint:testpackage // reads the computed family list

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestAQuotedGenericKeywordStaysQuotedInTheFamilyList(t *testing.T) {
	families := familiesOf(nil, componentsOf(`"serif", serif, "Go Mono", Arial`))

	assert.Equal(t, []string{style.QuotedFamily("serif"), "serif", "Go Mono", "Arial"}, families)
	assert.Equal(t, `"serif", serif, "Go Mono", Arial`, FontFamily(families))
}
