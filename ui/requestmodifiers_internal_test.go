package ui

import (
	"encoding/base64"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
)

// requested notes each request with its modifiers, and answers with one picture.
type requested struct {
	mu      sync.Mutex
	asked   map[string][]RequestModifiers
	picture []byte
}

func (r *requested) fetch(url string, modifiers RequestModifiers) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.asked == nil {
		r.asked = map[string][]RequestModifiers{}
	}
	r.asked[url] = append(r.asked[url], modifiers)
	if r.picture == nil {
		return nil, errors.New("404 Not Found")
	}

	return r.picture, nil
}

// showing runs a window with a box of css until what it asks for is in.
func showing(r *requested, css string) *Document {
	d := usualDocument(FetchImages(r.fetch), sheetText(`#box { width: 40px; height: 40px; `+css+` }`))
	d.Body().Append(Div(ID("box")))
	win := platform.NewWindow(platform.Size(200, 100))
	win.Add(d)
	w := ember.New().AddEntities(win)
	for range 3 {
		w.RunFrames(1)
		d.fetching.Wait()
	}

	return d
}

func TestAFetcherIsHandedTheModifiersOfAURL(t *testing.T) {
	const url = `url("a.png" cross-origin(use-credentials) integrity("sha384-x") referrer-policy(NO-REFERRER))`
	want := RequestModifiers{
		CrossOrigin:    CrossOriginUseCredentials,
		ReferrerPolicy: ReferrerPolicyNoReferrer,
		Integrity:      "sha384-x",
	}

	for _, css := range []string{
		"background-image: " + url,
		"background-image: image-set(" + url + " 1x)",
		"background-image: image(" + url + ")",
		"background-image: cross-fade(" + url + " 50%, red)",
		"background: red; mask-image: " + url,
		"border: 5px solid; border-image: " + url + " 1",
		"display: list-item; list-style-position: inside; list-style-image: " + url,
		"content: " + url,
	} {
		r := &requested{picture: picture(t, 8, 8)}

		d := showing(r, css)

		assert.Equal(t, map[string][]RequestModifiers{"a.png": {want}}, r.asked, css)
		assert.Empty(t, d.Warnings(), css)
	}
}

func TestAPictureWithoutModifiersIsAskedWithNone(t *testing.T) {
	r := &requested{picture: picture(t, 8, 8)}

	showing(r, `background-image: url(a.png)`)

	assert.Equal(t, map[string][]RequestModifiers{"a.png": {{}}}, r.asked)
}

// One address asked for in two ways is two requests, whose answers may differ.
func TestOneAddressIsAskedOnceForEachOfItsModifiers(t *testing.T) {
	r := &requested{picture: picture(t, 8, 8)}

	showing(r, `background-image: url(a.png), url("a.png" cross-origin(anonymous)), url(a.png)`)

	want := []RequestModifiers{{}, {CrossOrigin: CrossOriginAnonymous}}
	assert.ElementsMatch(t, want, r.asked["a.png"])
}

func TestAWarningNamesAPictureByItsAddressAlone(t *testing.T) {
	r := &requested{}

	d := showing(r, `background-image: url("a.png" cross-origin(anonymous))`)

	if assert.Len(t, d.Warnings(), 1) {
		assert.Equal(t, "ui: image a.png: 404 Not Found", d.Warnings()[0].Error())
	}
}

func TestADataURLWithModifiersIsReadWithoutTheFetcher(t *testing.T) {
	r := &requested{}

	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(picture(t, 8, 8))
	d := showing(r, `background-image: url("`+data+`" cross-origin(anonymous))`)

	assert.Empty(t, r.asked)
	assert.Empty(t, d.Warnings())
}
