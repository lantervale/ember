package cascade

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/selectors"
)

// generate keeps n's ::before and ::after nodes and its ::marker style as
// its style and the sheets ask: a node while the pseudo-element's content
// makes a box, the same one from restyle to restyle, with its own
// ::marker's style where it is a list item.
func (r *restyler) generate(n *dom.Node, data *dom.Pipeline, rem float32) {
	r.inCache, r.stored = false, nil
	r.backdrop(n, data, rem)
	if !r.before && !r.after && !r.marker && data.Before == nil && data.After == nil && data.Marker() == nil &&
		!data.HasMarkerText() {
		return
	}
	baseSelect := dom.TagOf(n) == dom.Select && data.Style.Appearance == computed.AppearanceBaseSelect
	shows := data.Style.Display != computed.DisplayNone && (generates(n) || baseSelect)
	before := r.pseudoBox(r.before && shows, n, data.Style, rem, "before")
	data.Before = r.nodeOf(n, data, data.Before, dom.Before, before)
	r.restyleNode(data, data.Before, before)
	after := r.pseudoBox(r.after && shows, n, data.Style, rem, "after")
	data.After = r.nodeOf(n, data, data.After, dom.After, after)
	r.restyleNode(data, data.After, after)
	r.markerOf(n, data, data, rem, computed.WordMarker)
	if g := data.Before; g != nil {
		r.markerOf(n, dom.Data(g), data, rem, selectors.BeforeMarker)
	}
	if g := data.After; g != nil {
		r.markerOf(n, dom.Data(g), data, rem, selectors.AfterMarker)
	}
}

// generates reports whether the element n takes ::before and ::after
// boxes: not the ones Chrome gives none (img, br, text fields, select,
// canvas), nor those ui draws whole but a checkbox and a radio, which
// Chrome lays them out in as any block, and a range, a progress bar and
// a meter, which it lays them out among their own parts.
func generates(n *dom.Node) bool {
	switch dom.TagOf(n) {
	case dom.Input:
		typ, _ := n.Attr("type")
		t := strings.ToLower(strings.TrimSpace(typ))
		return t == "checkbox" || t == "radio" || t == rangeType
	case dom.Img, dom.Svg, dom.Br, dom.Textarea, dom.Select, dom.Canvas, dom.Iframe, dom.Col,
		dom.Colgroup, dom.Source, dom.TextTag:
		return false
	case dom.Unknown, dom.HTML, dom.Body, dom.Div, dom.Section, dom.Header, dom.Footer, dom.Nav, dom.Main, dom.Aside,
		dom.Article, dom.P, dom.H1, dom.H2, dom.H3, dom.H4, dom.Span, dom.Strong, dom.Em, dom.Code, dom.Label, dom.Button,
		dom.Option, dom.Optgroup, dom.Details, dom.Summary, dom.Dialog, dom.Th, dom.Td, dom.Hr, dom.Kbd, dom.Samp, dom.Pre,
		dom.Caption,
		dom.Ul, dom.Ol, dom.Li, dom.Dl, dom.Dt, dom.Dd, dom.H5, dom.H6, dom.Blockquote, dom.Figure, dom.Figcaption,
		dom.Form, dom.Address, dom.Hgroup, dom.Menu, dom.Search, dom.A, dom.B, dom.I, dom.U, dom.S, dom.Small,
		dom.Abbr, dom.Cite, dom.Mark, dom.Time, dom.Var, dom.Del, dom.Ins, dom.Dfn, dom.Bdi, dom.Bdo, dom.DataElement,
		dom.Ruby, dom.Rb, dom.Rt, dom.Rtc, dom.Rp,
		dom.Center, dom.Big, dom.Font, dom.Sub, dom.Sup, dom.Q, dom.Fieldset, dom.Legend,
		dom.Table, dom.Thead, dom.Tbody, dom.Tfoot, dom.Tr, dom.PictureElement, dom.Progress, dom.Meter:
	}
	return true
}

// backdrop keeps n's ::backdrop node while n is in the top layer and its
// backdrop shows: a box of its own under n, whatever n's display.
func (r *restyler) backdrop(n *dom.Node, data *dom.Pipeline, rem float32) {
	top := inTopLayer(n)
	if !top && data.Backdrop() == nil {
		return
	}
	var st *computed.Computed
	if top && data.Style.Display != computed.DisplayNone {
		st = r.backdropStyle(n, data.Style, rem)
	}
	data.SetBackdrop(r.nodeOf(n, data, data.Backdrop(), dom.Backdrop, st))
	r.restyleNode(data, data.Backdrop(), st)
}

