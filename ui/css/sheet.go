package css

import (
	"sync"

	"github.com/lantervale/ember/ui/internal/conditions"
	"github.com/lantervale/ember/ui/internal/rules"
)

// Sheet is a parsed stylesheet. Name is the file it came from.
type Sheet struct {
	Name          string
	Rules         []Rule
	Keyframes     []Keyframes
	CounterStyles []CounterStyle
	PositionTries []PositionTry
	faces         []fontFaceRule
	palettes      []FontPaletteValues
	once          sync.Once
	index         *index
	// media are its @media rules' queries, in the order they open.
	media []*conditions.List
	// layers are the full names of its cascade layers (theme.dark), in
	// the order they are first named; one without a name begins with
	// anonymous.
	layers []string
	// browser is whether it was read as a browser reads it (Browser), and
	// from the address it came from (From).
	browser bool
	from    string
	origin  *rules.Origin
	// properties are its @property rules, and functions its @function
	// rules, in order.
	properties []*registration
	functions  []*customFunction
	// written is what it keeps of its text, to write it back: nothing of
	// it styles an element.
	written sheetText
}

// anonymous begins the name a layer without one goes by.
const anonymous = "\x00"

// Browser reports whether the sheet was read as a browser reads it.
func (s *Sheet) Browser() bool { return s.browser }

// From is the address the sheet came from, "" when it was given none.
func (s *Sheet) From() string { return s.from }

// URL is the picture a url(ref) of the sheet names, as the Document's
// images are named: ref itself when it has a scheme, from the sheet's
// address when it has one (From), beside the sheet's file otherwise.
func (s *Sheet) URL(ref string) string { return s.origin.Resolve(ref) }

// Rule is a style rule: its selectors and its declarations.
type Rule struct {
	Selectors []Selector
	Decls     []Declaration
	Pos       Pos
	// media are the @media rules it stands in, the outermost first, as
	// places in its sheet's list: it applies while they all hold.
	media []int
	// containers are the @container rules it stands in, the outermost
	// first: it applies to an element while they all hold for it.
	containers []*conditions.ContainerRule
	// layer is the @layer it stands in, as a place from 1 in its sheet's
	// list; 0 in none.
	layer int
	// in is the sheet an @import brought it from, nil for its sheet's
	// own.
	in *Sheet
	// starting is set in an @starting-style rule: it applies only to the
	// style a transition starts from where an element had none.
	starting bool
	// scoped is the innermost @scope rule it stands in: it applies to an
	// element in the scope of one of that rule's roots.
	scoped *scopeRule
	// nest is, from 1, the place in its sheet's nests of the outermost
	// rule holding others it was read from, 0 for none.
	nest int
}

// Keyframes is an @keyframes rule: what the animations naming it run
// through, a keyframe for each offset its selectors give, in the order
// written.
type Keyframes struct {
	Name   string
	Frames []Keyframe
	Pos    Pos
	// media are the @media rules it stands in, as a Rule's, and written
	// its name as written.
	media   []int
	written string
}

// Keyframe is the declarations of one offset of an @keyframes rule, from
// 0 to 1, with the animation-timing-function of the interval it begins
// among them.
type Keyframe struct {
	At    float32
	Decls []Declaration
}
