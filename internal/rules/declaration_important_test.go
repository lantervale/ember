package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/rules"
)

func TestImportantLeavesTheDeclarationItIsGivenAsItWas(t *testing.T) {
	plain := rules.NewDeclaration(rules.Parts{Name: "display"})

	important := rules.Important(plain)

	assert.True(t, important.Important())
	assert.Equal(t, "display", important.Name())
	assert.False(t, plain.Important())
}
