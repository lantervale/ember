package ui

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

func picture(t testing.TB, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	require.NoError(t, png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, w, h))))
	return b.Bytes()
}

// asked is a fetcher that notes what it was asked for and answers from
// pictures, an error for a url it doesn't hold.
type asked struct {
	mu       sync.Mutex
	urls     []string
	pictures map[string][]byte
}

func (a *asked) fetch(url string, _ RequestModifiers) ([]byte, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.urls = append(a.urls, url)
	if b, ok := a.pictures[url]; ok {
		return b, nil
	}
	return nil, errors.New("404 Not Found")
}

func TestAPictureNoFileHoldsIsFetchedOffTheFrameAndShownOnceItLands(t *testing.T) {
	a := &asked{pictures: map[string][]byte{"https://art.test/door.png": picture(t, 30, 20)}}
	door := Img(Attr("src", "https://art.test/door.png"))
	d := usualDocument(FetchImages(a.fetch))
	d.Body().Append(door)

	d.Layout(geom.V2(200, 100))
	assert.Empty(t, d.Warnings(), "a picture on its way is no warning")
	assert.NotEqual(t, float32(30), d.BorderBox(door).W, "it has no size before it lands")

	d.fetching.Wait()
	d.Layout(geom.V2(200, 100))
	assert.Equal(t, geom.V2(30, 20), geom.V2(d.BorderBox(door).W, d.BorderBox(door).H),
		"laid out again at the picture's size")
	d.Layout(geom.V2(200, 100))
	d.fetching.Wait()
	assert.Equal(t, []string{"https://art.test/door.png"}, a.urls, "asked once, as written")
	assert.Empty(t, d.Warnings())
}

func TestAPictureOnItsWayTakesTheProportionsOfItsAttributes(t *testing.T) {
	a := &asked{pictures: map[string][]byte{"https://art.test/view.png": picture(t, 250, 167)}}
	view := Img(Attr("src", "https://art.test/view.png"), Attr("width", "250"), Attr("height", "167"))
	d := usualDocument(FetchImages(a.fetch), sheetText("img { width: 100%; height: auto; }"))
	d.Body().Append(Div(styleText("width: 300px"), view))

	d.Layout(geom.V2(400, 400))
	assert.InDelta(t, 200.4, d.BorderBox(view).H, 0.01, "the room the attributes give, as Chrome's sheet")
	d.fetching.Wait()
	d.Layout(geom.V2(400, 400))
	assert.InDelta(t, 200.4, d.BorderBox(view).H, 0.01, "and the picture, landed, keeps it")
}

func TestABackgroundIsFetchedWhenItIsFirstPainted(t *testing.T) {
	a := &asked{pictures: map[string][]byte{"wall.png": picture(t, 8, 8)}}
	d := usualDocument(sheetText(`body { background-image: url(wall.png); }`), FetchImages(a.fetch))
	d.Layout(geom.V2(200, 100))
	assert.Empty(t, a.urls, "layout needs no background")

	assert.Nil(t, d.image("wall.png"), "what paint gets before it lands")
	d.fetching.Wait()
	d.Layout(geom.V2(200, 100))
	require.NotNil(t, d.image("wall.png"))
	assert.Equal(t, geom.V2(8, 8), d.image("wall.png").Size())
	assert.True(t, d.replay.repaint, "the frame kept before it landed is painted again")
}

func TestAFileWinsOverTheFetcher(t *testing.T) {
	a := &asked{}
	d := usualDocument(Images(fstest.MapFS{"bow.png": {Data: picture(t, 16, 12)}}), FetchImages(a.fetch))
	bow := Img(Attr("src", "bow.png"))
	d.Body().Append(bow)
	d.Layout(geom.V2(200, 100))
	d.fetching.Wait()
	assert.Equal(t, float32(16), d.BorderBox(bow).W)
	assert.Empty(t, a.urls)
}

func TestAPictureThatCannotBeFetchedOrReadIsAWarningAskedOnce(t *testing.T) {
	a := &asked{pictures: map[string][]byte{"notes.txt": []byte("not a picture")}}
	d := usualDocument(FetchImages(a.fetch))
	d.Body().Append(Img(Attr("src", "gone.png")), Img(Attr("src", "notes.txt")), Img(Attr("src", "gone.png")))
	for range 3 {
		d.Layout(geom.V2(200, 100))
		d.fetching.Wait()
	}
	require.Len(t, d.Warnings(), 2)
	texts := d.Warnings()[0].Error() + "\n" + d.Warnings()[1].Error()
	assert.Contains(t, texts, "gone.png: 404 Not Found")
	assert.Contains(t, texts, "notes.txt: ")
	assert.ElementsMatch(t, []string{"gone.png", "notes.txt"}, a.urls)
}

