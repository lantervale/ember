package css

// maxValueText is the most characters a value may be written with once its
// functions are substituted: past it, it is invalid at computed-value time.
// It is Chrome's limit, CSSVariableData::kMaxVariableBytes in
// third_party/blink/renderer/core/css/css_variable_data.h.
const maxValueText = 2097152

// bracketsLength is what a function's or a block's two brackets are written
// with, and a string's two quotes.
const bracketsLength = 2

// writtenLength is about how many characters v is written with, in the units
// of maxValueText.
func writtenLength(v []Component) int {
	length := 0
	for _, c := range v {
		length += componentLength(c)
	}

	return length
}

// componentLength is writtenLength of one component, what its brackets hold
// included.
func componentLength(c Component) int {
	if len(c.Args) > 0 {
		return len(c.Text) + bracketsLength + writtenLength(c.Args)
	}

	switch c.Kind {
	case String, Function, LBrace, LBracket, LParen:
		return len(c.Text) + bracketsLength
	case URL:
		return len(fnURL) + bracketsLength + len(c.Text)
	case Ident, Delim, Number, Dimension:
		return len(c.Text) + len(c.Unit)
	case AtKeyword, Hash, Percentage:
		return len(c.Text) + 1
	case Whitespace, Colon, Semicolon, Comma, RBrace, RBracket, RParen:
		return 1
	case EOF, BadString, BadURL, CDO, CDC:
	}

	return len(c.Text)
}
