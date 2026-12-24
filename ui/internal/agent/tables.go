package agent

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

const (
	borderAttribute      = "border"
	borderColorAttribute = "bordercolor"
	frameAttribute       = "frame"
	rulesAttribute       = "rules"
)

// tableLines are the lines a table's rules attribute asks for between its cells.
type tableLines int

const (
	linesUnset tableLines = iota
	linesNone
	linesOfGroups
	linesOfRows
	linesOfColumns
	linesOfAll
)

// sides are the sides of a box, true for those that have a line.
type sides struct {
	top, right, bottom, left bool
}

// tableLook is what the attributes of a table say of its borders.
type tableLook struct {
	// width is its border's, in pixels, the later of border's and frame's.
	width float64
	sized bool
	// bordered is a border attribute of more than 0 pixels.
	bordered bool
	framed   bool
	frame    sides
	// coloured is a bordercolor, even one that is no colour.
	coloured bool
	color    style.AnyColor
	readable bool
	lines    tableLines
}

func tableLookOf(written []rules.Attribute) tableLook {
	var look tableLook
	for _, attribute := range written {
		switch attribute.Name {
		case borderAttribute:
			look.width = borderWidth(attribute.Value)
			look.sized = true
			look.bordered = look.width > 0
		case frameAttribute:
			frame, known := frameOf(attribute.Value)
			if !known {
				continue
			}
			look.width = 1
			look.sized = true
			look.framed = true
			look.frame = frame
		case borderColorAttribute:
			look.coloured = true
			look.color, look.readable = legacyColour(attribute.Value)
		case rulesAttribute:
			look.lines = tableLinesOf(attribute.Value)
		}
	}

	return look
}

// tableBordersOf is what a table says of its own border: outset, or solid with a
// bordercolor; a thin line on the sides of its frame, hidden on the others; with
// rules, collapsed, and hidden where nothing else draws it.
func tableBordersOf(written []rules.Attribute) []rules.Declaration {
	look := tableLookOf(written)

	var declared []rules.Declaration
	if look.readable {
		declared = append(declared, style.BorderColor(look.color)...)
	}
	if look.sized {
		width := style.LineOf(style.Px(look.width))
		declared = append(declared, style.BorderWidth(width)...)
	}
	declared = append(declared, tableStyle(look)...)
	if look.lines != linesUnset {
		declared = append(declared, style.BorderCollapse(style.BordersCollapsed))
	}

	return declared
}

func tableStyle(look tableLook) []rules.Declaration {
	switch {
	case look.framed:
		return frameStyle(look.frame)
	case look.bordered && look.coloured:
		return style.BorderStyle(style.LineSolid)
	case look.bordered:
		return style.BorderStyle(style.LineOutset)
	case look.lines != linesUnset && !look.coloured:
		return style.BorderStyle(style.LineHidden)
	default:
		return nil
	}
}

func frameStyle(frame sides) []rules.Declaration {
	return []rules.Declaration{
		style.BorderTopStyle(frameLine(frame.top)),
		style.BorderRightStyle(frameLine(frame.right)),
		style.BorderBottomStyle(frameLine(frame.bottom)),
		style.BorderLeftStyle(frameLine(frame.left)),
	}
}

func frameLine(drawn bool) style.LineStyle {
	if drawn {
		return style.LineSolid
	}

	return style.LineHidden
}

// cellBordersOf is what a table says of the borders of its cells, a pixel wide: the
// lines of its rules or, without rules, an inset border where the table has one,
// solid with a bordercolor. Their colour is the one the row hands down.
func cellBordersOf(written []rules.Attribute) []rules.Declaration {
	look := tableLookOf(written)

	var lines []rules.Declaration
	switch look.lines {
	case linesOfAll:
		lines = boxedBy(style.LineSolid)
	case linesOfRows:
		lines = aboveAndBelow()
	case linesOfColumns:
		lines = atBothSides()
	case linesUnset:
		lines = cellBox(look)
	case linesNone, linesOfGroups:
	}
	if lines == nil {
		return nil
	}

	return append(lines, style.BorderColor(style.Inherit)...)
}

