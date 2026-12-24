package css

import (
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

// htmlText is the language of the CSS text HTML holds, as a Document asks
// for it (ui.StyleText): an img's sizes and a source's media, read as HTML
// reads them.
type htmlText struct{}

//nolint:gochecknoinits // the language plugs itself into ui once, as a picture format registers its own
func init() {
	ui.PlugStyleText(htmlText{})
}

func (htmlText) SlotWidth(sizes string, m conditions.Media, auto float32) float32 {
	return css.ParseSizes(sizes).Width(m, auto)
}

func (htmlText) MediaHolds(media string, m conditions.Media) bool {
	return css.ParseMediaQueries(media).Hold(m)
}
