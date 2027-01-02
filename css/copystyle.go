//ember:token-free
package css

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/styletext"
	"github.com/lantervale/ember/ui"
)

// The properties and keywords a copied style names.
const (
	cssTextDecoration          = "text-decoration"
	cssWhiteSpace              = "white-space"
	cssFontStyle               = "font-style"
	cssFontWeight              = "font-weight"
	cssAllPetiteCaps           = "all-petite-caps"
	cssAllSmallCaps            = "all-small-caps"
	cssPetiteCaps              = "petite-caps"
	cssPreserveBreaks          = "preserve-breaks"
	cssTextDecorationThickness = "text-decoration-thickness"
	cssTextTransform           = "text-transform"
	cssTitlingCaps             = "titling-caps"
	kwEm                       = "em"
	kwSmall                    = "small"
	kwUnderline                = "underline"
	kwUnicase                  = "unicase"
	kwVar                      = "var"
	cssTextDecorationLine      = "text-decoration-line"
	cssTextDecorationColor     = "text-decoration-color"
	cssTextDecorationStyle     = "text-decoration-style"
	cssFontStretch             = "font-stretch"
	cssLineHeight              = "line-height"
	cssBackgroundImage         = "background-image"
	cssDisplay                 = "display"
	cssFloat                   = "float"
	cssLetterSpacing           = "letter-spacing"
	cssTextIndent              = "text-indent"
	cssWordSpacing             = "word-spacing"
	cssTextStrokeWidth         = "-webkit-text-stroke-width"
	cssTransform               = "transform"
	cssFontFamily              = "font-family"
	cssFontSize                = "font-size"
	cssBackgroundColor         = "background-color"
	cssNormal                  = "normal"
	cssColor                   = "color"
	cssTextAlign               = "text-align"
	cssNone                    = "none"
	cssInitial                 = "initial"
	cssFontVariantLigatures    = "font-variant-ligatures"
	cssFontVariantCaps         = "font-variant-caps"
)

// decl is one property of a copied element's style attribute.
type decl struct {
	name, value string
	important   bool
	// percent is a value of one percentage, written as the computed one.
	percent bool
}

// block is a style attribute as Chrome's copy builds it: each property
// once, in the order first set.
type block []decl

func (b block) clone() block { return slices.Clone(b) }

// set gives d's property d's value, in place where b has it, else last.
func (b *block) set(d decl) {
	for i := range *b {
		if (*b)[i].name == d.name {
			(*b)[i] = d
			return
		}
	}
	*b = append(*b, d)
}

// remove drops the properties name sets.
func (b *block) remove(name string) {
	covered := covers(name)
	*b = slices.DeleteFunc(*b, func(d decl) bool {
		return slices.Contains(covered, d.name) || slices.Contains(covers(d.name), name)
	})
}

// covers are the properties name sets: a shorthand's longhands with it.
func covers(name string) []string {
	if long, ok := SideShorthands()[name]; ok {
		return append([]string{name}, long...)
	}
	switch name {
	case cssTextDecoration:
		return []string{name, cssTextDecorationLine, cssTextDecorationThickness, cssTextDecorationStyle,
			cssTextDecorationColor}
	case cssWhiteSpace:
		return []string{name, "white-space-collapse", "text-wrap-mode"}
	case "font":
		return []string{name, cssFontStyle, cssFontVariantLigatures, cssFontVariantCaps, "font-variant-numeric",
			"font-variant-east-asian", "font-variant-alternates", "font-variant-position", "font-variant-emoji",
			cssFontWeight, cssFontStretch, cssFontSize, cssLineHeight, cssFontFamily,
			"font-kerning", "font-size-adjust", "font-optical-sizing"}
	case "background":
		return []string{name, cssBackgroundColor, cssBackgroundImage, "background-position", "background-size",
			"background-repeat", "background-attachment", "background-origin", "background-clip"}
	}
	return []string{name}
}

// text is b as a style attribute's value, the sides of a shorthand that
// b holds whole folded into it, as Chrome writes them.
func (b block) text() string {
	sideOf := map[string]string{}
	for short, long := range SideShorthands() {
		for _, l := range long {
			sideOf[l] = short
		}
	}
	done := map[string]bool{}
	var parts []string
	for _, d := range b {
		if done[d.name] {
			continue
		}
		name, value := d.name, d.value
		if short, side := sideOf[d.name]; side {
			if v, ok := b.fold(SideShorthands()[short], d.important); ok {
				name, value = short, v
				for _, l := range SideShorthands()[short] {
					done[l] = true
				}
			}
		}
		if d.important {
			value += " !important"
		}
		parts = append(parts, name+": "+value+";")
	}
	return strings.Join(parts, " ")
}

