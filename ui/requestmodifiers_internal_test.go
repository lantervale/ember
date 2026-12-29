package ui

import (
	"encoding/base64"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/gobold"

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

// A font's fetcher is handed the modifiers of its src, and the font asked for in two
// ways is asked for twice: a face whose integrity() does not match may fail alone.
func TestAFontFetcherIsHandedTheModifiersOfASrc(t *testing.T) {
	const sheet = `
		@font-face { font-family: Plain; src: url(a.ttf); }
		@font-face { font-family: Asked; src: url("a.ttf" cross-origin(anonymous) integrity("sha384-x")) format("truetype"); }
		#plain { font-family: Plain; }
		#asked { font-family: Asked; }
	`
	asked := RequestModifiers{CrossOrigin: CrossOriginAnonymous, Integrity: "sha384-x"}
	var got []RequestModifiers
	fetch := func(url, _ string, modifiers RequestModifiers) ([]byte, func() ([]byte, error)) {
		assert.Equal(t, "a.ttf", url)
		got = append(got, modifiers)
		if modifiers == asked {
			return nil, func() ([]byte, error) { return nil, errors.New("its content does not match") }
		}

		return gobold.TTF, nil
	}
	d := usualDocument(FetchFonts(fetch), sheetText(sheet))
	plain, other := Span(ID("plain"), Text(wrapped)), Span(ID("asked"), Text(wrapped))
	bare := Span(Text(wrapped))
	d.Body().Append(Div(plain), Div(other), Div(bare))

	landAll(d)

	assert.ElementsMatch(t, []RequestModifiers{{}, asked}, got)
	assert.NotEqual(t, d.BorderBox(bare).W, d.BorderBox(plain).W, "in its font")
	assert.Equal(t, d.BorderBox(bare).W, d.BorderBox(other).W, "its font failed")
	if assert.Len(t, d.Warnings(), 1) {
		assert.Contains(t, d.Warnings()[0].Error(), "font a.ttf: its content does not match")
	}
}
