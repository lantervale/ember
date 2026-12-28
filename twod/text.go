package twod

import (
	"strings"
	"sync"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/emojinames"
	"github.com/lantervale/ember/node"
)

//nolint:gochecknoinits // registers the package's node types on import
func init() {
	node.Register(node.Type{New: func() node.Noded { return NewText("") }})
	node.Register(node.Type{New: func() node.Noded { return NewNinePatch(nil) }})
}

// Text draws a string from its position, its top-left corner, wrapped to
// a width when asked.
type Text struct {
	Item
	text   string      `node:"prop"`
	size   float32     `node:"prop"`
	color  color.Color `node:"prop"`
	wrap   float32     `node:"prop"`
	pivot  geom.Vec2   `node:"prop"`
	shadow color.Color `node:"prop"`
	expand bool        `node:"prop"`
	// tracking is room added after each grapheme cluster but a cursive
	// script's letters, in points.
	tracking float32 `node:"prop"`
	// baseline takes the text's origin as its first baseline.
	baseline bool `node:"prop"`
	// pixelated draws the glyphs unsmoothed (Pixelated).
	pixelated bool `node:"prop"`
	// exactCoverage draws them without stem darkening (ExactCoverage).
	exactCoverage bool `node:"prop"`
	// stroke is how wide the glyphs' outlines are drawn (TextStroke).
	stroke float32 `node:"prop"`
	// features are the OpenType features it is shaped with (Features).
	features string `node:"prop"`
	// rightToLeft draws each line from its end (RightToLeft).
	rightToLeft bool `node:"prop"`
	// before and after are the text round it, which it is shaped between
	// (Between), and lead and trail the text beside it it is shaped as one
	// with (Amid).
	before, after string
	lead, trail   string
	face          *Face
	// expanded is text with its shortcodes replaced, for expandedFrom.
	expanded, expandedFrom string
}

// NewText returns white 16-point text.
func NewText(text string, opts ...TextOption) *Text {
	t := Build(
		&Text{Item: Base(), text: text, size: 16, color: color.White, face: Regular(), pivot: geom.V2(0.5, 0.5)},
		"text",
	)
	for _, o := range opts {
		o.text(t)
	}
	return t
}

// Typeface draws a text with face.
func Typeface(face *Face) TextOption {
	return textOption(func(t *Text) {
		if face != nil {
			t.face = face
		}
	})
}

// FontSize is a text's font size in points.
func FontSize(size float32) TextOption {
	return textOption(func(t *Text) {
		if size > 0 {
			t.size = size
		}
	})
}

// Tracking adds points of room after each character (each grapheme
// cluster), as letter spacing; negative tightens the text. The letters,
// digits and punctuation of a script whose letters join (Arabic, Syriac,
// Mongolian, N'Ko, Mandaic, Phags-pa, Hanifi Rohingya) take none, as
// Chrome leaves them, but their spaces do.
func Tracking(points float32) TextOption { return textOption(func(t *Text) { t.tracking = points }) }

// Baseline places a text by its first baseline: the origin, or a Canvas
// Text's at, is where the baseline starts, not the text's top-left; a
// pivot then only moves it across. For text placed by a layout's metrics.
func Baseline() TextOption { return textOption(func(t *Text) { t.baseline = true }) }

func (t *Text) Baseline() bool             { return t.baseline }
func (t *Text) SetBaseline(on bool)        { t.baseline = on }
func (t *Text) Tracking() float32          { return t.tracking }
func (t *Text) SetTracking(points float32) { t.tracking = points }

// Wrap breaks a text into lines no wider than width points, between words.
func Wrap(width float32) TextOption { return textOption(func(t *Text) { t.wrap = width }) }

// ExpandShortcodes draws a text's :name: shortcodes as their emoji, the
// names Slack and GitHub use (:fire:, :+1:, :wave::skin-tone-3:), and
// leaves unknown ones as written.
func ExpandShortcodes() TextOption { return textOption(func(t *Text) { t.expand = true }) }

// Shortcodes is s with its known :name: shortcodes replaced by their
// emoji, unknown ones left as written.
func Shortcodes(s string) string { return emojinames.Expand(s) }

func (t *Text) ExpandShortcodes() bool      { return t.expand }
func (t *Text) SetExpandShortcodes(on bool) { t.expand = on }

// shown is the text as drawn, shortcodes expanded when asked.
func (t *Text) shown(text string) string {
	if !t.expand {
		return text
	}
	if text != t.expandedFrom || t.expanded == "" {
		t.expanded, t.expandedFrom = emojinames.Expand(text), text
	}
	return t.expanded
}

func (t *Text) Text() string           { return t.text }
func (t *Text) SetText(s string)       { t.text = s }
func (t *Text) Color() color.Color     { return t.color }
func (t *Text) SetColor(c color.Color) { t.color = c }

