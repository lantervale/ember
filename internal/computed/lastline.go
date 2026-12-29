package computed

// MatchParent is text-align-last's match-parent.
const MatchParent = "match-parent"

//nolint:gochecknoglobals // the sides text-align-last names
var lastLineSides = map[string]TextAlign{
	wordStart: Start,
	wordEnd:   End,
	"left":    Left,
	"right":   Right,
	"center":  Center,
	"justify": Justify,
}

// LastLine is text-align-last.
type LastLine struct {
	// Word is its computed keyword, "" as auto.
	Word string
	// Parents is what match-parent takes: the keyword the parent's lines go by, start and
	// end as the side they are in the parent's direction. "" under another keyword.
	Parents string
}

// Side is the side l names, false under auto.
func (l LastLine) Side() (TextAlign, bool) {
	word := l.Word
	if word == MatchParent {
		word = l.Parents
	}
	side, named := lastLineSides[word]

	return side, named
}

// MatchedIn is what a child's match-parent takes from l on an element of direction d.
func (l LastLine) MatchedIn(d Direction) string {
	word := l.Word
	if word == MatchParent {
		word = l.Parents
	}
	if word != "start" && word != "end" {
		return word
	}
	if lastLineSides[word].Resolve(d) == Right {
		return "right"
	}

	return "left"
}
