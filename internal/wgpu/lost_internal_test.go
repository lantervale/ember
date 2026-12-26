package wgpu

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestALostDeviceIsNamedAfterAReadBacksError(t *testing.T) {
	assert.Equal(t, "", lostNote(""))
	assert.Equal(
		t,
		"; the device was lost: unknown: The GPU process crashed",
		lostNote("unknown: The GPU process crashed"),
	)
}