// fold is the shorthand value of the sides long when b holds each of
// them at the same importance.
func (b block) fold(long []string, important bool) (string, bool) {
	v := make([]string, len(long))
	for i, l := range long {
		j := slices.IndexFunc(b, func(d decl) bool { return d.name == l })
		if j < 0 || b[j].important != important {
			return "", false
		}
		v[i] = b[j].value
	}
	if len(v) == 2 {
		if v[0] == v[1] {
			return v[0], true
		}
		return v[0] + " " + v[1], true
	}
	switch {
	case v[1] == v[3] && v[0] == v[2] && v[0] == v[1]:
		return v[0], true
	case v[1] == v[3] && v[0] == v[2]:
		return v[0] + " " + v[1], true
	case v[1] == v[3]:
		return v[0] + " " + v[1] + " " + v[2], true
	}
	return strings.Join(v, " "), true
}

// CopiedStyle is styletext.Language's: what a copy writes in the style
// attribute of c's element, as Chrome's StyledMarkupSerializer builds it:
// the wrapping styles where the element wraps, beside the highest node
// written, but those Chrome's own sheet gives it and those its rules and
// style attribute set; then what its style attribute declares; the whole
// merged over what its rules declare, a percentage written as the
// computed value; its float left out unless kept.
func (htmlText) CopiedStyle(c styletext.Copied) string {
	own := folded(c.Own)

	var mine block
	if c.Wraps {
		mine = copiedBlockOf(c.Wrapping).clone()
		for _, name := range chromeDefaults(c.Element) {
			mine.remove(name)
		}
		for _, name := range ownStyle(own, folded(c.Parent)) {
			mine.remove(name)
		}
	}
	for _, x := range own.inline {
		mine.set(fromDeclared(x))
	}
	out := make(block, 0, len(own.rules)+len(mine))
	for _, x := range own.rules {
		out.set(fromDeclared(x))
	}
	for _, x := range mine {
		out.set(x)
	}
	for i, x := range out {
		if !x.percent || c.Style == nil {
			continue
		}
		switch x.name {
		case cssFontSize:
			out[i].value = px(c.Style.Font.Size)
		case cssLineHeight:
			if !c.Style.LineHeight.Normal {
				out[i].value = px(c.Style.LineHeight.Px + c.Style.LineHeight.Factor*c.Style.Font.Size)
			}
		}
	}
	if !c.KeepFloat {
		out.remove(cssFloat)
	}

	return out.text()
}

// WrappedTextStyle is styletext.Language's: the span's style round a
// text beside the highest node written, the wrapping styles shown inline.
func (htmlText) WrappedTextStyle(wrapping any) string {
	st := copiedBlockOf(wrapping).clone()
	st.set(decl{name: cssDisplay, value: kwInline, important: true})
	st.set(decl{name: cssFloat, value: cssNone})

	return st.text()
}

// copiedBlockOf is the block an opaque wrapping value holds, none for nil.
func copiedBlockOf(wrapping any) block {
	b, _ := wrapping.(block)

	return b
}

func fromDeclared(x Declared) decl {
	return decl{name: x.Name, value: x.Value, important: x.Important, percent: x.Percent}
}

// foldedDeclared is what an element's rules, then its style attribute,
// declare, each folded as a copy writes a style attribute (css.DeclaredOf).
type foldedDeclared struct {
	rules, inline []Declared
}

// folded is d, its two lists folded.
func folded(d styletext.Declared) foldedDeclared {
	return foldedDeclared{
		rules:  DeclaredOf(d.Rules),
		inline: DeclaredOf(d.Inline),
	}
}

// ownStyle is the properties an element's rules and style attribute set
// to other than its parent's do, which Chrome takes out of the wrapping
// styles.
func ownStyle(own, parent foldedDeclared) []string {
	values := func(d foldedDeclared) map[string]string {
		out := map[string]string{}
		for _, x := range append(slices.Clone(d.rules), d.inline...) {
			out[x.Name] = x.Value
		}
		return out
	}
	mine, theirs := values(own), values(parent)
	var names []string
	for name, v := range mine {
		if pv, ok := theirs[name]; !ok || pv != v {
			names = append(names, name)
		}
	}
	return names
}

