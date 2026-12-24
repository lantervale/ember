package agent

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

const (
	widthAttribute  = "width"
	heightAttribute = "height"
	alignAttribute  = "align"
)

// Hints are the attributes that style their element, for html's defaults as the
// groups forHTML are. Their order counts: of two that set one property, the later
// wins.
func Hints() []rules.Hint {
	groups := []string{"thead", "tbody", "tfoot", "tr"}
	columns := []string{"col", "colgroup"}
	cells := []string{"td", "th"}
	rows := slices.Concat(groups, columns, cells)
	table := []string{"table"}
	tables := slices.Concat(table, cells)
	filled := slices.Concat([]string{"body"}, tables, groups, columns)
	pictures := []string{"img"}
	frames := []string{"iframe"}
	drawings := []string{"svg"}
	blocks := []string{"div", "p", "h1", "h2", "h3", "h4", "h5", "h6", rules.OtherElements}

	width, height := style.Width[style.Size], style.Height[style.Size]
	left, right := style.MarginLeft[style.Size], style.MarginRight[style.Size]
	above, below := style.MarginTop[style.Size], style.MarginBottom[style.Size]

	return []rules.Hint{
		{Elements: filled, Attribute: "bgcolor", Declares: backgroundOf},
		{Elements: filled, Attribute: "background", Declares: pictureOf},
		{Elements: []string{"body"}, Attribute: "text", Declares: textColourOf},
		{Elements: []string{"font"}, Attribute: "color", Declares: textColourOf},
		{Elements: pictures, Attribute: widthAttribute, OfSource: true, Declares: sized(dimension, width)},
		{Elements: pictures, Attribute: heightAttribute, OfSource: true, Declares: sized(dimension, height)},
		{Elements: pictures, Attribute: "hspace", Declares: sized(dimension, left, right)},
		{Elements: pictures, Attribute: "vspace", Declares: sized(dimension, above, below)},
		{Elements: frames, Attribute: widthAttribute, Declares: sized(dimension, width)},
		{Elements: frames, Attribute: heightAttribute, Declares: sized(dimension, height)},
		{Elements: drawings, Attribute: widthAttribute, Declares: sized(svgLength, width)},
		{Elements: drawings, Attribute: heightAttribute, Declares: sized(svgLength, height)},
		{Elements: tables, Attribute: widthAttribute, Declares: sized(tableDimension, width)},
		{Elements: tables, Attribute: heightAttribute, Declares: sized(tableDimension, height)},
		{Elements: columns, Attribute: widthAttribute, Declares: sized(tableDimension, width)},
		{Elements: []string{"tr"}, Attribute: heightAttribute, Declares: sized(tableDimension, height)},
		{Elements: []string{"hr"}, Attribute: widthAttribute, Declares: sized(lineWidth, width)},
		{Elements: pictures, Attribute: alignAttribute, Declares: pictureAlignOf},
		{Elements: frames, Attribute: alignAttribute, Declares: pictureAlignOf},
		{Elements: table, Attribute: alignAttribute, Declares: tableAlignOf},
		{Elements: rows, Attribute: alignAttribute, Declares: linesOf},
		{Elements: rows, Attribute: "valign", Declares: cellPlaceOf},
		{Elements: cells, Attribute: "nowrap", Declares: unwrapped},
		{Elements: blocks, Attribute: alignAttribute, Declares: linesOf},
		{Elements: []string{"hr"}, Attribute: alignAttribute, Declares: lineAlignOf},
		{Elements: []string{"br"}, Attribute: "clear", Declares: clearedOf},
	}
}

func backgroundOf(value string) []rules.Declaration {
	colour, given := legacyColour(value)
	if !given {
		return nil
	}

	return []rules.Declaration{style.BackgroundColor(colour)}
}

func textColourOf(value string) []rules.Declaration {
	colour, given := legacyColour(value)
	if !given {
		return nil
	}

	return []rules.Declaration{style.Color(colour)}
}

func pictureOf(value string) []rules.Declaration {
	address := strings.TrimSpace(value)
	if address == "" {
		return nil
	}

	return []rules.Declaration{style.BackgroundImage(style.Picture(address))}
}

// sized declares each of properties with the size read gives of a value.
func sized(
	read func(value string) (style.Size, bool),
	properties ...func(style.Size) rules.Declaration,
) func(value string) []rules.Declaration {
	return func(value string) []rules.Declaration {
		size, given := read(value)
		if !given {
			return nil
		}

		declared := make([]rules.Declaration, 0, len(properties))
		for _, property := range properties {
			declared = append(declared, property(size))
		}

		return declared
	}
}

// legacyColour is LegacyColour as a colour of a rule.
func legacyColour(value string) (style.AnyColor, bool) {
	colour, given := LegacyColour(value)
	if !given {
		return style.AnyColor{}, false
	}

	red := uint8(colour >> 16 & 0xff)
	green := uint8(colour >> 8 & 0xff)
	blue := uint8(colour & 0xff)

	return style.RGB(red, green, blue), true
}
