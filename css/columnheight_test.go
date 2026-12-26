package css //nolint:testpackage // reads the package's expansion and specified forms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestColumnsTakeAHeightAfterASlash(t *testing.T) {
	specified := map[string]string{
		"10px 2 / 100px": "10px 2 / 100px",
		"2 10px / 100px": "10px 2 / 100px",
		"auto / 100px":   "auto / 100px",
		"10px 2 / auto":  "10px 2",
		"auto / auto":    "auto",
		"2 / auto":       "2",
	}
	for value, want := range specified {
		assert.Equal(t, want, Specified("columns", componentsOf(value)), "columns: %s", value)
	}

	for _, value := range []string{"/ 100px", "100px /", "2 /", "10px / 2", "10px / 1px 2px", "10px / -1px"} {
		_, err := expand("columns", items(componentsOf(value)))
		assert.Error(t, err, "columns: %s", value)
	}
}

func TestColumnsResetColumnWrap(t *testing.T) {
	long, err := expand("columns", items(componentsOf("100px / 200px")))

	assert.NoError(t, err)
	assert.Equal(t, "200px", join(long["column-height"]))
	assert.Equal(t, "auto", join(long["column-wrap"]))
}

func TestColumnHeightAndColumnWrapTakeTheirValues(t *testing.T) {
	assert.NoError(t, validate("column-height", componentsOf("10em")))
	assert.NoError(t, validate("column-height", componentsOf("auto")))
	assert.Error(t, validate("column-height", componentsOf("-1px")))
	assert.NoError(t, validate("column-wrap", componentsOf("nowrap")))
	assert.Error(t, validate("column-wrap", componentsOf("balance")))
}
