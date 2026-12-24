package agent

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/style"
)

// The settings of the default look ui/style has no function for.

// gray is CSS's colour of that name.
//
//nolint:gochecknoglobals // a constant of a struct type
var gray = style.Hex("#808080")

// displayTable is the box of a table.
//
//nolint:gochecknoglobals // a constant of a struct type
var displayTable = values.NewDisplay(values.DisplayParts{
	Type:  computed.Block,
	Table: true,
})

// displayPart is the box of a part of a table.
func displayPart(part computed.TablePart) style.DisplayKind {
	return values.NewDisplay(values.DisplayParts{
		Type:      computed.Block,
		TablePart: part,
	})
}

// marginBlock is the margin before and after a block, along the way blocks follow
// each other.
func marginBlock(room style.Size) style.Group {
	return style.Group{
		flowing("margin-block-start", "margin-top", room),
		flowing("margin-block-end", "margin-bottom", room),
	}
}

// marginInline is the margin at both ends of the lines.
func marginInline(room style.Size) style.Group {
	return style.Group{
		marginInlineStart(room),
		flowing("margin-inline-end", "margin-right", room),
	}
}

func marginInlineStart(room style.Size) style.Declaration {
	return flowing("margin-inline-start", "margin-left", room)
}

func paddingInlineStart(room style.Size) style.Declaration {
	return flowing("padding-inline-start", "padding-left", room)
}

// flowing gives the logical property name a size, physical being the property it is
// in horizontal lines written from the left.
func flowing(name, physical string, size style.Size) style.Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      physical,
		Logical:   name,
		Flow:      true,
		Specified: size,
		Read:      true,
	})
}

func unicodeBidi(kind computed.UnicodeBidi) style.Declaration {
	return said("unicode-bidi", kind)
}

func direction(way computed.Direction) style.Declaration {
	return said("direction", way)
}

// tabularFigures are digits of one width, which line up from a line to the next.
func tabularFigures() style.Declaration {
	return said("font-variant-numeric", "tabular-nums")
}

// textAsWritten leaves the case of a text.
func textAsWritten() style.Declaration {
	return said("text-transform", computed.TextTransform{})
}

// said gives the property name value, in the property's own type.
func said(name string, value any) style.Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      name,
		Specified: value,
		Read:      true,
	})
}