func cellBox(look tableLook) []rules.Declaration {
	switch {
	case look.bordered && look.coloured:
		return boxedBy(style.LineSolid)
	case look.bordered:
		return boxedBy(style.LineInset)
	default:
		return nil
	}
}

// rowGroupLinesOf is what a table's rules say of its groups of rows.
func rowGroupLinesOf(value string) []rules.Declaration {
	if tableLinesOf(value) != linesOfGroups {
		return nil
	}
	color := []rules.Declaration{
		style.BorderTopColor(style.CurrentColor),
		style.BorderBottomColor(style.CurrentColor),
	}

	return append(aboveAndBelow(), color...)
}

// columnGroupLinesOf is what a table's rules say of its groups of columns.
func columnGroupLinesOf(value string) []rules.Declaration {
	if tableLinesOf(value) != linesOfGroups {
		return nil
	}
	color := []rules.Declaration{
		style.BorderLeftColor(style.CurrentColor),
		style.BorderRightColor(style.CurrentColor),
	}

	return append(atBothSides(), color...)
}

func boxedBy(line style.LineStyle) []rules.Declaration {
	width := style.BorderWidth(style.LineOf(style.Px(1)))

	return append(width, style.BorderStyle(line)...)
}

func aboveAndBelow() []rules.Declaration {
	width := style.LineOf(style.Px(1))

	return []rules.Declaration{
		style.BorderTopWidth(width),
		style.BorderTopStyle(style.LineSolid),
		style.BorderBottomWidth(width),
		style.BorderBottomStyle(style.LineSolid),
	}
}

func atBothSides() []rules.Declaration {
	width := style.LineOf(style.Px(1))

	return []rules.Declaration{
		style.BorderLeftWidth(width),
		style.BorderLeftStyle(style.LineSolid),
		style.BorderRightWidth(width),
		style.BorderRightStyle(style.LineSolid),
	}
}

func tableLinesOf(value string) tableLines {
	switch wordOf(value) {
	case "none":
		return linesNone
	case "groups":
		return linesOfGroups
	case "rows":
		return linesOfRows
	case "cols":
		return linesOfColumns
	case "all":
		return linesOfAll
	default:
		return linesUnset
	}
}

func frameOf(value string) (sides, bool) {
	frames := map[string]sides{
		"void":   {},
		"above":  {top: true},
		"below":  {bottom: true},
		"hsides": {top: true, bottom: true},
		"lhs":    {left: true},
		"rhs":    {right: true},
		"vsides": {right: true, left: true},
		"box":    {top: true, right: true, bottom: true, left: true},
		"border": {top: true, right: true, bottom: true, left: true},
	}
	frame, known := frames[wordOf(value)]

	return frame, known
}

// borderWidth is a border attribute in pixels: the whole number it starts with, 1
// without one.
func borderWidth(value string) float64 {
	width, given := LeadingInteger(value)
	if !given {
		return 1
	}

	return float64(width)
}

// cellSpacingOf is the cellspacing of a table.
func cellSpacingOf(value string) []rules.Declaration {
	room, given := wholePixels(value)
	if !given {
		return nil
	}

	return []rules.Declaration{style.BorderSpacing(style.SpacingOf(room))}
}

// cellPaddingOf is the cellpadding of a table, which its cells take.
func cellPaddingOf(value string) []rules.Declaration {
	room, given := wholePixels(value)
	if !given {
		return nil
	}

	return style.Padding(room)
}

// wholePixels is an attribute that is a whole number of pixels and nothing more.
func wholePixels(value string) (style.Size, bool) {
	pixels, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || pixels < 0 {
		return style.Size{}, false
	}

	return style.Px(float64(pixels)), true
}
