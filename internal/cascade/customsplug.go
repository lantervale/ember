package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// FontDeclarations are what an element's font-size and line-height win by, nil
// for none: a unit of its font waits for them.
type FontDeclarations struct {
	Size, LineHeight *rules.Declaration
}

// customsWorker works out the custom properties an element declares. Their
// values are text, so the language plugs itself in (customsWorkerPlug); at the
// cut it goes with styletext.Language.
type customsWorker interface {
	// Declared are the custom properties of an element that sets decls over
	// inherited, what they said of its font, and why a registered one has not
	// its value.
	Declared(
		on Answers,
		decls []*rules.Declaration,
		font FontDeclarations,
		inherited computed.Customs,
	) (customs computed.Customs, reads FontReads, refused computed.Refusal)
}

//nolint:gochecknoglobals // the language plugs itself in once, as the program starts
var CustomsWorkerPlug customsWorker = noCustomsWorker{}

// noCustomsWorker is a program without the language: an element's custom
// properties are the ones it inherits.
type noCustomsWorker struct{}

func (noCustomsWorker) Declared(
	_ Answers,
	_ []*rules.Declaration,
	_ FontDeclarations,
	inherited computed.Customs,
) (computed.Customs, FontReads, computed.Refusal) {
	return inherited, FontReads{}, computed.NotRefused
}
