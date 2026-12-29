package ui

import (
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/net/idna"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/pattern"
)

// fieldUse is what the player did to a field: edited is set once they
// typed in it since the program last set its value, which minlength and
// maxlength wait for, and changed once they changed it or submitted its
// form (:user-valid). set is the program's SetValue, until the player
// types: an email's domain is then read as it is, not in punycode.
type fieldUse uint8

const (
	edited fieldUse = 1 << iota
	changed
	set
)

// formStates are the states validate keeps, all of them ui's own.
const formStates = dom.Indeterminate | dom.PlaceholderShown | dom.Default | dom.Valid | dom.Invalid | dom.UserValid |
	dom.UserInvalid | dom.InRange | dom.OutOfRange

// radioSet is what validate gathers of a named radio group: whether one
// of it is checked, and one required.
type radioSet struct{ checked, required bool }

// radioKey names a radio group: its radios' form owner and name.
type radioKey struct {
	form *Node
	name string
}

// radioKeyOf is the group of the named radio n.
func radioKeyOf(n *Node) radioKey {
	name, _ := n.Attr("name")
	return radioKey{formOwner(n), name}
}

// validity is what validate keeps from one frame to the next.
type validity struct {
	// forms are the forms and fieldsets the last walk of the tree found,
	// in tree order.
	forms []*Node
	// patterns are the pattern attributes compiled, nil for one
	// JavaScript refuses or package pattern does not read, which then
	// constrains nothing.
	patterns map[string]*pattern.Regexp
	groups   map[radioKey]radioSet
	invalid  map[*Node]bool
	defaults map[*Node]bool
}

// use notes that did was done to the field n, which undid what undone says.
func use(n *Node, did, undone fieldUse) {
	data := dom.Data(n)
	data.SetUses(data.Uses()&^uint8(undone) | uint8(did))
}

func usesOf(n *Node) fieldUse { return fieldUse(dom.Data(n).Uses()) }

// validate gives the controls, forms and fieldsets the states of their
// values: :valid and :invalid by constraint validation as Chrome runs it,
// :in-range, :placeholder-shown, :indeterminate, :default, and a
// fieldset's :disabled.
func (d *Document) validate() {
	if d.groups == nil {
		d.groups, d.invalid, d.defaults = map[radioKey]radioSet{}, map[*Node]bool{}, map[*Node]bool{}
	}
	clear(d.groups)
	clear(d.invalid)
	clear(d.defaults)
	for _, n := range d.controls {
		if r, ok := dom.Data(n).Control().(*control.Radio); ok {
			if has(n, "name") {
				k := radioKeyOf(n)
				g := d.groups[k]
				g.checked, g.required = g.checked || r.Checked, g.required || has(n, "required")
				d.groups[k] = g
			}
		}
	}
	for _, n := range d.controls {
		s := d.fieldStates(n, dom.Data(n).Control(), d.groupOf)
		if s&dom.Invalid != 0 {
			for p := dom.ParentOf(n); p != nil; p = dom.ParentOf(p) {
				d.invalid[p] = dom.TagOf(p) != dom.Form || d.invalid[p]
			}
			if f := formOwner(n); f != nil {
				d.invalid[f] = true
			}
		}
		if submits(n) {
			if f := formOwner(n); f != nil && !d.defaults[f] {
				d.defaults[f] = true
				s |= dom.Default
			}
		}
		dom.SetState(n, formStates&^s, false)
		dom.SetState(n, s, true)
	}
	for _, f := range d.forms {
		dom.SetState(f, dom.Valid, !d.invalid[f])
		dom.SetState(f, dom.Invalid, d.invalid[f])
		if dom.TagOf(f) == dom.Fieldset {
			dom.SetState(f, dom.Disabled, disabledField(f))
		}
	}
}

// groupOf is the group of the named radio n as validate gathered it.
func (d *Document) groupOf(n *Node) radioSet { return d.groups[radioKeyOf(n)] }

// groupNow is the group of the named radio n as it stands, read from the
// tree.
func (d *Document) groupNow(n *Node) radioSet {
	var g radioSet
	k := radioKeyOf(n)
	dom.Walk(d.top(), func(c *Node) bool {
		if r, ok := d.machine(c).(*control.Radio); ok {
			if has(c, "name") && radioKeyOf(c) == k {
				g.checked, g.required = g.checked || r.Checked, g.required || has(c, "required")
			}
		}
		return !c.IsText()
	})
	return g
}

