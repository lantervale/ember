//go:build !js

package wgpu

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnAnswerOfOneByteIsReadWithoutTheThreeBesideIt(t *testing.T) {
	assert.True(t, inOneByte(1))
	assert.False(t, inOneByte(0))
	assert.False(t, inOneByte(0x7ffe3a00), "the queue has work: the rest is what the register held")
	assert.True(t, inOneByte(0x7ffe3a01))
}
