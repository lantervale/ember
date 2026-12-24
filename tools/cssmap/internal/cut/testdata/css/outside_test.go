package css_test

import (
	"testing"

	"example.com/css"
)

func BenchmarkToken(b *testing.B) { _ = css.Token{} }

func ExampleComputed() { _ = css.Computed{} }
