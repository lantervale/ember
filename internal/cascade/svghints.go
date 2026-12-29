package cascade

import (
	"strconv"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// svgHints are the attributes of an svg element that say of its look what CSS says by the same name:
// they count under every rule. Their values are CSS text, which the language reads; in a program
// without it no rule is read either, and the picture shows its attributes as they stand.
//
//nolint:gochecknoglobals // a table, never written
var svgHints = []*rules.Hint{
	{
		Attributes: []string{computed.PropFill, computed.PropStroke, computed.PropStrokeWidth},
		Declares:   svgDeclared,
	},
	{
		Attributes: []string{computed.PropFillOpacity, computed.PropStrokeOpacity, computed.PropTextAnchor},
		Declares:   svgDeclared,
	},
	{
		Attributes: []string{computed.PropFontSize, "font-family", "font-weight", "font-style"},
		Declares:   svgDeclared,
	},
}

func svgDeclared(written []rules.Attribute) []rules.Declaration {
	var declared []rules.Declaration
	for _, attribute := range written {
		value := attribute.Value
		if _, err := strconv.ParseFloat(value, 32); err == nil && attribute.Name == computed.PropFontSize {
			value += "px"
		}

		read, _ := StyleReaderPlug.Declared(attribute.Name+": "+value, true)
		declared = append(declared, read...)
	}

	return declared
}
