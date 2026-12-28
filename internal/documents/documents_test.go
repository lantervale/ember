package documents_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/documents"
)

type greeter interface{ Greet() string }

type english struct{}

func (english) Greet() string {
	return "hello"
}

type closer interface{ Close() }

func TestTheDoorOpensInTheTypesItIsSetWith(t *testing.T) {
	documents.Set[greeter](english{})

	assert.Equal(t, "hello", documents.Open[greeter]().Greet())
}

func TestADoorOfOtherTypesSaysWhich(t *testing.T) {
	documents.Set[greeter](english{})

	assert.PanicsWithValue(t,
		"documents: the door is a documents_test.english, asked for as a documents_test.closer",
		func() { documents.Open[closer]() })
}
