package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/rules"
)

func TestAWarningSaysWhereItIs(t *testing.T) {
	t.Parallel()
	at := rules.Pos{Line: 2, Col: 5}

	assert.EqualError(t, rules.Warning{File: "page.css", Pos: at, Msg: "unknown"}, "page.css:2:5: unknown")
	assert.EqualError(t, rules.Warning{Pos: at, Msg: "unknown"}, "style:2:5: unknown", "a style attribute has no file")
}
