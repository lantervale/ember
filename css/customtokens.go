package css

import "strings"

// tokensText is cs as CSS text that tokenizes back to cs: where two tokens in a
// row would read as one, CSS Syntax writes a comment between them, inside a
// function's or a block's arguments too. A custom property keeps its value as
// this text, so what a variable brought in beside a word stays two tokens
// (ember#1208).
func tokensText(cs []Component) string {
	var written strings.Builder
	for i, c := range cs {
		if i > 0 && apart(cs[i-1], c) {
			written.WriteString("/**/")
		}
		written.WriteString(componentText(c))
	}

	return written.String()
}

// componentText is one component as text, its arguments written apart too.
func componentText(c Component) string {
	opening, closing := brackets(c.Kind)
	if opening == "" {
		return c.String()
	}

	return c.Text + opening + tokensText(c.Args) + closing
}

// brackets are what opens and closes the arguments of a component of kind k,
// empty for a token that has none.
func brackets(k Kind) (string, string) {
	if k == Function || k == LParen {
		return "(", ")"
	}
	if k == LBracket {
		return "[", "]"
	}
	if k == LBrace {
		return "{", "}"
	}

	return "", ""
}

// apart reports whether CSS Syntax writes a comment between a and b: the pairs
// of its serialization table, which would otherwise tokenize as one.
func apart(a, b Component) bool {
	if a.Kind == Delim {
		return apartAfterDelim(a.Text, b)
	}
	if a.Kind == Ident {
		return wordLike(b) || b.Kind == CDC || b.Kind == LParen
	}
	if a.Kind == AtKeyword || a.Kind == Hash || a.Kind == Dimension {
		return wordLike(b) || b.Kind == CDC
	}
	if a.Kind == Number {
		return identLike(b) || numberLike(b) || b.Kind == CDC || isDelim(b, "%")
	}

	return false
}

func apartAfterDelim(delim string, b Component) bool {
	switch delim {
	case "#", "-":
		return wordLike(b) || b.Kind == CDC
	case "@":
		return identLike(b) || isDelim(b, "-") || b.Kind == CDC
	case ".", "+":
		return numberLike(b)
	case "/":
		return isDelim(b, "*")
	default:
		return false
	}
}

// wordLike is a token that would join an ident, a number or a dimension before
// it: an ident-like one, a minus, or a number-like one.
func wordLike(c Component) bool {
	return identLike(c) || isDelim(c, "-") || numberLike(c)
}

func identLike(c Component) bool {
	return c.Kind == Ident || c.Kind == Function || c.Kind == URL || c.Kind == BadURL
}

func numberLike(c Component) bool {
	return c.Kind == Number || c.Kind == Percentage || c.Kind == Dimension
}

func isDelim(c Component, text string) bool {
	return c.Kind == Delim && c.Text == text
}
