package layout

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/exif"
)

// defaultWidth and defaultHeight are the size CSS gives a replaced
// element whose picture asks for none.
const defaultWidth, defaultHeight = 300, 150

// brokenIcon is the side of the icon an img that didn't load shows, as Chrome's
// (paint.BrokenIcon).
const brokenIcon = 16

// noRatio is the Ratio of the shape of an img with no picture and no proportions from
// its attributes: its icon and alt text give it a size, never proportions, as Chrome's.
const noRatio = -1

// pictured reports an element laid out as a picture: an img, an svg, or
// one its content property replaces by a picture.
func pictured(e *dom.Node) bool {
	_, replaced := dom.ContentPicture(e)

	return dom.ShowsItsPicture(e) || dom.TagOf(e) == dom.Svg || replaced
}

// buildImage makes an img a replaced box, sized by its picture. One whose picture
// Images doesn't find is sized as Chrome sizes a broken image: its icon and its alt
// text on a line, the icon alone without alt text, nothing with an empty one. One on its
// way is a picture of no size.
func (t *tree) buildImage(n *node, e *dom.Node) {
	n.replaced = true
	n.natural, n.shape, n.sized = pictureOf(e, n.st, t.images, t.fonts)
	n.missing = !n.sized && isMissing(e, t.images)
	n.box.Loading = (!n.sized || dom.AutoSizes(e)) && awaits(e, t.images)
	n.turnPicture()
}

// isMissing reports whether e asks for a picture that images does not find and no longer waits for.
func isMissing(e *dom.Node, images box.Images) bool {
	if images == nil || !dom.AsksForPicture(e) {
		return false
	}
	src, _ := dom.Picture(e)
	_, found := images.ImageSize(src)

	return !found && !isLoading(images, src)
}

// awaits reports whether the picture of e is on its way, asking for it where nothing did.
func awaits(e *dom.Node, images box.Images) bool {
	src, named := dom.Picture(e)
	if images == nil || !named || src == "" {
		return false
	}
	_, found := images.ImageSize(src)

	return !found && isLoading(images, src)
}

// isLoading reports whether the picture src names is on its way to images. No src names none, and nothing
// tells the layout that it failed.
func isLoading(images box.Images, src string) bool {
	if src == "" {
		return false
	}
	waiting, ok := images.(box.LoadingImages)

	return ok && waiting.ImageLoading(src)
}

// keepsItsSize reports a box that no container stretches by itself, a replaced one. What stands for a
// missing picture is none, as in Chrome: a box with an icon and a text in it, until the picture lands.
func (n *node) keepsItsSize() bool {
	if !n.missing {
		return n.replaced
	}
	if n.st.Size.Width.Kind == computed.Auto || n.st.Size.Height.Kind == computed.Auto {
		n.intrinsic = true
	}

	return false
}

// pictureOf is what the picture of the img e gives its box: its natural size at the
// density it was chosen for, and for a picture that doesn't ask for a size of pixels
// what it asks for, sized being whether e has one. An img whose sizes start with auto is
// 300 by 150 without proportions whatever its picture, as Chrome's sheet has it
// (contain: size; contain-intrinsic-size: 300px 150px).
func pictureOf(e *dom.Node, st *computed.Computed, images box.Images, fonts box.Fonts) (size, box.Intrinsic, bool) {
	if images == nil {
		return size{}, box.Intrinsic{}, false
	}
	if dom.BehaviourOf(e) == dom.ShowsPicture && dom.AutoSizes(e) {
		return size{defaultWidth, defaultHeight}, box.Intrinsic{Width: defaultWidth, Height: defaultHeight}, true
	}
	src, _ := dom.Picture(e)
	if !dom.AsksForPicture(e) {
		return size{}, box.Intrinsic{Ratio: attributeRatio(e)}, false
	}
	density := dom.Density(e)
	if shapes, has := images.(box.IntrinsicImages); has {
		if in, found := shapes.ImageIntrinsic(src); found {
			if dom.TagOf(e) == dom.Svg {
				in = svgAsks(e, st, fonts, in)
			}
			natural, shape := vectorPicture(in, density, st)
			return natural, shape, true
		}
	}
	if s, found := images.ImageSize(src); found {
		if asStored(images, src, st) {
			s.X, s.Y = s.Y, s.X
		}
		natural := size{s.X / density, s.Y / density}
		return viewBoxed(natural, st), box.Intrinsic{}, false
	}
	shape := box.Intrinsic{Ratio: attributeRatio(e)}
	if shape.Ratio == 0 {
		shape.Ratio = noRatio
	}
	if isLoading(images, src) {
		return size{}, shape, false
	}
	alt, hasAlt := dom.Alternative(e)
	switch {
	case !hasAlt:
		return size{brokenIcon, brokenIcon}, shape, false
	case alt != "":
		m := fonts.Metrics(st.Font)
		w := brokenIcon + fonts.Advance(st.Font, alt) + st.Spacing(alt)
		return size{w, max(brokenIcon, m.Ascent+m.Descent+m.LineGap)}, shape, false
	}
	return size{}, shape, false
}