// backdropStyle is the style of n's ::backdrop, nil when it is display:
// none. It inherits from n and is in the top layer, where a static or
// relative position computes to absolute, as CSS Positioned Layout says.
func (r *restyler) backdropStyle(n *dom.Node, parent *computed.Computed, rem float32) *computed.Computed {
	casc := r.pm.cascadeFor(r.pm.matchedFor(n, r.sheets, nil, computed.WordBackdrop), computed.WordBackdrop, parent)
	r.overKeyframe(&casc)
	c := r.blank(parent)
	x := r.takeCtx(ctx{c: c, parent: parent, em: parent.Font.Size, rem: rem, env: r.env, overlay: r.overlay,
		node: n, self: true, shown: r.customs})
	defer r.dropCtx()
	g := dom.Data(n).Backdrop()
	if g != nil && r.over != nil {
		x.over = r.over(g)
	}
	if g != nil {
		r.transitOf(x, g)
	}
	x.cascaded(casc, false)
	if c.Display == computed.DisplayNone {
		r.spare = c
		return nil
	}
	if r.browser && casc.longhands[properties.Index["box-sizing"]] == nil {
		c.BoxSizing = computed.ContentBox
	}
	switch c.Position {
	case computed.Static, computed.Relative, computed.Sticky:
		c.Position = computed.Absolute
	case computed.Absolute, computed.FixedPosition:
	}
	c.Display = computed.Block
	c.Content = computed.Content{}
	c.Overlay = computed.WordAuto
	return c
}

// inTopLayer reports whether n is in the top layer: a modal dialog or an
// open popover.
func inTopLayer(n *dom.Node) bool { return overlayOf(n) == computed.WordAuto }

// generated is the style of n's ::before or ::after, nil when its
// content makes no box.
// pseudoBox is the style of n's pseudo-element name when it generates a
// box (generated), nil otherwise; whether the cache holds that style
// (inCache, stored) is the pseudo-element's until keep reads it.
func (r *restyler) pseudoBox(on bool, n *dom.Node, parent *computed.Computed, rem float32,
	name string) *computed.Computed {
	r.inCache, r.stored = false, nil
	if !on || !r.may(n, name) {
		return nil
	}
	return r.generated(n, parent, rem, name)
}

func (r *restyler) generated(n *dom.Node, parent *computed.Computed, rem float32, name string) *computed.Computed {
	casc := r.pm.cascadeFor(r.pm.matchedFor(n, r.sheets, nil, name), name, parent)
	if casc.longhands[properties.Index["content"]] == nil {
		return nil
	}
	r.overKeyframe(&casc)
	c := r.blank(parent)
	x := r.takeCtx(ctx{c: c, parent: parent, em: parent.Font.Size, rem: rem, env: r.env, overlay: r.overlay,
		node: n, self: true, shown: r.customs})
	defer r.dropCtx()
	g := dom.Data(n).Before
	if name == "after" {
		g = dom.Data(n).After
	}
	if g != nil && r.over != nil {
		x.over = r.over(g)
	}
	if g != nil {
		r.transitOf(x, g)
	}
	if s, ok := r.cachedPseudo(x, n, casc, name); ok {
		r.spare = c
		return s
	}
	x.cascaded(casc, false)
	c.Reads = x.readNames()
	if r.browser && casc.longhands[properties.Index["box-sizing"]] == nil {
		// The browser sheet's * rule, which sizes elements by their content,
		// matches no pseudo-element: CSS's initial value does it here.
		c.BoxSizing = computed.ContentBox
	}
	if c.Content.Kind != computed.ContentItems || c.Display == computed.DisplayNone {
		r.spare = c
		return nil
	}
	if c.Display == computed.Contents {
		// A pseudo-element has no children for its box to stand for.
		c.Display = computed.Inline
	}
	r.remember(x, casc, c)
	return c
}

