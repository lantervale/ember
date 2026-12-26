//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
)

const (
	kwContain = "contain"
)

//nolint:gochecknoglobals // lookup tables
var (
	snapAligns = map[string]computed.SnapAlign{kwNone: computed.SnapNone, kwStart: computed.SnapStart,
		kwEnd:    computed.SnapEnd,
		kwCenter: computed.SnapCenter}
	overscrolls = map[string]computed.Overscroll{kwAuto: computed.OverscrollAuto, kwContain: computed.OverscrollContain,
		kwNone: computed.OverscrollNone}
)
