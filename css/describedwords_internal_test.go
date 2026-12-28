package css

import (
	"regexp"
	"strings"
	"testing"
)

// wordsAccepted lists the words a grammar of words alone accepts, by the
// error it gives a word it does not have; nil for any other grammar.
func wordsAccepted(chk check) []string {
	probe := []Component{{Kind: Ident, Text: "no-such-word"}}
	err := chk(probe)
	if err == nil {
		return nil
	}
	listed := regexp.MustCompile(`^expected (.+), found "`).FindStringSubmatch(err.Error())
	if listed == nil {
		return nil
	}

	words := strings.Split(listed[1], ", ")
	for _, w := range words {
		if strings.ContainsAny(w, " ()<>") {
			return nil
		}
	}

	return words
}

// Every word the grammar lets through to a described longhand reads as a
// value: a word the map has not would store the zero value in its place.
func TestDescribedReadsEveryWordTheGrammarAccepts(t *testing.T) {
	t.Parallel()

	grammars := 0
	for name, chk := range checks {
		p, described := languageProps[name]
		if !described || p.read == nil {
			continue
		}
		words := wordsAccepted(chk)
		if words == nil {
			continue
		}
		grammars++

		for _, w := range words {
			if _, ok := p.read([]Component{{Kind: Ident, Text: w}}); !ok {
				t.Errorf("%s: the grammar accepts %q, read does not", name, w)
			}
		}
	}

	if grammars == 0 {
		t.Fatal("no described longhand has a grammar of words")
	}
}