// nodeOf is the node of the pseudo-element p of n, whose data is data: kept, or a new one
// where it had none, and nil once st, its style, is.
func (r *restyler) nodeOf(
	n *dom.Node,
	data *dom.Pipeline,
	kept *dom.Node,
	p dom.Pseudo,
	st *computed.Computed,
) *dom.Node {
	if (kept == nil) == (st == nil) {
		return kept
	}

	data.Dirty |= dom.DirtyLayout
	if st == nil {
		r.recount = r.recount || numbersAsBox(dom.Data(kept).Style)

		return nil
	}

	return dom.NewGenerated(n, p)
}

// restyleNode gives g, the node of a pseudo-element of the element whose data is data, the
// style st; both are nil where the element has none.
func (r *restyler) restyleNode(data *dom.Pipeline, g *dom.Node, st *computed.Computed) {
	if g == nil {
		return
	}

	gd := dom.Data(g)
	old := gd.Style
	changed := old == nil || !old.Equal(st)
	if changed {
		gd.Style = st
		if r.changed != nil {
			r.changed(g, old, st)
		} else {
			setShown(g, st)
		}
		if old == nil || r.layoutChanged(old, st) {
			gd.Dirty |= dom.DirtyLayout
			data.Dirty |= dom.DirtyLayout
		}
		r.recount = r.recount || old != nil && numbersAsBox(old)
	} else {
		switch {
		case r.stored != nil:
			r.stored.style, r.spare = old, st
		case !r.inCache:
			r.spare = st
		}
		st = old
	}
	if len(st.CounterReset)+len(st.CounterIncrement)+len(st.CounterSet) > 0 || st.Content.Dynamic() ||
		st.ListItem && (st.ListStyle == computed.ListCounter || st.ListStyle == computed.ListString) {
		r.counts = true
		r.recount = r.recount || changed
		return
	}
	if r.fill(g, st, nil) {
		data.Dirty |= dom.DirtyLayout
	}
}

// markerOf keeps the style and the text of the ::marker of a list item,
// whose pipeline is data: n's own, or its ::before's or its ::after's,
// whose ::marker name is then before::marker or after::marker. origin is
// n's pipeline, flagged for layout with the item's when they change.
func (r *restyler) markerOf(n *dom.Node, data, origin *dom.Pipeline, rem float32, name string) {
	var st, made *computed.Computed
	if (r.marker || name != computed.WordMarker) && data.Style.ListItem && r.may(n, name) {
		x := r.takeCtx(ctx{c: data.Style, em: data.Style.Font.Size, rem: rem, env: r.env, sized: true, lined: true})
		into := r.take()
		st, _ = x.pseudo(r.pm, n, r.sheets, name, into)
		r.dropCtx()
		made = into
	}
	if name == computed.WordMarker {
		st = r.markerTransit(n, data, st)
	}
	if was := data.Marker(); !was.Equal(st) {
		data.SetMarker(st)
		if was == nil || st == nil || r.layoutChanged(was, st) {
			data.Dirty |= dom.DirtyLayout
			origin.Dirty |= dom.DirtyLayout
			r.recount = true
		}
	} else {
		st = data.Marker()
	}
	if made != nil && made != st && (data.MarkerNode() == nil || dom.Data(data.MarkerNode()).Style != made) {
		// Not kept, the one kept being equal: nothing holds it.
		r.spare = made
	}
	text, has := "", false
	switch {
	case st != nil && st.Content.Kind != computed.ContentNormal:
		if st.Content.Dynamic() {
			r.counts = true
			return
		}
		text, has = contentText(st.Content, nil), true
	case data.Style.ListItem && (data.Style.ListStyle == computed.ListCounter ||
		data.Style.ListStyle == computed.ListString):
		// the marker string, which counting works out
		r.counts = true
		return
	}
	if data.MarkerText() != text || data.HasMarkerText() != has {
		data.SetMarkerText(text)
		data.SetHasMarkerText(has)
		data.Dirty |= dom.DirtyLayout
		origin.Dirty |= dom.DirtyLayout
	}
}

