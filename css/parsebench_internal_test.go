package css

import (
	"testing"

	"github.com/lantervale/ember/internal/testpages"
)

// BenchmarkParseArticle parses the article's sheet, whose values are
// nearly all plain: what a declaration keeps of its reading weighs here.
func BenchmarkParseArticle(b *testing.B) {
	_, sheet := testpages.Article(60)
	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		s, warns := Parse("article.css", sheet)
		if len(warns) > 0 {
			b.Fatal(warnings(warns))
		}
		_ = s
	}
}

// BenchmarkParseTokens parses the token sheet, whose values nearly all
// read a variable: a declaration keeps nothing of those at parse.
func BenchmarkParseTokens(b *testing.B) {
	sheet := testpages.TokenSheet()
	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		s, warns := Parse("tokens.css", sheet)
		if len(warns) > 0 {
			b.Fatal(warnings(warns))
		}
		_ = s
	}
}