// vectorPicture is what a picture drawn from shapes, asking for in at
// density, gives its box: what it asks for, cut by st's view box only
// where it has a natural size of its own.
func vectorPicture(in box.Intrinsic, density float32, st *computed.Computed) (size, box.Intrinsic) {
	in.Width /= density
	in.Height /= density
	if fillsRoom(in) {
		return size{}, in
	}
	s := in.Natural(geom.V2(defaultWidth, defaultHeight))
	if in.Width <= 0 || in.Height <= 0 {
		return size{s.X, s.Y}, in
	}
	whole := size{s.X, s.Y}
	natural := viewBoxed(whole, st)
	if natural == whole {
		return size{lengthOf(whole.w), lengthOf(whole.h)}, in
	}

	return natural, box.Sized(geom.V2(natural.w, natural.h))
}

// asStored reports a picture shown as its pixels are stored, st's
// image-orientation none, whose sides its EXIF orientation swapped when
// Images turned it upright.
func asStored(images box.Images, src string, st *computed.Computed) bool {
	oriented, ok := images.(box.OrientedImages)
	if !ok || st.ImageOrientation != computed.OrientNone {
		return false
	}

	return exif.Swaps(oriented.ImageOrientation(src))
}

// attributeRatio is the proportions the width and height attributes of an img give it
// while it has no picture, loading or broken, as Chrome's sheet gives them (aspect-ratio:
// auto w / h): 0 for an element of another kind, or but two numbers above 0.
func attributeRatio(e *dom.Node) float32 {
	if dom.TagOf(e) != dom.Img && !dom.ImageButton(e) {
		return 0
	}
	w, h := attrNumber(e, "width"), attrNumber(e, "height")
	if w <= 0 || h <= 0 {
		return 0
	}
	return w / h
}

// attrNumber is the number an attribute starts with, as HTML reads a dimension, -1 for
// none or a percentage.
func attrNumber(e *dom.Node, name string) float32 {
	v, _ := e.Attr(name)
	v = strings.TrimLeft(v, " \t\r\n\f")
	end := 0
	for end < len(v) && (v[end] >= '0' && v[end] <= '9' || v[end] == '.') {
		end++
	}
	f, err := strconv.ParseFloat(v[:end], 32)
	if err != nil || strings.HasPrefix(v[end:], "%") {
		return -1
	}
	return float32(f)
}

// Landed tells the kept layout that the pictures landed reports arrived or failed since it ran.
// An img of one whose layout read its picture's size or proportions is flagged to be
// laid out again, as a changed element is; any other keeps its box, its node taking the
// picture's size for the layouts to come. One that failed is laid out again, as what
// stands for a missing picture. A list item whose list-style-image landed is
// laid out again, its marker the picture.
func (r *Retained) Landed(landed func(url string) bool, images box.Images, fonts box.Fonts) {
	for e, n := range r.nodes {
		if n.st.ListItem && n.st.ListImage != "" && landed(n.st.ListImage) {
			relay(e)
			continue
		}
		if !n.replaced || !pictured(e) {
			continue
		}
		src, ok := dom.Picture(e)
		if !ok || !landed(src) {
			continue
		}
		n.box.Loading = false
		natural, shape, sized := pictureOf(e, n.st, images, fonts)
		natural, shape = turnPicture(natural, shape, n.box.Style.Mode)
		missing := !sized && isMissing(e, images)
		switch {
		case missing != n.missing:
			relay(e)
		case natural == n.natural && shape == n.shape && sized == n.sized:
		case n.intrinsic || n.fills() || sized && fillsRoom(shape):
			relay(e)
		default:
			n.natural, n.shape, n.sized = natural, shape, sized
		}
	}
}

