// Package shadowroom is how many points the meshes of blurred shadows may have that ui/paint
// keeps, which a program sets through ui.
package shadowroom

import "sync/atomic"

// Default is the limit until Set says otherwise.
const Default = 1 << 20

//nolint:gochecknoglobals // one cache for the process, which every paint shares
var (
	limit atomic.Int64
	// Cut has the cache let go of what is over the limit, and Held is how many points it has
	// now: the cache's, which ui/paint sets as it starts.
	Cut  func()
	Held func() int
)

//nolint:gochecknoinits // the limit before any is set
func init() { limit.Store(Default) }

// Limit is the limit now.
func Limit() int { return int(limit.Load()) }

// Set sets the limit, none below 0, and has what is over it let go of.
func Set(points int) {
	limit.Store(int64(max(points, 0)))
	Cut()
}
