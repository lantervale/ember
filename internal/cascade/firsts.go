package cascade

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// firsts keeps, through the tree under root, the styles of the first
// lines and the boxes of the first letters (decision 0127): what each
// block's ::first-line makes of its text and of the inline elements on
// its first line, which layout gives that line, and the node of its
// ::first-letter with the letter its first text starts with.
func (r *restyler) firsts(root *dom.Node) {
	data := dom.Data(root)
	if !r.firstLine && !r.firstLetter && !data.Firsts() || data.Style == nil {
		return
	}
	data.SetFirsts(r.firstLine || r.firstLetter)
	over, transit, warns := r.over, r.transit, len(r.warns)
	r.over, r.transit = nil, nil
	defer func() { r.over, r.transit, r.warns = over, transit, r.warns[:warns] }()
	r.firstsOf(root, nil, data.Style.Font.Size)
}

// firstsOf keeps n's and its subtree's, line being the style of the first
// line n's first line is, as the first block of a block whose first line
// it holds, nil for none.
func (r *restyler) firstsOf(n *dom.Node, line *computed.Computed, rem float32) {
	data := dom.Data(n)
	st := data.Style
	if st == nil || st.Display == computed.DisplayNone {
		r.dropFirsts(n)
		return
	}
	container := blockContainer(st) && laysOutText(n)
	if !container {
		line = nil
	}
	if container && r.firstLine && r.may(n, "first-line") {
		parent := st
		if line != nil {
			parent = line
		}
		if fl := r.firstStyle(n, parent, rem, "first-line"); fl != nil {
			line = fl
		}
	}
	r.setLine(n, n, line)
	r.backOf(n, data, line)
	open := line != nil
	r.lineContent(n, n, line, rem, &open)
	if container {
		r.letterOf(n, data, rem)
	}
}

// lineContent keeps the first line's styles of what n holds, line being
// n's style there (nil when n holds no first line), for block, whose
// first line it is. open is set while nothing of the line came before: a
// block then starts it.
func (r *restyler) lineContent(n, block *dom.Node, line *computed.Computed, rem float32, open *bool) {
	for k := range dom.Drawn(n) {
		if k.IsText() {
			if strings.TrimLeft(k.Text(), " \t\n\r\f") != "" {
				*open = false
			}
			continue
		}
		st := dom.Data(k).Style
		switch {
		case st == nil || st.Display == computed.DisplayNone:
			r.dropFirsts(k)
		case leavesTheFlow(st):
			r.firstsOf(k, nil, rem)
		case dom.TagOf(k) != dom.Br && !laysOutText(k) || st.Display == computed.InlineBlock ||
			st.Display == computed.InlineFlex || st.Display == computed.InlineGrid:
			*open = false
			r.setLine(k, block, nil)
			r.firstsOf(k, nil, rem)
		case st.Display == computed.Inline || st.Display == computed.Contents:
			var in *computed.Computed
			if line != nil {
				in = r.underLine(n, k, line, rem)
			}
			r.setLine(k, block, in)
			if dom.TagOf(k) == dom.Br {
				*open = false
			}
			r.lineContent(k, block, in, rem, open)
		case st.Ruby == computed.RubyText:
			*open = false
			r.annotationFirsts(k, block, line, rem)
		default:
			var first *computed.Computed
			if *open {
				first = line
			}
			*open = false
			r.firstsOf(k, first, rem)
		}
	}
}

// annotationFirsts keeps the first line's styles of k, a ruby's annotation on
// block's first line, line being its ruby's there, nil elsewhere: its own
// ::first-line is none of its business, as in Chrome.
func (r *restyler) annotationFirsts(k, block *dom.Node, line *computed.Computed, rem float32) {
	var in *computed.Computed
	if line != nil {
		in = r.underLine(dom.ParentOf(k), k, line, rem)
	}
	r.setLine(k, block, in)
	r.backOf(k, dom.Data(k), nil)

	open := false
	r.lineContent(k, block, in, rem, &open)
	r.letterOf(k, dom.Data(k), rem)
}

// underLine is the style of k, an inline element or a ::before or ::after
// of n, on a first line: its own, inheriting from line, n's style there.
func (r *restyler) underLine(n, k *dom.Node, line *computed.Computed, rem float32) *computed.Computed {
	if p := dom.PseudoOf(k); p != dom.NoPseudo {
		if s := r.generated(n, line, rem, p.String()); s != nil {
			return s
		}
		return nil
	}
	return r.compute(k, line, rem)
}

// setLine gives k the style line on block's first line, the one it had
// kept when equal, and lays block out again when it changed.
func (r *restyler) setLine(k, block *dom.Node, line *computed.Computed) {
	data := dom.Data(k)
	if line == nil && data.FirstLine() == nil || line != nil && data.FirstLine() != nil && data.FirstLine().Equal(line) {
		return
	}
	data.SetFirstLine(line)
	relayout(block)
}