// markerTransit keeps the node standing for n's ::marker while st, its
// style, is set, runs its transitions on it, and returns st with what
// those on Style set on it; those on what paint reads show in the node's
// Shown.
func (r *restyler) markerTransit(n *dom.Node, data *dom.Pipeline, st *computed.Computed) *computed.Computed {
	if st == nil {
		data.SetMarkerNode(nil)
		return nil
	}
	g := data.MarkerNode()
	if g == nil {
		g = dom.NewGenerated(n, dom.Marker)
		data.SetMarkerNode(g)
	}
	gd := dom.Data(g)
	old := gd.Style
	if r.transit != nil && old != nil && (r.transits(g) || anyTransition(st.Transitions)) {
		if over := r.transit(g, st); len(over) > 0 {
			c := st.Clone()
			for _, o := range over {
				o.apply(c)
			}
			held(c, over)
			st = c
		}
	}
	if old.Equal(st) {
		return old
	}
	gd.Style = st
	if r.changed != nil {
		r.changed(g, old, st)
	} else {
		gd.Shown = st
	}
	return st
}

// contentText is the text of content, its pictures left out; counting
// gives the counters and quotes theirs, and may be nil for content
// without any.
func contentText(c computed.Content, counting func(computed.ContentItem) string) string {
	var b strings.Builder
	for _, it := range c.Items {
		switch it.Kind {
		case computed.ContentString:
			b.WriteString(it.Text)
		case computed.ContentImage:
		case computed.ContentCounter, computed.ContentCounters, computed.ContentOpenQuote, computed.ContentCloseQuote,
			computed.ContentNoOpenQuote, computed.ContentNoCloseQuote:
			if counting != nil {
				b.WriteString(counting(it))
			}
		}
	}
	return b.String()
}

// fill gives the generated node g the children its content st.Content
// asks for, a text node for each run of text and an img for each
// picture, and reports whether they changed.
func (r *restyler) fill(g *dom.Node, st *computed.Computed, counting func(computed.ContentItem) string) bool {
	type part struct {
		text    string
		image   bool
		density float32
	}
	var parts []part
	for _, it := range st.Content.Items {
		switch it.Kind {
		case computed.ContentImage:
			parts = append(parts, part{text: it.Text, image: true, density: it.Scale()})
			continue
		case computed.ContentString:
		case computed.ContentCounter, computed.ContentCounters, computed.ContentOpenQuote, computed.ContentCloseQuote,
			computed.ContentNoOpenQuote, computed.ContentNoCloseQuote:
			it.Text = counting(it)
		}
		if n := len(parts); n > 0 && !parts[n-1].image {
			parts[n-1].text += it.Text
		} else {
			parts = append(parts, part{text: it.Text})
		}
	}
	same := dom.ChildCount(g) == len(parts)
	for k, i := dom.FirstChild(g), 0; same && k != nil; k, i = dom.NextSibling(k), i+1 {
		src, _ := k.Attr("src")
		same = k.IsText() != parts[i].image && (k.IsText() && k.Text() == parts[i].text ||
			!k.IsText() && src == parts[i].text && dom.Density(k) == parts[i].density)
	}
	gd := dom.Data(g)
	if same {
		for k := range dom.ChildrenOf(g) {
			if k.IsText() {
				dom.Data(k).Style, dom.Data(k).Shown = st, gd.Shown
			}
		}
		return false
	}
	kids := make([]*dom.Node, len(parts))
	for i, p := range parts {
		if !p.image {
			kids[i] = dom.NewText(p.text)
			kd := dom.Data(kids[i])
			kd.Style, kd.Shown, kd.Dirty = st, gd.Shown, 0
			continue
		}
		kids[i] = dom.NewElement(dom.Img)
		kids[i].SetAttr("src", p.text)
		if p.density != 1 {
			dom.Choose(kids[i], p.text, p.density, nil)
		}
	}
	dom.SetGenerated(g, kids)
	for _, k := range kids {
		if !k.IsText() {
			// A content picture is an anonymous box: only the user agent's
			// rules style it.
			kd := dom.Data(k)
			kd.Style = r.anonymous(k, st)
			kd.Shown, kd.Dirty, kd.Changed = kd.Style, 0, nil
		}
	}
	gd.Dirty |= dom.DirtyLayout
	return true
}

// anonymous is the style of a box no author rule reaches, under parent.
func (r *restyler) anonymous(n *dom.Node, parent *computed.Computed) *computed.Computed {
	c := computed.Starting(initial, parent)
	x := &ctx{c: c, parent: parent, em: parent.Font.Size, rem: parent.Font.Size, env: r.env, node: n}
	x.cascaded(r.pm.cascade(r.pm.matched(n, r.sheets[:r.pm.defaults], nil), parent), false)
	return c
}
