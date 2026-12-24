package css

import "github.com/lantervale/ember/internal/computed"

// longhandHalves is a longhand's two halves together, as a declaration's text
// goes through both.
type longhandHalves struct {
	engineProp
	languageProp
}

// bothHalves are the longhands' halves, by name.
//
//nolint:gochecknoglobals // derived from the two tables
var bothHalves = func() map[string]longhandHalves {
	out := make(map[string]longhandHalves, len(engineProps))
	for name, engine := range engineProps {
		out[name] = longhandHalves{engine, languageProps[name]}
	}

	return out
}()

// met is a longhand of its own, its engine's half and its language's.
func met(engine engineProp, language languageProp) longhandHalves {
	return longhandHalves{engine, language}
}

func (p longhandHalves) readAndPlace(x *ctx, v []Component) {
	specified, _ := p.read(v)
	p.place(x, specified)
}

func (p longhandHalves) writtenMoving(c *computed.Computed) string {
	if p.value == nil {
		return ""
	}

	return p.moving(p.value(c))
}
