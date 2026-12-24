package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

func TestWithoutTheLanguageAnElementOnlyInheritsCustomProperties(t *testing.T) {
	t.Parallel()
	own := rules.NewDeclaration(rules.Parts{Name: "--own"})
	inherited := computed.Customs{}.With("--kept", computed.Custom{Value: "2px"})

	customs, font := noCustomsWorker{}.declared(
		&ctx{},
		[]*rules.Declaration{&own},
		fontDeclarations{},
		inherited,
	)

	assert.Equal(t, inherited, customs)
	assert.Equal(t, fontReads{}, font)
}