func (t *Text) style() draw.Style {
	return draw.Style{
		Face:        t.face.draw(),
		Size:        t.size,
		Color:       t.color,
		Tracking:    t.tracking,
		Baseline:    t.baseline,
		Pixelated:   t.pixelated,
		Exact:       t.exactCoverage,
		Stroke:      t.stroke,
		Features:    t.features,
		RightToLeft: t.rightToLeft,
		Before:      t.before,
		After:       t.after,
		Lead:        t.lead,
		Trail:       t.trail,
	}
}

// Features shapes a text with its face's OpenType features, written as
// HarfBuzz writes them: "smcp" turns small capitals on, "-liga" the
// ligatures every text has off, "salt=2" takes a feature's second
// alternate. Kerning, ligatures and contextual alternates are on unless
// turned off; a feature the face lacks does nothing.
func Features(features ...string) TextOption {
	return textOption(func(t *Text) { t.features = strings.Join(features, ",") })
}

// Features are the OpenType features t is shaped with, comma separated.
func (t *Text) Features() string { return t.features }

// SetFeatures sets the OpenType features t is shaped with.
func (t *Text) SetFeatures(features ...string) { t.features = strings.Join(features, ",") }

// RightToLeft draws a text of a script written right to left, Arabic
// or Hebrew, from the right: each line, given in the order it is read,
// is shaped so, its letters joined, then laid out from its end, its
// brackets turned round. A line is one direction: text mixing
// directions is cut into runs by its reader first.
func RightToLeft() TextOption { return textOption(func(t *Text) { t.rightToLeft = true }) }

// RightToLeft reports whether t's lines are drawn from their end.
func (t *Text) RightToLeft() bool { return t.rightToLeft }

// SetRightToLeft sets whether t's lines are drawn from their end.
func (t *Text) SetRightToLeft(on bool) { t.rightToLeft = on }

// Between shapes a text as the part of a longer one between before and
// after, as a browser shapes a word cut by an element: a letter that
// joins, Arabic's, takes the form the letters on either side give it.
// Only the text round it is read, never drawn.
func Between(before, after string) TextOption {
	return textOption(func(t *Text) { t.before, t.after = before, after })
}

// Between is the text t is shaped between.
func (t *Text) Between() (string, string) { return t.before, t.after }

// SetBetween sets the text t is shaped between.
func (t *Text) SetBetween(before, after string) { t.before, t.after = before, after }

// Amid shapes a text as one with lead before it and trail after it, as a
// browser shapes the text of elements of one font side by side, and
// draws and measures only its own glyphs: those whose clusters start in
// it. A ligature or a kerned pair across its start is lead's, drawn by
// the text before; one across its end is its own. Between's text is then
// what lies round lead and trail.
func Amid(lead, trail string) TextOption {
	return textOption(func(t *Text) { t.lead, t.trail = lead, trail })
}

// Amid is the text t is shaped as one with, before and after it.
func (t *Text) Amid() (string, string) { return t.lead, t.trail }

// SetAmid sets the text t is shaped as one with.
func (t *Text) SetAmid(lead, trail string) { t.lead, t.trail = lead, trail }

// Pixelated reports whether t's glyphs are drawn unsmoothed.
func (t *Text) Pixelated() bool { return t.pixelated }

// ExactCoverage draws a text's glyphs at their exact coverage, without
// the stem darkening that gives text the weight of Chrome's on macOS: a
// square glyph on whole pixels is those pixels and nothing beside them,
// as Chrome draws -webkit-font-smoothing: antialiased.
func ExactCoverage() TextOption { return textOption(func(t *Text) { t.exactCoverage = true }) }

// ExactCoverage reports whether t's glyphs are drawn without stem
// darkening.
func (t *Text) ExactCoverage() bool { return t.exactCoverage }

// TextStroke draws each glyph of a text as its outline, stroked width
// points wide (half outside it, half inside) with mitred corners, in
// place of the glyph filled: the text drawn filled, then again with
// TextStroke in another colour, is outlined text, as CSS's
// -webkit-text-stroke draws it. 0 fills the glyphs.
func TextStroke(width float32) TextOption {
	return textOption(func(t *Text) { t.stroke = max(width, 0) })
}

func (t *Text) TextStroke() float32         { return t.stroke }
func (t *Text) SetTextStroke(width float32) { t.stroke = max(width, 0) }

// Lines are the text's lines once wrapped.
func (t *Text) Lines() []string {
	var out []string
	for _, para := range strings.Split(t.shown(t.text), "\n") {
		if t.wrap <= 0 {
			out = append(out, para)
			continue
		}
		line := ""
		for _, word := range strings.Fields(para) {
			next := word
			if line != "" {
				next = line + " " + word
			}
			if line != "" && t.style().Measure(next).X > t.wrap {
				out = append(out, line)
				next = word
			}
			line = next
		}
		out = append(out, line)
	}
	return out
}

