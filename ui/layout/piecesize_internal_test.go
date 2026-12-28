package layout

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A page has a piece for every word of it.
func TestAPieceHasNoHoles(t *testing.T) {
	made := reflect.TypeFor[piece]()
	fields := uintptr(0)
	for i := range made.NumField() {
		fields += made.Field(i).Type.Size()
	}

	assert.Less(t, made.Size()-fields, reflect.TypeFor[int]().Size(), "but at its end")
}
