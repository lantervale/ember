package values

import "github.com/lantervale/ember/ui/internal/computed"

// BorderStyle is a border-*-style as declared: the style, and whether its
// word was hidden, which draws as none but wins where a table collapses
// its borders.
type BorderStyle struct {
	Style  computed.BorderStyle
	Hidden bool
}