// backOf keeps the node of the box behind n's first line while line has a
// background or a box-shadow: the line's style less its opacity, which
// Chrome draws nothing by there.
func (r *restyler) backOf(n *dom.Node, data *dom.Pipeline, line *computed.Computed) {
	if line == nil || line.Background.A <= 0 && len(line.BackgroundImages) == 0 && len(line.Shadows) == 0 {
		if data.LineBack() != nil {
			data.SetLineBack(nil)
			relayout(n)
		}
		return
	}
	st := line.Clone()
	st.Opacity = 1
	g := data.LineBack()
	if g == nil {
		g = dom.NewGenerated(n, dom.FirstLine)
		data.SetLineBack(g)
		relayout(n)
	}
	if gd := dom.Data(g); gd.Style == nil || !gd.Style.Equal(st) {
		gd.Style, gd.Shown = st, st
		relayout(n)
	}
}

// dropFirsts forgets what n's subtree kept of first lines and letters.
func (r *restyler) dropFirsts(n *dom.Node) {
	dom.WalkStyled(n, func(k *dom.Node) bool {
		if k.IsText() {
			return false
		}
		data := dom.Data(k)
		if data.FirstLine() != nil || data.LineBack() != nil {
			data.SetFirstLine(nil)
			data.SetLineBack(nil)
			relayout(k)
		}
		if data.FirstLetter() != nil {
			r.dropLetter(k, data)
		}
		for _, g := range []*dom.Node{data.Before, data.After} {
			if g != nil {
				dom.Data(g).SetFirstLine(nil)
			}
		}
		return true
	})
}

// relayout lays n out again, and so its ancestors.
func relayout(n *dom.Node) {
	dom.Data(n).Dirty |= dom.DirtyLayout
	dom.MarkAbove(n)
}

// firstStyle is the style of n's pseudo-element name, inheriting from
// parent, nil when no rule matches it.
func (r *restyler) firstStyle(n *dom.Node, parent *computed.Computed, rem float32, name string) *computed.Computed {
	matched := r.pm.matchedFor(n, r.sheets, nil, name)
	if len(matched) == 0 {
		return nil
	}
	casc := r.pm.cascadeFor(matched, name, parent)
	c := computed.Starting(initial, parent)
	x := &ctx{c: c, parent: parent, em: parent.Font.Size, rem: rem, env: r.env, overlay: r.overlay, node: n,
		self: true}
	x.cascaded(casc, false)
	return c
}

// letterOf keeps n's ::first-letter: its style, inheriting from the
// element its letter is in, and the letter.
func (r *restyler) letterOf(n *dom.Node, data *dom.Pipeline, rem float32) {
	var text *dom.Node
	end := 0
	if r.firstLetter && r.may(n, "first-letter") {
		text, end, _ = letterIn(n, r.textOf)
	}
	if text != nil && dom.Data(text).Letter() != nil && dom.Data(text).Letter() != data.FirstLetter() {
		// a block inside takes it with its own
		text = nil
	}
	var st *computed.Computed
	if text != nil {
		in := dom.ParentOf(text)
		parent := dom.Data(in).FirstLine()
		if parent == nil {
			parent = dom.Data(in).Style
		}
		st = r.firstStyle(n, parent, rem, "first-letter")
	}
	if st == nil {
		if data.FirstLetter() != nil {
			r.dropLetter(n, data)
		}
		return
	}
	letter := r.textOf(text)[:end]
	if dom.Data(dom.ParentOf(text)).Style.WhiteSpace.Collapse() != computed.Preserve {
		letter = strings.TrimLeft(letter, " \t\n\r\f")
	}
	if st.InitialLetter.Size > 0 {
		r.dropCap(st, data.Style, letter)
	}
	g := data.FirstLetter()
	if g == nil {
		g = dom.NewGenerated(n, dom.FirstLetter)
		data.SetFirstLetter(g)
		relayout(n)
	}
	gd := dom.Data(g)
	if gd.Style == nil || !gd.Style.Equal(st) {
		gd.Style, gd.Shown = st, st
		relayout(n)
	}
	if dom.ChildCount(g) != 1 || dom.FirstChild(g).Text() != letter {
		dom.SetGenerated(g, []*dom.Node{dom.NewText(letter)})
		relayout(n)
	}
	for k := range dom.ChildrenOf(g) {
		dom.Data(k).Style, dom.Data(k).Shown = gd.Style, gd.Style
	}
	if old := gd.Letter(); old != text || dom.Data(text).LetterEnd() != end {
		if old != nil && old != text {
			dom.Data(old).SetLetter(nil)
			dom.Data(old).SetLetterEnd(0)
		}
		gd.SetLetter(text)
		dom.Data(text).SetLetter(g)
		dom.Data(text).SetLetterEnd(end)
		relayout(n)
		if p := dom.ParentOf(text); p != nil {
			relayout(p)
		}
	}
}

