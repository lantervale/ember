package values

import "github.com/lantervale/ember/internal/computed"

// ListStyleType is list-style-type as declared, which is as it is computed: the
// marker's kind, and the string or the counter style's name beside it.
type ListStyleType struct {
	Style computed.ListStyle
	Name  string
}