// WrappingStyle is styletext.Language's: the text styles an element of
// the computed style st shows its text in, as Chrome's copy writes them
// round what it wraps: its computed inherited text styles, background
// where one stands under it, the decorations its text takes from its
// ancestors. Nil before the element is styled.
func (htmlText) WrappingStyle(st *computed.Computed, background color.Color) any {
	if st == nil {
		return nil
	}
	italic := map[bool]string{true: kwItalic, false: cssNormal}[st.Font.Italic]
	b := block{
		{name: cssColor, value: rgb(st.Color)},
		{name: cssFontFamily, value: FontFamily(st.Font.Family)},
		{name: cssFontSize, value: px(st.Font.Size)},
		{name: cssFontStyle, value: italic},
		{name: cssFontVariantLigatures, value: orNormal(st.FontVariant.Ligatures)},
		{name: cssFontVariantCaps, value: [...]string{cssNormal, kwSmallCaps, cssAllSmallCaps, cssPetiteCaps,
			cssAllPetiteCaps, kwUnicase, cssTitlingCaps}[st.Font.Caps]},
		{name: cssFontWeight, value: num(st.Font.Weight)},
		{name: cssLetterSpacing, value: copiedSpacingText(st.LetterSpacing, cssNormal)},
		{name: "orphans", value: strconv.Itoa(st.Orphans)},
		{name: cssTextAlign, value: [...]string{kwStart, kwEnd, kwLeft, kwRight, kwCenter, kwJustify, "-webkit-left",
			"-webkit-right", "-webkit-center"}[st.TextAlign]},
		{name: cssTextIndent, value: indent(st.TextIndent)},
		{name: cssTextTransform, value: st.TextTransform.String()},
		{name: "widows", value: strconv.Itoa(st.Widows)},
		{name: cssWordSpacing, value: copiedSpacingText(st.WordSpacing, "0px")},
		{name: cssTextStrokeWidth, value: px(st.TextStroke.Width)},
		{name: cssWhiteSpace, value: [...]string{cssNormal, kwNowrap, kwPre, kwPreWrap, kwPreLine,
			"preserve-breaks nowrap", kwBreakSpaces, "break-spaces nowrap"}[st.WhiteSpace]},
	}
	if background.A > 0 {
		b = append(b, decl{name: cssBackgroundColor, value: rgb(background)})
	}
	if lines := copiedDecorationLines(st); lines != "" {
		return append(b, decl{name: cssTextDecoration, value: lines})
	}
	return append(b, decl{name: cssTextDecorationThickness, value: cssInitial},
		decl{name: cssTextDecorationStyle, value: cssInitial}, decl{name: cssTextDecorationColor, value: cssInitial})
}

// copiedDecorationLines are the lines st's text takes from its ancestors and
// its own text-decoration, as text-decoration-line writes them.
func copiedDecorationLines(st *computed.Computed) string {
	var on computed.DecorationLine
	for _, dec := range st.Decorations {
		on |= dec.Line
	}
	on |= st.TextDecoration.Line
	var names []string
	for _, l := range []struct {
		line computed.DecorationLine
		name string
	}{{computed.Underline, kwUnderline}, {computed.Overline, "overline"}, {computed.LineThrough, "line-through"}} {
		if on&l.line != 0 {
			names = append(names, l.name)
		}
	}
	return strings.Join(names, " ")
}

// chromeDefaults are the text styles Chrome's own sheet gives e, which
// its copy leaves out of the wrapping styles it writes on e: a paste
// gives them again.
func chromeDefaults(e *ui.Node) []string {
	font := []string{cssFontStyle, cssFontVariantLigatures, cssFontVariantCaps, cssFontWeight, cssFontSize,
		cssFontFamily}
	switch e.TagName() {
	case "b", "strong", "h4":
		return []string{cssFontWeight}
	case "i", kwEm, "cite", kwVar, "dfn", "address":
		return []string{cssFontStyle}
	case "code", "kbd", "samp":
		return []string{cssFontFamily}
	case kwPre:
		return []string{cssFontFamily, cssWhiteSpace}
	case "h1", "h2", "h3", "h5", "h6":
		return []string{cssFontSize, cssFontWeight}
	case "th":
		return []string{cssFontWeight, cssTextAlign}
	case "caption", kwCenter:
		return []string{cssTextAlign}
	case kwTable:
		return []string{cssTextIndent}
	case kwSmall, "big", kwSub, "sup":
		return []string{cssFontSize}
	case "u", "ins", "s", "del":
		return []string{cssTextDecoration}
	case "a":
		if _, ok := e.Attr("href"); ok {
			return []string{cssColor, cssTextDecoration}
		}
	case "abbr":
		if _, ok := e.Attr("title"); ok {
			return []string{cssTextDecoration}
		}
	case "mark", "dialog":
		return []string{cssBackgroundColor, cssColor}
	case "hr":
		return []string{cssColor}
	case "input", "select", "button":
		return append(font, cssColor, cssLetterSpacing, cssWordSpacing, cssTextTransform, cssTextIndent, cssTextAlign)
	case "textarea":
		return append(font, cssColor, cssLetterSpacing, cssWordSpacing, cssTextTransform, cssTextIndent, cssTextAlign,
			cssWhiteSpace)
	}
	return nil
}

func rgb(c color.Color) string {
	s := c.SRGB()
	ch := func(v float32) int { return int(math.Round(float64(v) * 255)) }
	if c.A >= 1 {
		return fmt.Sprintf("rgb(%d, %d, %d)", ch(s[0]), ch(s[1]), ch(s[2]))
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", ch(s[0]), ch(s[1]), ch(s[2]), num(c.A))
}

func num(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) }

func px(v float32) string { return num(v) + "px" }

func orNormal(s string) string {
	if s == "" {
		return cssNormal
	}
	return s
}

// copiedSpacingText writes a letter-spacing or a word-spacing, zero as none.
func copiedSpacingText(s computed.Spacing, none string) string {
	switch {
	case s.Px == 0 && s.Percent == 0:
		return none
	case s.Px == 0:
		return num(s.Percent) + "%"
	}
	return px(s.Px)
}

func indent(l computed.Length) string {
	if l.IsPercent && l.Px == 0 {
		return num(l.Percent) + "%"
	}
	return px(l.Px)
}
