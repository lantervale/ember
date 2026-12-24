package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestWithoutTheLanguageAnElementOnlyInheritsCustomProperties(t *testing.T) {
	t.Parallel()
	declared, warnings := ParseInline("--own: 1px")
	assert.Empty(t, warnings)
	inherited := computed.Customs{}.With("--kept", computed.Custom{Value: "2px"})

	customs, font := noCustomsWorker{}.declared(
		answered{},
		[]*Declaration{&declared[0]},
		fontDeclarations{},
		inherited,
	)

	assert.Equal(t, inherited, customs)
	assert.Equal(t, fontReads{}, font)
}
