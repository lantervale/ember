package cascade

import "github.com/lantervale/ember/internal/rules"

// styleReader reads the text of an element's style attribute. The text is the
// language's, so it plugs itself in (styleReaderPlug); at the cut it goes with
// styletext.Language.
type styleReader interface {
	Declared(text string, browser bool) ([]rules.Declaration, []rules.Warning)
}

//nolint:gochecknoglobals // the language plugs itself in once, as the program starts
var StyleReaderPlug styleReader = noStyleReader{}

// noStyleReader is a program without the language: a style attribute declares
// nothing, and says why, in the same words on every element, so a Document tells it
// once.
type noStyleReader struct{}

func (noStyleReader) Declared(string, bool) ([]rules.Declaration, []rules.Warning) {
	unread := rules.Warning{
		File: "style attribute",
		Pos:  rules.Pos{Line: 1, Col: 1},
		Msg:  "it is CSS text, read once the program imports github.com/lantervale/ember/css",
	}

	return nil, []rules.Warning{unread}
}
