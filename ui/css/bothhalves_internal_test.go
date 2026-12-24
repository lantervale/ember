package css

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