// relay flags e to be laid out again: with the generated box it is in and the element
// that box is of, as css flags a change of generated content.
func relay(e *dom.Node) {
	dom.Data(e).Dirty |= dom.DirtyLayout
	p := dom.ParentOf(e)
	for ; p != nil && dom.Generated(e); e, p = p, dom.ParentOf(p) {
		dom.Data(p).Dirty |= dom.DirtyLayout
	}
	dom.MarkAbove(e)
}

// buildCanvas makes a canvas a replaced box of its width and height
// attributes, 300 by 150 where one isn't a number of 0 or more, as in HTML,
// cut by its object-view-box.
func buildCanvas(n *node, e *dom.Node) {
	n.replaced = true
	natural := size{attrSize(e, "width", defaultWidth), attrSize(e, "height", defaultHeight)}
	n.natural = viewBoxed(natural, n.st)
}

// viewBoxed is the natural size of a picture of natural size as st's
// object-view-box cuts it: the part it keeps, laid out and placed as the
// whole picture; the picture's own size under none, or a box of no area.
func viewBoxed(natural size, st *computed.Computed) size {
	kept, ok := st.ObjectViewBox.In(geom.V2(natural.w, natural.h))
	if !ok {
		return natural
	}

	return size{kept.W, kept.H}
}

// buildFrame makes an iframe a replaced box of 300 by 150 whose sides
// don't hold each other: its width and height attributes are hints css
// reads, as Chrome's. With an aspect-ratio and no natural size of its
// own it fills its line, as a picture of proportions alone.
func buildFrame(n *node) {
	n.replaced, n.sized = true, true
	if r := aspectRatio(n.st); some(r) {
		n.natural, n.shape = size{}, box.Intrinsic{Ratio: r}
		return
	}
	n.natural = size{defaultWidth, defaultHeight}
	n.shape = box.Intrinsic{Width: defaultWidth, Height: defaultHeight}
}

func attrSize(e *dom.Node, name string, or float32) float32 {
	s, _ := e.Attr(name)
	if v, err := strconv.ParseFloat(s, 32); err == nil && v >= 0 {
		return float32(v)
	}
	return or
}

// naturalRatio is a replaced box's width over height, none without a picture.
func (n *node) naturalRatio() float32 {
	if n.sized {
		if n.shape.Ratio > 0 {
			return n.shape.Ratio
		}
		return none
	}
	switch {
	case n.replaced && n.shape.Ratio > 0:
		// an img's attributes, while it has no picture
		return n.shape.Ratio
	case n.shape.Ratio == noRatio:
		return none
	}
	if !n.replaced || n.natural.w <= 0 || n.natural.h <= 0 {
		return none
	}
	return n.natural.w / n.natural.h
}

// styledRatio is the aspect-ratio n's style gives it.
func (n *node) styledRatio() float32 { return ratioOf(n, n.st) }

// ratioOf is the aspect-ratio st gives the box of n, which may be none:
// none for a replaced box under aspect-ratio: auto with a ratio, which
// keeps the proportions of its picture.
func ratioOf(n *node, st *computed.Computed) float32 {
	if n != nil && st.AspectRatio.Auto && n.replaced {
		return none
	}
	return aspectRatio(st)
}

// fills reports an img whose picture has proportions and asks for no
// size: it is as wide as the room it is given, as Chrome lays it out,
// and adds nothing to its block's own width.
func (n *node) fills() bool { return n.sized && fillsRoom(n.shape) }