// dropLetter takes n's ::first-letter away.
func (r *restyler) dropLetter(n *dom.Node, data *dom.Pipeline) {
	g := data.FirstLetter()
	if t := dom.Data(g).Letter(); t != nil && dom.Data(t).Letter() == g {
		dom.Data(t).SetLetter(nil)
		dom.Data(t).SetLetterEnd(0)
		if p := dom.ParentOf(t); p != nil {
			relayout(p)
		}
	}
	data.SetFirstLetter(nil)
	relayout(n)
}

// textOf is text node n's text as it is shown: a translation's.
func (r *restyler) textOf(n *dom.Node) string {
	if r.shown != nil {
		return r.shown(n)
	}
	return n.Text()
}

// leavesTheFlow reports whether the box of an element of style st is out of the lines round
// it: floated, or placed on its own. One of display: contents has no box, whatever it says.
func leavesTheFlow(st *computed.Computed) bool {
	if st.Display == computed.Contents {
		return false
	}

	return st.Float != computed.FloatNone || st.Position == computed.Absolute || st.Position == computed.FixedPosition
}

// letterIn finds the text node n's first letter is in, and where the
// letter ends in what textOf says it shows, as Chrome looks for it: in
// the first text of its flow, through inline elements, a ruby's
// annotations, ::before and the first block inside, past floats and
// positioned elements; a picture, a
// control, an inline block, a br or a block without text before any text
// has none taken. stop is set once the search is over, found or not.
func letterIn(n *dom.Node, textOf func(*dom.Node) string) (*dom.Node, int, bool) {
	for k := range dom.Drawn(n) {
		if k.IsText() {
			s := textOf(k)
			if strings.TrimLeft(s, " \t\n\r\f") == "" {
				continue
			}
			if end := letterEnd(s); end > 0 {
				return k, end, true
			}
			return nil, 0, true
		}
		st := dom.Data(k).Style
		switch {
		case st == nil || st.Display == computed.DisplayNone || leavesTheFlow(st):
			continue
		case !laysOutText(k) || st.Display == computed.InlineBlock || st.Display == computed.InlineFlex ||
			st.Display == computed.InlineGrid:
			return nil, 0, true
		case st.Display == computed.Inline || st.Display == computed.Contents || st.Ruby == computed.RubyText:
			if t, end, stop := letterIn(k, textOf); stop {
				return t, end, true
			}
		case blockContainer(st):
			t, end, _ := letterIn(k, textOf)

			return t, end, true
		default:
			return nil, 0, true
		}
	}
	return nil, 0, false
}

// letterEnd is where the first letter of s ends, in bytes, past the
// spaces before it, the punctuation round it: 0 when s has none before a
// space or its end. Before the letter it takes every punctuation with
// the typographic spaces between; after it every punctuation but opening
// ones and dashes, with the typographic spaces between that are not word
// separators (css-pseudo-4, as Chrome).
func letterEnd(s string) int {
	i := 0
	for i < len(s) {
		c, w := utf8.DecodeRuneInString(s[i:])
		lead := letterSpace(c) || unicode.IsPunct(c) || i > 0 && typographicSpace(c)
		if !lead {
			break
		}
		i += w
	}
	if c, _ := utf8.DecodeRuneInString(s[i:]); i == len(s) || letterSpace(c) || typographicSpace(c) {
		return 0
	}
	g, _, _, _ := uniseg.FirstGraphemeClusterInString(s[i:], -1)
	i += len(g)
	for j := i; j < len(s); {
		c, w := utf8.DecodeRuneInString(s[j:])
		switch {
		case unicode.IsPunct(c) && !unicode.In(c, unicode.Ps, unicode.Pd):
			i = j + w
		case !typographicSpace(c) || c == ' ' || c == '\u00a0':
			return i
		}
		j += w
	}
	return i
}

func letterSpace(c rune) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// typographicSpace is a space a first letter takes between it and its
// punctuation: a Zs but the ideographic space.
func typographicSpace(c rune) bool { return c != '\u3000' && unicode.Is(unicode.Zs, c) }

// blockContainer reports whether st lays out a block container, which
// has a first line: a block, a list item, an inline block, a cell or a
// caption; not a flex or grid container, nor a table.
func blockContainer(st *computed.Computed) bool {
	switch st.Display {
	case computed.Block, computed.InlineBlock:
		return !st.Table && (st.TablePart == computed.NoTablePart || st.TablePart == computed.TableCell ||
			st.TablePart == computed.TableCaption)
	case computed.Inline, computed.FlexDisplay, computed.InlineFlex, computed.GridDisplay, computed.InlineGrid,
		computed.DisplayNone,
		computed.Contents:
	}
	return false
}

// laysOutText reports an element whose content is text laid out in lines:
// one that takes ::before and ::after, but a checkbox and a radio, which
// are drawn whole however they generate.
func laysOutText(n *dom.Node) bool { return generates(n) && dom.TagOf(n) != dom.Input }
