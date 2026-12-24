//ember:token-free
package css

import "github.com/lantervale/ember/internal/rules"

// styleReader reads the text of an element's style attribute. The text is the
// language's, so it plugs itself in (styleReaderPlug); at the cut it goes with
// styletext.Language.
type styleReader interface {
	declared(text string, browser bool) ([]rules.Declaration, []rules.Warning)
}

//nolint:gochecknoglobals // the language plugs itself in once, as the program starts
var styleReaderPlug styleReader = noStyleReader{}

// noStyleReader is a program without the language: a style attribute says nothing.
type noStyleReader struct{}

func (noStyleReader) declared(string, bool) ([]rules.Declaration, []rules.Warning) { return nil, nil }
