//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// fontDeclarations are what an element's font-size and line-height win by, nil
// for none: a unit of its font waits for them.
type fontDeclarations struct {
	size, lineHeight *rules.Declaration
}

// customsWorker works out the custom properties an element declares. Their
// values are text, so the language plugs itself in (customsWorkerPlug); at the
// cut it goes with styletext.Language.
type customsWorker interface {
	// declared are the custom properties of an element that sets decls over
	// inherited, and what they said of its font.
	declared(
		on answers,
		decls []*rules.Declaration,
		font fontDeclarations,
		inherited computed.Customs,
	) (computed.Customs, fontReads)
}

//nolint:gochecknoglobals // the language plugs itself in once, as the program starts
var customsWorkerPlug customsWorker = noCustomsWorker{}

// noCustomsWorker is a program without the language: an element's custom
// properties are the ones it inherits.
type noCustomsWorker struct{}

func (noCustomsWorker) declared(
	_ answers,
	_ []*rules.Declaration,
	_ fontDeclarations,
	inherited computed.Customs,
) (computed.Customs, fontReads) {
	return inherited, fontReads{}
}
