package css //nolint:testpackage // tests the unexported grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnAutoRepeatTakesIntrinsicTracksButNoFlexibleOne(t *testing.T) {
	for _, value := range []string{
		"repeat(auto-fill, auto)",
		"repeat(auto-fit, auto 100px auto)",
		"repeat(auto-fill, minmax(30px, 5fr) [two] min-content)",
		"repeat(auto-fit, [three] max-content [four])",
		"repeat(auto-fill, minmax(auto, min-content))",
		"repeat(auto-fit, fit-content(200px) 100px fit-content(200px))",
		"10px repeat(auto-fill, minmax(min-content, max-content)) 20px",
	} {
		assert.NoError(t, validate("grid-template-columns", componentsOf(value)), value)
	}
	for _, value := range []string{
		"repeat(auto-fill, 1fr)",
		"repeat(auto-fill, minmax(auto, 1fr))",
		"repeat(auto-fit, auto 2fr)",
		"auto repeat(auto-fill, 10px)",
		"repeat(auto-fill, auto) min-content",
		"repeat(auto-fill, fit-content)",
		"fit-content",
		"minmax(fit-content, 10px)",
	} {
		assert.Error(t, validate("grid-template-rows", componentsOf(value)), value)
	}
}
