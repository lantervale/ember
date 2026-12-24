package css

// longhandHalves is a longhand's two halves together, as a declaration's text
// goes through both.
type longhandHalves struct {
	engineProp
	languageProp
}

// met is a longhand of its own, its engine's half and its language's.
func met(engine engineProp, language languageProp) longhandHalves {
	return longhandHalves{engine, language}
}