// fieldStates are the states the value of the control n, of machine m,
// gives it, but :default for a submit button; group reads a named radio
// group.
func (d *Document) fieldStates(n *Node, m any, group func(*Node) radioSet) dom.State {
	var s dom.State
	kind := inputType(n)
	switch m := m.(type) {
	case *control.Checkbox:
		if m.Indeterminate {
			s |= dom.Indeterminate
		}
		if has(n, "checked") {
			s |= dom.Default
		}
	case *control.Radio:
		checked := m.Checked
		if has(n, "name") {
			checked = group(n).checked
		}
		if !checked {
			s |= dom.Indeterminate
		}
		if has(n, "checked") {
			s |= dom.Default
		}
	}
	if t := textOf(m); t != nil && t.Blank() && placeholds(n, kind) && has(n, "placeholder") {
		s |= dom.PlaceholderShown
	}
	if !d.validates(n, kind) {
		return s
	}
	valid, invalid := dom.Valid, dom.Invalid
	if usesOf(n)&changed != 0 {
		valid, invalid = valid|dom.UserValid, invalid|dom.UserInvalid
	}
	if d.mismatch(n, m, kind, group) {
		s |= invalid
	} else {
		s |= valid
	}
	if num, ok := m.(*control.Number); ok {
		text := num.Value()
		v, err := strconv.ParseFloat(text, 64)
		switch {
		case err != nil || !validFloat(text):
			s |= dom.InRange
		case !math.IsNaN(num.Min) && v < num.Min || !math.IsNaN(num.Max) && v > num.Max:
			s |= dom.OutOfRange
		case !math.IsNaN(num.Min) || !math.IsNaN(num.Max):
			s |= dom.InRange
		}
	}
	if _, ok := m.(*control.Range); ok {
		s |= dom.InRange
	}
	return s
}

// validates reports whether constraint validation reads n: a field, or
// a submit button, neither disabled nor read-only.
func (d *Document) validates(n *Node, kind string) bool {
	reads := submits(n) || operated(n) && !presses(n)
	if dom.TagOf(n) == dom.Input {
		reads = kind != typeHidden && kind != typeReset && kind != typeButton
	}
	return reads && !disabledField(n) && !has(n, "readonly")
}

// mismatch reports whether the value of n, a field constraint validation
// reads, breaks one of its constraints.
func (d *Document) mismatch(n *Node, m any, kind string, group func(*Node) radioSet) bool {
	req := has(n, "required")
	switch m := m.(type) {
	case *control.Button, *control.Range:
		return false
	case *control.Checkbox:
		return req && !m.Checked
	case *control.Radio:
		if has(n, "name") {
			g := group(n)
			return g.required && !g.checked
		}
		return req && !m.Checked
	case *control.Select:
		return req && (m.Selected < 0 || !m.ListBox && m.Selected == 0 && placeholderOption(n))
	}
	t := textOf(m)
	if t == nil || t.Empty() {
		return req && t != nil
	}
	if kind == typeNumber {
		return d.numberMismatch(n, t.Value())
	}
	return d.textMismatch(n, t, kind)
}

// textMismatch reports whether t, the text of the field n holding some,
// is too short or too long since the player edited it, or breaks its
// type or its pattern.
func (d *Document) textMismatch(n *Node, t *control.Text, kind string) bool {
	if usesOf(n)&edited != 0 && (n.Behaviour() == dom.EditText || patterned(kind)) {
		size := 0
		for _, r := range t.Editor.Runes() {
			size += utf16.RuneLen(r)
		}
		lo, short := intAttr(n, "minlength")
		hi, long := intAttr(n, "maxlength")
		if short && size < lo || long && size > hi {
			return true
		}
	}
	p, pat := n.Attr("pattern")
	pat = pat && editsLine(n) && patterned(kind)
	if !pat && kind != typeEmail && kind != typeURL {
		return false
	}
	values := []string{t.Value()}
	if kind == typeEmail {
		values[0] = strings.TrimSpace(strings.NewReplacer("\n", "", "\r", "").Replace(values[0]))
		if has(n, "multiple") {
			values = strings.Split(values[0], ",")
			for i := range values {
				values[i] = strings.TrimSpace(values[i])
			}
		}
		if usesOf(n)&set == 0 {
			for i, v := range values {
				values[i] = asciiEmail(v)
			}
		}
	}
	re := d.pattern(p)
	for _, v := range values {
		if kind == typeEmail && !emailAddress.MatchString(v) || kind == typeURL && !validURL(v) ||
			pat && re != nil && !re.Match(v) {
			return true
		}
	}
	return false
}