// Measure is the text's size in points once wrapped.
func (t *Text) Measure() geom.Vec2 {
	var w float32
	lines := t.Lines()
	for _, line := range lines {
		w = max(w, t.style().Measure(line).X)
	}
	return geom.V2(w, float32(len(lines))*t.size*1.25)
}

func (t *Text) Draw(c *Canvas) {
	at := t.Measure()
	at = geom.V2(-at.X*t.pivot.X, -at.Y*t.pivot.Y)
	if t.baseline {
		at.Y = 0
	}
	for _, line := range t.Lines() {
		t.paint(c, at, line)
		at.Y += t.size * 1.25
	}
}

// paint draws one line of t from at, its top-left corner, over its
// shadow, and returns its size.
func (t *Text) paint(c *Canvas, at geom.Vec2, line string) geom.Vec2 {
	s := t.style()
	if c.win != nil {
		s.Density = c.win.ContentScale()
	}
	if t.shadow.A > 0 {
		shade := s
		shade.Color = t.shadow
		c.list.Text(at.Add(geom.V2(1, 1.5)), line, shade)
	}
	return c.list.Text(at, line, s)
}

// Text draws text from at, its top-left corner unless Pivot says
// otherwise, with the options of a Text entity but Wrap: white 16-point
// Regular by default. It returns the text's size, measured once while
// drawing unless the pivot needs it first.
func (u *Canvas) Text(at geom.Vec2, text string, opts ...TextOption) geom.Vec2 {
	t := u.scratchText(text, opts)
	text = t.shown(text)
	if t.pivot.X == 0 && (t.baseline || t.pivot.Y == 0) {
		return t.paint(u, at, text)
	}
	size := t.style().Measure(text)
	off := geom.V2(size.X*t.pivot.X, size.Y*t.pivot.Y)
	if t.baseline {
		off.Y = 0
	}
	t.paint(u, at.Sub(off), text)
	return size
}

// Measure is the size Text would draw text at with opts.
func (u *Canvas) Measure(text string, opts ...TextOption) geom.Vec2 {
	t := u.scratchText(text, opts)
	return t.style().Measure(t.shown(text))
}

// Measure is the size text takes drawn with opts, without a canvas: a
// layout's measure, the same as Canvas.Measure's.
func Measure(text string, opts ...TextOption) geom.Vec2 {
	measuring.Lock()
	defer measuring.Unlock()
	t := &measured
	*t = Text{text: text, size: 16, color: color.White, face: Regular()}
	for _, o := range opts {
		o.text(t)
	}
	return t.style().Measure(t.shown(text))
}

//nolint:gochecknoglobals // the one Text every Measure reuses, under its mutex
var (
	measured  Text
	measuring sync.Mutex
)

// scratchText is the canvas's one Text set up by opts, reused by every
// call so drawing text allocates nothing.
func (u *Canvas) scratchText(text string, opts []TextOption) *Text {
	if u.text == nil {
		u.text = &Text{}
	}
	t := u.text
	*t = Text{text: text, size: 16, color: color.White, face: Regular()}
	for _, o := range opts {
		o.text(t)
	}
	return t
}

// NinePatch stretches a texture to a size, keeping its borders: a frame or
// a speech bubble at any size.
type NinePatch struct {
	Item
	texture                  *Texture  `node:"prop"`
	left, top, right, bottom float32   `node:"prop"`
	size                     geom.Vec2 `node:"prop"`
	pivot                    geom.Vec2 `node:"prop"`
}

// NewNinePatch returns tex stretched to its Size, its Margins kept as
// they are.
func NewNinePatch(tex *Texture, opts ...NinePatchOption) *NinePatch {
	p := Build(&NinePatch{Item: Base(), texture: tex, size: tex.Size(), pivot: geom.V2(0.5, 0.5)}, "nine-patch")
	for _, o := range opts {
		o.ninePatch(p)
	}
	return p
}

// Margins are a nine-patch's left, top, right and bottom borders, in
// texture pixels, kept unstretched.
func Margins(left, top, right, bottom float32) NinePatchOption {
	return ninePatchOption(func(p *NinePatch) { p.SetMargins(left, top, right, bottom) })
}

func (p *NinePatch) Margins() (float32, float32, float32, float32) {
	return p.left, p.top, p.right, p.bottom
}

func (p *NinePatch) SetMargins(left, top, right, bottom float32) {
	p.left, p.top, p.right, p.bottom = left, top, right, bottom
}

func (p *NinePatch) Size() geom.Vec2     { return p.size }
func (p *NinePatch) SetSize(s geom.Vec2) { p.size = s }

func (p *NinePatch) Draw(c *Canvas) {
	if p.texture == nil || p.texture.Image == nil {
		return
	}
	c.NinePatch(
		geom.Rect{X: -p.size.X * p.pivot.X, Y: -p.size.Y * p.pivot.Y, W: p.size.X, H: p.size.Y},
		p.texture,
		p.left,
		p.top,
		p.right,
		p.bottom,
		color.White,
	)
}
