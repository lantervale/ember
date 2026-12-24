package computed_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestANumberIsWrittenInSixDigitsAsChrome(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "0", computed.Decimal(0))
	assert.Equal(t, "0", computed.Decimal(float32(math.Copysign(0, -1))))
	assert.Equal(t, "0.333333", computed.Decimal(1.0/3))
	assert.Equal(t, "-12.5", computed.Decimal(-12.5))
	assert.Equal(t, "1.23457e+06", computed.Decimal(1234567))
}
