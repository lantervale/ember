package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

func TestAPageOnAPhoneHasNoMouseFromItsFirstFrame(t *testing.T) {
	win := platform.NewWindow(platform.Size(400, 800))
	inputfeed.Of(win.Input()).SetTouchOnly()
	doc := usual.Document(css.CSS(`
		#page {
			height: 10px;
		}

		@media (pointer: coarse) and (hover: none) and (any-hover: none) {
			#page {
				height: 44px;
			}
		}
	`))
	page := html.Div(ui.ID("page"))
	doc.Body().Append(page)
	win.Add(doc)

	ember.New().AddEntities(win).RunFrames(1)

	assert.True(t, doc.TouchOnly())
	assert.InDelta(t, 44, doc.BorderBox(page).H, 0.01)
}
