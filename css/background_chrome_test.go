//go:build chrome

package css_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// ownListsSince is the first Chrome whose getComputedStyle writes each
// background longhand as long as its own list, not repeated or cut to the
// pictures', as CSS Values 4 has it.
const ownListsSince = 159

// layersCSS writes each longhand of s's background as getComputedStyle
// does: as long as the pictures' list, or as long as its own where own.
func layersCSS(s *computed.Computed, own bool) [8]string {
	lengths := [8]int{len(s.BackgroundImages), len(s.BackgroundPositionsX), len(s.BackgroundPositionsY),
		len(s.BackgroundSizes), len(s.BackgroundRepeats), len(s.BackgroundAttachments), len(s.BackgroundOrigins),
		len(s.BackgroundClips)}
	for k := range lengths {
		lengths[k] = max(lengths[k], 1)
		if !own {
			lengths[k] = s.BackgroundLayers()
		}
	}
	var parts [8][]string
	for i := range slices.Max(lengths[:]) {
		l := s.BackgroundLayer(i)
		attach := [...]string{"scroll", "fixed", "local"}[l.Attachment]
		origin := [...]string{"padding-box", "border-box", "padding-box", "content-box"}[l.Origin]
		clip := [...]string{"border-box", "border-box", "padding-box", "content-box"}[l.Clip]
		for k, v := range []string{image(l.Image.Source), positionCSS(l.Position.X, l.Position.FromRight),
			positionCSS(l.Position.Y, l.Position.FromBottom), sizeCSS(l.Size), repeatCSS(l.Repeat), attach, origin,
			clip} {
			if i < lengths[k] {
				parts[k] = append(parts[k], v)
			}
		}
	}
	var out [8]string
	for k := range parts {
		out[k] = strings.Join(parts[k], ", ")
	}
	return out
}

func TestBackgroundLayersComputeAsInChrome(t *testing.T) {
	fsys := fstest.MapFS{"l.css": {Data: []byte(`
div { width: 20px; height: 20px; }
.short { background: url(img/a.png) no-repeat center / 10px, url(img/b.png) fixed,
  url(img/c.png) space round content-box padding-box #f00; }
.lists { background-image: url(img/a.png), url(img/b.png), url(img/c.png);
  background-position: 1px 2px, right 3px bottom; background-repeat: space;
  background-clip: padding-box, content-box, border-box, padding-box; background-size: cover, 4px 50%; }
.none { background-image: none, url(img/b.png); background-attachment: local, fixed, scroll; }
.repeats { background-image: url(img/a.png), url(img/b.png), url(img/c.png);
  background-repeat: repeat no-repeat, round space, space space; }
.over { background: url(img/a.png) round; background-origin: border-box, content-box; }
.lone { background-repeat: no-repeat, repeat-y; }
`)}}
	d := usual.Document(css.Stylesheet(fsys, "l.css"))
	for _, class := range []string{"short", "lists", "none", "repeats", "over", "lone"} {
		d.Body().Append(html.Div(ui.Class(class)))
	}
	raw, err := uichrome.Eval(d, geom.V2(800, 600), `return Array.from(document.body.querySelectorAll("div")).map(e => {
		const s = getComputedStyle(e);
		return [s.backgroundImage, s.backgroundPositionX, s.backgroundPositionY, s.backgroundSize, s.backgroundRepeat,
			s.backgroundAttachment, s.backgroundOrigin, s.backgroundClip, s.backgroundColor];
	});`)
	if err != nil {
		t.Fatal(err)
	}
	var want [][9]string
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	version, err := uichrome.Version()
	if err != nil {
		t.Fatal(err)
	}
	own := version >= ownListsSince

	d.Layout(geom.V2(800, 600))
	for i, n := range d.Body().Children() {
		s := dom.Data(n).Style
		layers := layersCSS(s, own)
		ours := append(layers[:], rgb(s.Background))
		for k := range ours {
			if !same("", ours[k], want[i][k]) {
				t.Errorf("div %d, value %d: ember %q, Chrome %q", i, k, ours[k], want[i][k])
			}
		}
	}
}