// isSvg reports an svg element, which Chrome lets get narrower than its picture in a row that is
// too short, unlike an img.
func (n *node) isSvg() bool { return n.box.Node != nil && dom.TagOf(n.box.Node) == dom.Svg }

// framed reports a replaced box of no natural size whose proportions are its
// aspect-ratio's: they hold between the boxes box-sizing names.
func (n *node) framed() bool { return n.fills() && n.styledRatio() == n.shape.Ratio }

// fillsRoom reports a picture that has proportions and asks for no size.
func fillsRoom(in box.Intrinsic) bool { return in.Ratio > 0 && in.Width <= 0 && in.Height <= 0 }

// naturalIn is the natural size of a replaced node in the room avail: a picture that
// fills takes it.
func (n *node) naturalIn(avail space, pb size) size {
	if n.fills() {
		return n.filled(avail, pb)
	}
	return n.natural
}

// filled is the natural size of an img that fills, in avail less its
// padding and border: with a percentage width it counts as of the default width where its
// box is at its widest, as Chrome's. A ratio the box's aspect-ratio gives holds between the
// boxes box-sizing names.
func (n *node) filled(avail space, pb size) size {
	if avail.kind == maxContent && hasPercent(n.st.Size.Width) {
		return size{defaultWidth, defaultWidth / n.shape.Ratio}
	}
	if avail.kind != definite {
		return size{}
	}
	w := max(avail.v-pb.w, 0)
	if n.framed() && !contentBox(n.st) {
		return size{w, max(avail.v/n.shape.Ratio-pb.h, 0)}
	}
	return size{w, w / n.shape.Ratio}
}

// preferredIn is the size a replaced node of style st takes in the room avail with
// neither side set, padding and border pb included: its natural size, its block size
// through its aspect-ratio where one is set, as Chrome's.
func (n *node) preferredIn(avail space, pb size, st *computed.Computed) size {
	s := n.naturalIn(avail, pb)
	r := n.styledRatio()
	if !some(r) || s.w <= 0 || n.framed() {
		return s.add(pb)
	}
	if contentBox(st) {
		return size{s.w + pb.w, s.w/r + pb.h}
	}
	return size{s.w + pb.w, (s.w + pb.w) / r}
}

// replacedSize is a replaced box's size with neither side set: its natural size, scaled
// through its ratio to meet the min and max sizes.
func replacedSize(natural size, ratio float32, minSize, maxSize size) size {
	w, h := natural.w, natural.h
	if some(ratio) {
		if some(maxSize.w) && w > maxSize.w {
			w, h = maxSize.w, maxSize.w/ratio
		}
		if some(maxSize.h) && h > maxSize.h {
			w, h = maxSize.h*ratio, maxSize.h
		}
		if some(minSize.w) && w < minSize.w {
			w, h = minSize.w, minSize.w/ratio
		}
		if some(minSize.h) && h < minSize.h {
			w, h = minSize.h*ratio, minSize.h
		}
	}
	return size{w, h}
}

// replacedCalcHeight is the height a calc-size() of a keyword gives a replaced box,
// padding and border pb included: its calculation worked on the natural height, or on the
// one its own width gives it through its proportions, none for no width.
func (n *node) replacedCalcHeight(width float32, pb, adj size, parent float32) float32 {
	set := size{width, none}.mSub(pb)
	content := measureReplaced(n, set, maxContentSpace)

	return sizedLength(n.st.Size.Height, content.h+pb.h, adj.h, parent)
}

// measureReplaced is a replaced box's content size: its natural size, or the side it is
// given and the other through its aspect-ratio, else its natural ratio. A picture that
// fills is as wide as room.
func measureReplaced(n *node, known size, room space) size {
	s := n.natural
	if n.fills() {
		s = n.filled(room, size{})
	}
	r := n.styledRatio()
	if !some(r) {
		r = n.naturalRatio()
	}
	if some(r) {
		switch {
		case some(known.w) && !some(known.h):
			s = size{known.w, known.w / r}
		case some(known.h) && !some(known.w):
			s = size{known.h * r, known.h}
		}
	}
	return known.or(s)
}
