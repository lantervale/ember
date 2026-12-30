package cascade

import (
	"strconv"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// svgHints are the attributes of an svg element, and of a shape in one, that say of its look what
// CSS says by the same name: they count under every rule. Their values are CSS text, which the
// language reads; in a program without it no rule is read either, and the picture shows its
// attributes as they stand.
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
		Attributes: []string{
			computed.PropStrokeLinecap, computed.PropStrokeLinejoin, computed.PropStrokeMiterlimit,
			computed.PropStrokeDasharray, computed.PropStrokeDashoffset,
		},
		Declares: svgDeclared,
	},
	{
		Attributes: []string{computed.PropFillRule, computed.PropClipRule, computed.PropPaintOrder},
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

		declared = append(declared, StyleReaderPlug.Attribute(attribute.Name, value)...)
	}

	return declared
}
