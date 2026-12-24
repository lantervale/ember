package agent

import (
	"fmt"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/style"
)

// The settings of the default look ui/style has no function for.

// The look's colours that CSS has a name for.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	black = named("black")
	gray  = named("gray")
	green = named("green")
	white = named("white")
)

// named is CSS's colour of that name, which a copy of an element writes by it.
func named(name string) style.AnyColor {
	rgb, known := values.NamedColour(name)
	if !known {
		panic("agent: no colour is named " + name)
	}
	colour := style.Hex(fmt.Sprintf("#%06x", rgb))
	colour.Name = name

	return colour
}

// displayTable is the box of a table.
//
//nolint:gochecknoglobals // a constant of a struct type
var displayTable = values.NewDisplay(values.DisplayParts{
	Type:  computed.Block,
	Table: true,
})

// displayRuby is a text with others over it, and displayRubyText one of those.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	displayRuby = values.NewDisplay(values.DisplayParts{
		Type: computed.Inline,
		Ruby: computed.RubyRoot,
	})
	displayRubyText = values.NewDisplay(values.DisplayParts{
		Type: computed.Block,
		Ruby: computed.RubyText,
	})
)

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

// paddingInline is the padding at both ends of the lines.
func paddingInline(room style.Size) style.Group {
	return style.Group{
		paddingInlineStart(room),
		flowing("padding-inline-end", "padding-right", room),
	}
}

// paddingBlock is the padding before the first block and after the last.
func paddingBlock(before, after style.Size) style.Group {
	return style.Group{
		flowing("padding-block-start", "padding-top", before),
		flowing("padding-block-end", "padding-bottom", after),
	}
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

func lineHeight(height values.LineHeight) style.Declaration {
	return said("line-height", height)
}

func textIndent(room style.Size) style.Declaration {
	return said("text-indent", values.Indent{Length: room})
}

func unselectable() style.Declaration {
	return said("user-select", computed.SelectNone)
}

// noPointer leaves the pointer to what is under the element.
func noPointer() style.Declaration {
	return said("pointer-events", true)
}

// quoteMark is the mark that opens or closes a quote, by the language and by how
// deep it stands in others.
func quoteMark(mark computed.ContentItemKind) style.Declaration {
	return said("content", values.Content{
		Kind:  computed.ContentItems,
		Parts: []values.ContentPart{{Said: computed.ContentItem{Kind: mark}}},
	})
}

// textDecoration is the lines of a text, in its colour, as thick as its font has
// them.
func textDecoration(lines computed.DecorationLine, drawn computed.DecorationStyle) style.Group {
	return style.Group{
		said("text-decoration-line", lines),
		said("text-decoration-style", drawn),
		said("text-decoration-color", style.CurrentColor),
		said("text-decoration-thickness", values.Thickness{}),
	}
}

// noBackground is an element with nothing drawn behind its content.
func noBackground() style.Group {
	group := style.Group{
		style.BackgroundImage(style.NoImage),
	}
	for _, name := range []string{
		"background-color",
		"background-repeat",
		"background-position-x",
		"background-position-y",
		"background-size",
		"background-attachment",
		"background-origin",
		"background-clip",
	} {
		group = append(group, keyword(name, style.Initial))
	}

	return group
}

// shine is a gauge's bar, lit near its top and dark along its middle.
func shine(edge, light, middle string) style.Group {
	stop := func(colour string, percent float64) values.Stop {
		return values.Stop{
			Colour: style.Hex(colour),
			At:     style.Percent(percent),
			Placed: true,
		}
	}
	downward := values.Gradient{
		Kind:      computed.LinearGradient,
		Toward:    true,
		SideAngle: 180,
		Legacy:    true,
		Stops: []values.Stop{
			{Colour: style.Hex(edge)},
			stop(light, 20),
			stop(middle, 45),
			stop(middle, 55),
			{Colour: style.Hex(edge)},
		},
	}
	picture := style.Image{
		Kind:     values.ImageGradient,
		Gradient: &downward,
	}

	return append(noBackground(), style.BackgroundImage(picture))
}

// withinTheView is the whole of the view but for a dialog's border and padding.
func withinTheView() style.Size {
	all := values.Pct(100)
	withoutBorder, _ := all.Add(values.Pixels(6), -1)
	inside, _ := withoutBorder.Add(values.Ems(2), -1)

	return values.NewSize(computed.Fixed, inside)
}

// system is the system colour of that name, by the scheme the element is in.
func system(name string) style.AnyColor {
	named, known := values.SystemColour(name)
	if !known {
		panic("agent: no system colour is named " + name)
	}

	return style.AnyColor{
		Kind: values.ColourWritten,
		Expr: named,
	}
}

// minBlockSize is the least height of a box whose lines are horizontal.
func minBlockSize(least style.Size) style.Declaration {
	return flowing("min-block-size", "min-height", least)
}

// font is a text of the size in the family, plain in everything else of its font.
func font(size style.Size, family string) style.Group {
	group := style.Group{
		style.FontSize(size),
		style.FontFamily(family),
		style.FontWeight(style.WeightNormal),
		said("font-stretch", values.Stretch{
			Kind:    values.StretchPercent,
			Percent: 100,
		}),
	}
	for _, name := range []string{
		"font-style",
		"line-height",
		"font-variant-caps",
		"font-variant-ligatures",
		"font-variant-numeric",
		"font-variant-east-asian",
		"font-variant-alternates",
		"font-variant-position",
		"font-feature-settings",
		"font-kerning",
		"font-optical-sizing",
	} {
		group = append(group, keyword(name, style.Initial))
	}

	return group
}

// lightDark is light in the light scheme and dark in the dark one, by the scheme
// the element is in.
func lightDark(light, dark style.AnyColor) style.AnyColor {
	return style.AnyColor{
		Kind: values.ColourWritten,
		Expr: values.LightDark{
			Light: expression(light),
			Dark:  expression(dark),
		},
		Modern: true,
	}
}

// expression is colour as a part of another.
func expression(colour style.AnyColor) values.Expr {
	if colour.Kind == values.ColourWritten {
		return colour.Expr
	}

	return values.Plain{
		Name: colour.Name,
		C:    colour.Plain,
	}
}

// appearance is whether a control draws a look of its own.
func appearance(kind computed.Appearance) style.Declaration {
	return said("appearance", kind)
}

// padding is the room inside the border: over the content, on both its sides and
// under it.
func padding(top, sides, bottom style.Size) style.Group {
	return style.Group{
		style.PaddingTop(top),
		style.PaddingRight(sides),
		style.PaddingBottom(bottom),
		style.PaddingLeft(sides),
	}
}

// inherited gives the property name its value on the parent.
func inherited(name string) style.Declaration {
	return keyword(name, style.Inherit)
}

func keyword(name string, word style.Keyword) style.Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:       name,
		Keyword:    word,
		MayInherit: word == style.Inherit,
	})
}

// said gives the property name value, in the property's own type.
func said(name string, value any) style.Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      name,
		Specified: value,
		Read:      true,
	})
}
