package css //nolint:testpackage // tests the unexported grammar and specified forms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAGridLineTakesAMathFunctionOfNumbers(t *testing.T) {
	for _, value := range []string{
		"calc(10) -a-",
		"calc(1.1)",
		"span calc(-2)",
		"span min(-1, 6)",
	} {
		assert.NoError(t, validate("grid-row-start", componentsOf(value)), value)
	}
	for _, value := range []string{
		"calc(10px)",
		"calc(10%) a",
		"span calc(2) calc(3)",
		"0",
		"span -2",
	} {
		assert.Error(t, validate("grid-row-start", componentsOf(value)), value)
	}
	assert.NoError(t, validate("column-count", componentsOf("calc(1 + 234)")))
	assert.Error(t, validate("column-count", componentsOf("calc(1px)")))
}

func TestAGridLineSpecifiedWritesItsMathFunctionAsCalc(t *testing.T) {
	assert.Equal(t, "span calc(-2)", gridLineSpecified(componentsOf("span calc(-2)")))
	assert.Equal(t, "span calc(-1)", gridLineSpecified(componentsOf("span min(-1, 6)")))
	assert.Equal(t, "calc(10) -a-", gridLineSpecified(componentsOf("-a- calc(10)")))
}