// numberMismatch reports whether v, a number input's value, is no
// number, or out of its min and max, or off its steps.
func (d *Document) numberMismatch(n *Node, v string) bool {
	if !validFloat(v) {
		return true
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return true
	}
	lo, hasLo := floatAttr(n, "min")
	hi, hasHi := floatAttr(n, "max")
	if hasLo && f < lo || hasHi && f > hi {
		return true
	}
	step := stepOf(n)
	if step == 0 {
		return false
	}
	base := lo
	if !hasLo {
		base, _ = floatAttr(n, "value")
	}
	k := (f - base) / step
	return math.Abs(k-math.Round(k)) > 1e-9*max(1, math.Abs(k))
}

// pattern is the pattern attribute p compiled as JavaScript's v flag
// reads it, to match a whole value.
func (d *Document) pattern(p string) *pattern.Regexp {
	if re, ok := d.patterns[p]; ok {
		return re
	}
	if d.patterns == nil {
		d.patterns = map[string]*pattern.Regexp{}
	}
	re, err := pattern.Compile(p)
	if err != nil {
		re = nil
	}
	d.patterns[p] = re
	return re
}

// asciiEmail is the address v with its domain in punycode, as Chrome
// turns a typed address or a value attribute's: v as it is when it is
// all ASCII, has no @, or its domain is no name IDNA takes.
func asciiEmail(v string) string {
	at := strings.IndexByte(v, '@')
	if at < 0 || strings.IndexFunc(v, func(r rune) bool { return r >= utf8.RuneSelf }) < 0 {
		return v
	}
	host, err := chromeIDNA.ToASCII(v[at+1:])
	if err != nil {
		return v
	}
	return v[:at+1] + host
}

// Valid reports whether n meets its constraints, as the DOM's
// checkValidity: a field's value its required, pattern, min, max, step,
// minlength, maxlength and type; a form or a fieldset whether every
// control in it does. A disabled or read-only control, a button that
// submits nothing, and what is no control are valid.
func (d *Document) Valid(n *Node) bool {
	if dom.TagOf(n) == dom.Form || dom.TagOf(n) == dom.Fieldset {
		valid := true
		dom.Walk(n, func(c *Node) bool {
			valid = valid && (c == n || c.IsText() || d.Valid(c))
			return valid && !c.IsText()
		})
		return valid
	}
	m := d.machine(n)
	return m == nil || d.fieldStates(n, m, d.groupNow)&dom.Invalid == 0
}

// Indeterminate reports whether a checkbox shows neither checked nor
// unchecked (the DOM's indeterminate).
func (d *Document) Indeterminate(n *Node) bool {
	c, ok := d.machine(n).(*control.Checkbox)
	return ok && c.Indeterminate
}

// SetIndeterminate shows a checkbox neither checked nor unchecked, as a
// "select all" over a list partly selected, until it is clicked or
// checked; it keeps its checked state.
func (d *Document) SetIndeterminate(n *Node, on bool) {
	if c, ok := d.machine(n).(*control.Checkbox); ok {
		c.Indeterminate = on
		d.sync(n, c)
	}
}

// disabledField reports whether n is disabled: by its own disabled
// attribute, or a control in a disabled fieldset but in its first legend.
func disabledField(n *Node) bool {
	if has(n, "disabled") {
		return true
	}
	if !operated(n) && !slices.Contains(fieldsetted, dom.TagOf(n)) {
		return false
	}
	for c, p := n, dom.ParentOf(n); p != nil; c, p = p, dom.ParentOf(p) {
		if dom.TagOf(p) == dom.Fieldset && has(p, "disabled") && c != firstLegend(p) {
			return true
		}
	}
	return false
}

// fieldsetted are the elements a disabled fieldset disables, beside
// those operated by their behaviour.
//
//nolint:gochecknoglobals // lookup table
var fieldsetted = []dom.Tag{dom.Input, dom.Fieldset}

// firstLegend is the fieldset f's first legend child.
func firstLegend(f *Node) *Node {
	for c := range dom.ChildrenOf(f) {
		if dom.TagOf(c) == dom.Legend {
			return c
		}
	}
	return nil
}

