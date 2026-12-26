package style_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

// A kind that were a bool would take any: style.BorderCollapse(true) says nothing of
// what true is.
func TestAKindOfTwoValuesIsNoBool(t *testing.T) {
	t.Parallel()

	for name, kind := range map[string]reflect.Type{
		"BorderCollapseKind": reflect.TypeFor[style.BorderCollapseKind](),
		"TextOverflowKind":   reflect.TypeFor[style.TextOverflowKind](),
	} {
		assert.Equal(t, reflect.Struct, kind.Kind(), name)
	}
}
