package css //nolint:testpackage // reads the package's writers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAGridLengthPercentKeepsEachPartsSign(t *testing.T) {
	assert.Equal(t, "calc(-10px + 40%)", gridLengthPercent(-10, 40, true))
	assert.Equal(t, "calc(20px + -20%)", gridLengthPercent(20, -20, true))
	assert.Equal(t, "calc(10px + 0%)", gridLengthPercent(10, 0, true))
	assert.Equal(t, "20%", gridLengthPercent(0, 20, true))
	assert.Equal(t, "30px", gridLengthPercent(30, 0, false))
}