// formOwner is the form n belongs to: the one the program gave it
// (dom.SetFormOf), the one its form attribute names, none when that is no
// form, else the nearest above it.
func formOwner(n *Node) *Node {
	if form := dom.FormGiven(n); form != nil {
		return form
	}
	if id, ok := n.Attr("form"); ok {
		root := n
		for dom.ParentOf(root) != nil {
			root = dom.ParentOf(root)
		}
		var owner *Node
		dom.Walk(root, func(c *Node) bool {
			if owner == nil && !c.IsText() && c.ID() == id {
				owner = c
			}
			return owner == nil
		})
		if owner != nil && dom.TagOf(owner) == dom.Form {
			return owner
		}
		return nil
	}
	return formOf(n)
}

// formOf is the form above n, the nearest.
func formOf(n *Node) *Node {
	for p := dom.ParentOf(n); p != nil; p = dom.ParentOf(p) {
		if dom.TagOf(p) == dom.Form {
			return p
		}
	}
	return nil
}

// submits reports whether n is a submit button: one that presses, of type
// submit, which a button is unless its type says otherwise.
func submits(n *Node) bool {
	if dom.TagOf(n) == dom.Input {
		t := inputType(n)
		return t == typeImage || t == typeSubmit && presses(n)
	}
	if !presses(n) {
		return false
	}

	t, _ := n.Attr("type")
	t = strings.ToLower(t)
	if dom.TagOf(n) == dom.Button {
		return t != typeButton && t != typeReset
	}

	return t == typeSubmit
}

// inputType is an input's type in lower case, text for one HTML does not
// know.
func inputType(n *Node) string {
	t, _ := n.Attr("type")
	if t = strings.ToLower(t); slices.Contains(inputTypes, t) {
		return t
	}
	return typeText
}

//nolint:gochecknoglobals // lookup table
var inputTypes = strings.Fields("button checkbox color date datetime-local email file hidden image month number " +
	"password radio range reset search submit tel text time url week")

// patterned reports whether an input of type kind takes pattern,
// minlength and maxlength.
func patterned(kind string) bool {
	switch kind {
	case typeText, typeSearch, typeURL, "tel", typeEmail, typePassword:
		return true
	}
	return false
}

// placeholds reports whether n shows a placeholder.
func placeholds(n *Node, kind string) bool {
	return n.Behaviour() == dom.EditText || editsLine(n) && (patterned(kind) || kind == typeNumber)
}

// placeholderOption reports whether the select n's first option is its
// placeholder, of no value and outside any optgroup, which a required
// select may not keep.
func placeholderOption(n *Node) bool {
	if has(n, "multiple") || number(n, "size", 1) > 1 {
		return false
	}
	opts := dom.Options(n)
	if len(opts) == 0 || dom.ParentOf(opts[0]) != n {
		return false
	}
	v, ok := opts[0].Attr("value")
	if !ok {
		v = strings.TrimSpace(opts[0].Text())
	}
	return v == ""
}

func floatAttr(n *Node, name string) (float64, bool) {
	s, ok := n.Attr(name)
	if !ok || !validFloat(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}

// intAttr is a non-negative integer attribute such as minlength.
func intAttr(n *Node, name string) (int, bool) {
	s, ok := n.Attr(name)
	if !ok {
		return 0, false
	}
	v, err := strconv.Atoi(strings.TrimSpace(s))
	return v, err == nil && v >= 0
}

// validFloat reports whether s is a number as HTML writes one.
func validFloat(s string) bool { return htmlFloat.MatchString(s) }

var (
	htmlFloat    = regexp.MustCompile(`^-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:[eE][-+]?[0-9]+)?$`)
	emailAddress = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?" +
		`(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)
)

// chromeIDNA turns a domain to ASCII as Chrome's ICU does: UTS 46
// nontransitional, with its bidi rule, without the joiners' context
// rules or STD3's letters, which the email grammar checks after.
//
//nolint:gochecknoglobals // a fixed profile
var chromeIDNA = idna.New(idna.MapForLookup(), idna.BidiRule(), idna.Transitional(false), idna.CheckJoiners(false),
	idna.StrictDomainName(false))

// validURL reports whether s is an absolute URL, as type=url asks.
func validURL(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Scheme == "" {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "ws", "wss", "ftp":
		return u.Host != ""
	}
	return true
}