func TestFetchesRunAFewAtATime(t *testing.T) {
	var mu sync.Mutex
	running, most := 0, 0
	release := make(chan struct{})
	d := usualDocument(FetchImages(func(string, RequestModifiers) ([]byte, error) {
		mu.Lock()
		running++
		most = max(most, running)
		mu.Unlock()
		<-release
		mu.Lock()
		running--
		mu.Unlock()
		return nil, errors.New("gone")
	}))
	for i := range 3 * fetchesAtOnce {
		d.image(string(rune('a' + i)))
	}
	close(release)
	d.fetching.Wait()
	assert.LessOrEqual(t, most, fetchesAtOnce)
}

func TestAListStyleImageIsLaidOutWhenItLands(t *testing.T) {
	const sheet = `ul { list-style: inside url(https://art.test/dot.png); }`
	read := usualDocument(Images(fstest.MapFS{"dot.png": {Data: picture(t, 12, 9)}}),
		sheetText(strings.ReplaceAll(sheet, "https://art.test/", "")))
	want := Span(Text("item"))
	read.Body().Append(Ul(Li(want)))
	read.Layout(geom.V2(200, 100))

	a := &asked{pictures: map[string][]byte{"https://art.test/dot.png": picture(t, 12, 9)}}
	d := usualDocument(FetchImages(a.fetch), sheetText(sheet))
	text := Span(Text("item"))
	d.Body().Append(Ul(Li(text)))
	d.Layout(geom.V2(200, 100))
	assert.NotEqual(t, dom.BorderBoxOf(want).X, dom.BorderBoxOf(text).X, "a bullet stands in its place on its way")
	d.fetching.Wait()
	d.Layout(geom.V2(200, 100))
	assert.Equal(t, dom.BorderBoxOf(want).X, dom.BorderBoxOf(text).X, "laid out again once it landed")
	assert.Equal(t, []string{"https://art.test/dot.png"}, a.urls)
}

func TestImagesLoadingCountsThePicturesUntilTheyLand(t *testing.T) {
	gate := make(chan struct{})
	a := &asked{pictures: map[string][]byte{"a.png": picture(t, 4, 4), "b.png": picture(t, 4, 4)}}
	d := usualDocument(FetchImages(func(url string, modifiers RequestModifiers) ([]byte, error) {
		<-gate

		return a.fetch(url, modifiers)
	}))
	d.Body().Append(Img(Attr("src", "a.png")), Img(Attr("src", "b.png")))
	assert.Zero(t, d.ImagesLoading(), "nothing asked for before a layout")

	d.Layout(geom.V2(200, 100))
	assert.Equal(t, 2, d.ImagesLoading(), "asked for, not yet fetched")
	close(gate)
	d.fetching.Wait()
	assert.Equal(t, 2, d.ImagesLoading(), "fetched, not yet taken by a layout")
	d.Layout(geom.V2(200, 100))
	assert.Zero(t, d.ImagesLoading())
}

// A picture is unasked until a layout asks for it, loading until it lands,
// then ready, or broken when its fetch or its decoding failed; one in a
// data: URL is ready or broken at once.
func TestImageStateFollowsAPictureFromItsAskToItsLanding(t *testing.T) {
	gate := make(chan struct{})
	a := &asked{pictures: map[string][]byte{
		"door.png": picture(t, 4, 4),
		"junk.png": []byte("not a picture"),
	}}
	d := usualDocument(FetchImages(func(url string, modifiers RequestModifiers) ([]byte, error) {
		<-gate

		return a.fetch(url, modifiers)
	}))
	d.Body().Append(
		Img(Attr("src", "door.png")),
		Img(Attr("src", "gone.png")),
		Img(Attr("src", "junk.png")),
	)
	assert.Equal(t, ImageUnasked, d.ImageState("door.png"), "before a layout")

	d.Layout(geom.V2(200, 100))
	assert.Equal(t, ImageLoading, d.ImageState("door.png"), "asked for")
	close(gate)
	d.fetching.Wait()
	assert.Equal(t, ImageLoading, d.ImageState("door.png"), "fetched, not yet taken by a layout")

	d.Layout(geom.V2(200, 100))
	assert.Equal(t, ImageReady, d.ImageState("door.png"))
	assert.Equal(t, ImageBroken, d.ImageState("gone.png"), "its fetch failed")
	assert.Equal(t, ImageBroken, d.ImageState("junk.png"), "it is no picture")
}

func TestImageStateOfAPictureInADataURLIsKnownAtItsAsk(t *testing.T) {
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(picture(t, 4, 4))
	broken := "data:image/png;base64,bm90IGEgcGljdHVyZQ=="
	d := usualDocument()
	d.Body().Append(Img(Attr("src", data)), Img(Attr("src", broken)))

	d.Layout(geom.V2(200, 100))

	assert.Equal(t, ImageReady, d.ImageState(data))
	assert.Equal(t, ImageBroken, d.ImageState(broken))
}
