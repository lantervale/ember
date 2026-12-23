package counterstyles

import (
	"strings"
	"sync"

	"github.com/lantervale/ember/ui/internal/computed"
)

// AnonymousPrefix begins the name of every style kept by KeepAnonymous, and of
// no other.
const AnonymousPrefix = "symbols("

// anonymousStyles are the styles no rule defines, by name.
//
//nolint:gochecknoglobals // shared by every Document: a style is its name
var anonymousStyles sync.Map

// KeepAnonymous makes every Set know style by its name, which says all of it.
func KeepAnonymous(style *computed.CounterStyle) {
	anonymousStyles.LoadOrStore(style.Name, style)
}

func anonymous(name string) *computed.CounterStyle {
	if !strings.HasPrefix(name, AnonymousPrefix) {
		return nil
	}
	kept, _ := anonymousStyles.Load(name)
	style, _ := kept.(*computed.CounterStyle)

	return style
}
