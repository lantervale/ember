package agent

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

const (
	widthAttribute  = "width"
	heightAttribute = "height"
	alignAttribute  = "align"
	colorAttribute  = "color"
	sizeAttribute   = "size"
	typeAttribute   = "type"
)

// Hints are the attributes that style their element, for html's defaults as the
// groups forHTML are. Their order counts: of two that set one property, the later
// wins.
func Hints() []rules.Hint {
	rowGroups := []string{"thead", "tbody", "tfoot"}
	groups := slices.Concat(rowGroups, []string{"tr"})
	columns := []string{"col", "colgroup"}
	cells := []string{"td", "th"}
	rows := slices.Concat(groups, columns, cells)
	table := []string{"table"}
	tables := slices.Concat(table, cells)
	filled := slices.Concat([]string{"body"}, tables, groups, columns)
	pictures := []string{"img"}
	frames := []string{"iframe"}
	drawings := []string{"svg"}
	line := []string{"hr"}
	font := []string{"font"}
	blocks := []string{"div", "p", "h1", "h2", "h3", "h4", "h5", "h6", rules.OtherElements}

	width, height := style.Width[style.Size], style.Height[style.Size]
	left, right := style.MarginLeft[style.Size], style.MarginRight[style.Size]
	above, below := style.MarginTop[style.Size], style.MarginBottom[style.Size]

	return slices.Concat(imageButtonHints(), []rules.Hint{
		valued(filled, "bgcolor", backgroundOf),
		valued(filled, "background", pictureOf),
		valued([]string{"body"}, "text", textColourOf),
		valued(font, colorAttribute, textColourOf),
		ofSource(valued(pictures, widthAttribute, sized(dimension, width))),
		ofSource(valued(pictures, heightAttribute, sized(dimension, height))),
		valued(pictures, "hspace", sized(dimension, left, right)),
		valued(pictures, "vspace", sized(dimension, above, below)),
		valued(frames, widthAttribute, sized(dimension, width)),
		valued(frames, heightAttribute, sized(dimension, height)),
		valued(drawings, widthAttribute, sized(svgLength, width)),
		valued(drawings, heightAttribute, sized(svgLength, height)),
		valued(tables, widthAttribute, sized(tableDimension, width)),
		valued(tables, heightAttribute, sized(tableDimension, height)),
		valued(columns, widthAttribute, sized(tableDimension, width)),
		valued([]string{"tr"}, heightAttribute, sized(tableDimension, height)),
		valued(line, widthAttribute, sized(lineWidth, width)),
		valued(pictures, alignAttribute, pictureAlignOf),
		valued(frames, alignAttribute, pictureAlignOf),
		valued(table, alignAttribute, tableAlignOf),
		valued(rows, alignAttribute, linesOf),
		valued(rows, "valign", cellPlaceOf),
		valued(cells, "nowrap", unwrapped),
		valued(blocks, alignAttribute, linesOf),
		valued(line, alignAttribute, lineAlignOf),
		valued([]string{"br"}, "clear", clearedOf),
		valued(table, "cellspacing", cellSpacingOf),
		{
			Elements:   table,
			Attributes: []string{borderAttribute, borderColorAttribute, frameAttribute, rulesAttribute},
			Declares:   tableBordersOf,
		},
		ofTable(valued(rowGroups, rulesAttribute, rowGroupLinesOf)),
		ofTable(valued([]string{"colgroup"}, rulesAttribute, columnGroupLinesOf)),
		ofTable(valued(cells, "cellpadding", cellPaddingOf)),
		{
			Elements:   cells,
			From:       rules.TableAttributes,
			Attributes: []string{borderAttribute, borderColorAttribute, rulesAttribute},
			Declares:   cellBordersOf,
		},
		valued(pictures, borderAttribute, pictureBorderOf),
		{
			Elements:   line,
			Attributes: []string{colorAttribute, noshadeAttribute},
			Declares:   lineColourOf,
		},
		valued(line, sizeAttribute, lineSizeOf),
		valued(font, sizeAttribute, fontSizeOf),
		valued(font, "face", fontFacesOf),
		valued([]string{"ol"}, typeAttribute, numberingOf),
		valued([]string{"ul"}, typeAttribute, bulletOf),
		valued([]string{"li"}, typeAttribute, markerOf),
	})
}

// imageButtonHints are those of an img that an input of type image takes too.
func imageButtonHints() []rules.Hint {
	width, height := style.Width[style.Size], style.Height[style.Size]
	left, right := style.MarginLeft[style.Size], style.MarginRight[style.Size]
	above, below := style.MarginTop[style.Size], style.MarginBottom[style.Size]

	return []rules.Hint{
		ofImageButton(widthAttribute, sized(dimension, width)),
		ofImageButton(heightAttribute, sized(dimension, height)),
		ofImageButton("hspace", sized(dimension, left, right)),
		ofImageButton("vspace", sized(dimension, above, below)),
		ofImageButton(alignAttribute, pictureAlignOf),
		ofImageButton(borderAttribute, pictureBorderOf),
	}
}

// ofImageButton is the hint of one attribute on an input of type image, which says nothing on another.
func ofImageButton(attribute string, declares func(value string) []rules.Declaration) rules.Hint {
	return rules.Hint{
		Elements:   []string{"input"},
		Attributes: []string{typeAttribute, attribute},
		Declares: func(written []rules.Attribute) []rules.Declaration {
			value, given, image := "", false, false
			for _, w := range written {
				if w.Name == typeAttribute {
					image = strings.EqualFold(w.Value, "image")
					continue
				}
				value, given = w.Value, true
			}
			if !given || !image {
				return nil
			}

			return declares(value)
		},
	}
}

// valued is the hint of one attribute, by its value alone.
func valued(elements []string, attribute string, declares func(value string) []rules.Declaration) rules.Hint {
	return rules.Hint{
		Elements:   elements,
		Attributes: []string{attribute},
		Declares: func(written []rules.Attribute) []rules.Declaration {
			return declares(written[0].Value)
		},
	}
}

// ofSource is hint read from the source element a picture chose.
func ofSource(hint rules.Hint) rules.Hint {
	hint.From = rules.SourceAttributes

	return hint
}

// ofTable is hint read from the table its elements are in.
func ofTable(hint rules.Hint) rules.Hint {
	hint.From = rules.TableAttributes

	return hint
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

// legacyColour is legacyRGB as a colour of a rule.
func legacyColour(value string) (style.AnyColor, bool) {
	colour, given := legacyRGB(value)
	if !given {
		return style.AnyColor{}, false
	}

	red := uint8(colour >> 16 & 0xff)
	green := uint8(colour >> 8 & 0xff)
	blue := uint8(colour & 0xff)

	return style.RGB(red, green, blue), true
}
