package ui

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png" // ui.Images and url() backgrounds decode PNG
	"io/fs"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/animated"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/exif"
)

// imageBytes is the file url names, a path in the stylesheets' file systems,
// the last added first.
func (d *Document) imageBytes(url string) ([]byte, bool) {
	for i := len(d.files) - 1; i >= 0; i-- {
		if b, err := fs.ReadFile(d.files[i], url); err == nil {
			return b, true
		}
	}
	return nil, false
}

// ImageFetcher gets the picture a url() or an img's src names, as it is
// written there, when no file system of the Document holds it: over the
// network, from a cache, wherever the game keeps what it didn't ship. It
// is called off the frame, a few pictures at a time, so it may take as
// long as it needs and must be safe to call from several goroutines.
//
// modifiers is how a url() asks for the request to be made, zero for one that
// says nothing of it and for an img. ember checks none of them: a fetcher over
// a network heeds them, any other may pass over them.
type ImageFetcher func(url string, modifiers RequestModifiers) ([]byte, error)

// FetchImages has fetch get the pictures the Document's file systems
// don't hold. A picture is asked for once, and once more for each other
// RequestModifiers it is named with, when it is first laid out or
// painted; its element shows as one without a picture until it lands,
// then the Document paints again, and lays out again what the picture's
// size moves. A fetch that fails, or bytes that are no picture, are a
// warning. ui/web has a fetcher over HTTP.
func FetchImages(fetch ImageFetcher) DocumentOption {
	return func(d *Document) { d.fetch = fetch }
}

// fetchesAtOnce is how many pictures a Document fetches at a time.
const fetchesAtOnce = 6

// fetchedImage is a picture back from the fetcher, decoded off the
// frame, or why there is none.
type fetchedImage struct {
	url string
	img image.Image
	// data is the file of a picture of pixels decoded at the size it is
	// shown at, once a paint draws it (atShownSize), in place of img.
	data []byte
	// orientation is the EXIF orientation img was turned upright by.
	orientation int
	// anim is the picture when it moves.
	anim *animated.Picture
	// vec is the picture when it is one of shapes, warning what of it
	// isn't drawn.
	vec     VectorImage
	warning error
	err     error
}

// fetches are a Document's pictures on their way: landed holds those
// back since the last layout, which takes them.
type fetches struct {
	sync.WaitGroup
	mu     sync.Mutex
	landed []fetchedImage
	// drawn are the vector pictures drawn off the frame since the last
	// layout.
	drawn []drawnVector
	slots chan struct{}
	// queue are the urls asked for that wait for one of the
	// fetchesAtOnce fetches, running, the most urgent first once a frame
	// sorted them; fetch is the fetcher they go to.
	queue   []string
	running int
	fetch   ImageFetcher
	// holding is set during a layout, which asks for its pictures all
	// before fetchQueued sorts them.
	holding bool
	// wake asks for a frame once something landed, nil for no one to ask.
	wake func()
	// onWay are the urls asked for that have not landed, read and
	// written on the frame.
	onWay map[string]bool
	// drawing is how many vector pictures are being drawn off the frame
	// and not yet landed, read and written on the frame.
	drawing int
	// resized are the fetched pictures decoded at a size off the frame
	// since the last layout, resizing how many are on their way, read and
	// written on the frame.
	resized  []resizedPicture
	resizing int
	// whole has the pictures fetched decoded whole (FullSizePictures).
	whole bool
}

// open makes the slots, before the first work that takes one: a fetch, or a picture of the program's own
// drawn beside the frame.
func (f *fetches) open() {
	if f.slots == nil {
		f.slots = make(chan struct{}, fetchesAtOnce)
	}
}

// ImagesLoading is how many of the Document's pictures are on their way:
// asked for and not yet landed, fetched, drawn or decoded at a size off
// the frame.
func (d *Document) ImagesLoading() int {
	return len(d.fetching.onWay) + d.fetching.drawing + d.fetching.resizing
}

// ImageState is how far a Document has a picture an address names.
type ImageState int

const (
	// ImageUnasked is a picture nothing laid out has asked for.
	ImageUnasked ImageState = iota
	// ImageLoading is a picture on its way, fetched off the frame and not
	// yet taken by a layout.
	ImageLoading
	// ImageReady is a picture the Document has, to draw and to size by.
	ImageReady
	// ImageBroken is a picture whose fetch or decoding failed.
	ImageBroken
)

// ImageState is how far the Document has the picture url names, as a
// page's img tells its load or error.
func (d *Document) ImageState(url string) ImageState {
	if d.fetching.onWay[url] {
		return ImageLoading
	}
	if _, drawn := d.vectors[url]; drawn {
		return ImageReady
	}
	tex, asked := d.images[url]
	switch {
	case !asked:
		return ImageUnasked
	case tex == nil:
		return ImageBroken
	default:
		return ImageReady
	}
}

// fetchImage asks the fetcher for url off the frame: during a layout,
// once it sorted it among the others asked for (fetchQueued).
func (d *Document) fetchImage(url string) {
	f := &d.fetching
	f.open()
	if f.onWay == nil {
		f.onWay = map[string]bool{}
	}
	f.onWay[url] = true
	f.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fetch, f.whole, f.queue = d.fetch, d.fullSize, append(f.queue, url)
	f.wake = d.asker.ask
	for !f.holding && f.running < fetchesAtOnce && len(f.queue) > 0 {
		f.startNext()
	}
}

// fetchQueued sorts the pictures waiting to be fetched by the priority
// their imgs' fetchpriority gives them, high first and low last, as
// Chrome does, then has them fetched while fewer than fetchesAtOnce are.
func (d *Document) fetchQueued() {
	f := &d.fetching
	f.mu.Lock()
	defer f.mu.Unlock()
	f.holding = false
	if len(f.queue) == 0 {
		return
	}
	priority := map[string]int{}
	for _, n := range d.prioritized {
		url, ok := dom.Picture(n)
		if !ok {
			continue
		}
		v, _ := n.Attr("fetchpriority")
		switch strings.ToLower(v) {
		case "high":
			priority[url] = max(priority[url], 1)
		case "low":
			if _, set := priority[url]; !set {
				priority[url] = -1
			}
		}
	}
	slices.SortStableFunc(f.queue, func(a, b string) int { return priority[b] - priority[a] })
	for f.running < fetchesAtOnce && len(f.queue) > 0 {
		f.startNext()
	}
}

// startNext fetches the first picture of the queue off the frame, then
// the next once it is back; f.mu is held.
func (f *fetches) startNext() {
	url, fetch, whole := f.queue[0], f.fetch, f.whole
	f.queue = f.queue[1:]
	f.running++
	go func() {
		defer f.Done()
		f.slots <- struct{}{}
		got := fetched(url, fetch, whole)
		<-f.slots
		f.mu.Lock()
		f.landed = append(f.landed, got)
		f.running--
		if len(f.queue) > 0 {
			f.startNext()
		}
		wake := f.wake
		f.mu.Unlock()
		woken(wake)
	}()
}

// woken asks for a frame once something landed off it.
func woken(wake func()) {
	if wake != nil {
		wake()
	}
}

// fetched is the picture fetch gets for url, read as a registered format
// of shapes when one recognises it. A still picture of pixels whose size
// reads is kept as its file, decoded once a paint draws it, at that size,
// unless whole.
func fetched(url string, fetch ImageFetcher, whole bool) fetchedImage {
	got := fetchedImage{url: url}
	address, modifiers := computed.RequestAt(url)
	data, err := fetch(address, modifiers)
	if err != nil {
		got.err = err
		return got
	}
	format, shapes := vectorFormatOf(address, data)
	if !shapes {
		return fetchedPixels(got, data, whole)
	}
	if got.vec, got.err = format.parse(data); got.err == nil {
		got.warning = format.undrawn(url, got.vec)
	}
	return got
}

// fetchedPixels is got, a picture of pixels whose file is data: kept
// as its file when its size reads and it isn't whole, else decoded.
func fetchedPixels(got fetchedImage, data []byte, whole bool) fetchedImage {
	if got.err = oversized(data); got.err != nil {
		return got
	}
	if got.anim, got.err = animated.Decode(data); got.anim != nil || got.err != nil {
		return got
	}
	if !whole {
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err == nil && config.Width > 0 && config.Height > 0 {
			got.data = data
			return got
		}
	}
	got.img, _, got.err = image.Decode(bytes.NewReader(data))
	if got.img != nil {
		got.orientation = exif.Orientation(data)
		got.img = exif.Turn(got.img, got.orientation)
	}
	return got
}

// landImages takes the pictures fetched since the last layout: each
// becomes its url's texture and is painted, and only an img whose box its
// picture sizes is laid out again, with what its size moves.
func (d *Document) landImages() {
	f := &d.fetching
	f.mu.Lock()
	landed, drawn, resized := f.landed, f.drawn, f.resized
	f.landed, f.drawn, f.resized = nil, nil, nil
	f.mu.Unlock()
	for _, got := range resized {
		d.landResized(got)
	}
	var shown map[string]bool
	for _, got := range landed {
		delete(f.onWay, got.url)
		switch {
		case got.err != nil:
			d.warn(imageError(got.url, got.err))
		case got.vec != nil:
			d.keepVector(got.url, got.vec, got.warning, true)
		case got.anim != nil && got.anim.Moves():
			d.images[got.url] = d.play(got.url, got.anim)
		case got.anim != nil:
			d.images[got.url] = twod.NewTexture(got.anim.Frames[0], twod.Encoded())
		case got.data != nil && d.atShownSize(got.url, got.data, true) != nil:
			d.images[got.url] = d.pictures[got.url].tex
		default:
			d.images[got.url] = twod.NewTexture(got.img, twod.Encoded())
			d.orient(got.url, got.orientation)
		}
		if got.err == nil {
			d.costs.now.Pictures++
		}
		if shown == nil {
			shown = map[string]bool{}
		}
		shown[got.url] = true
	}
	for _, url := range d.composedNew {
		if shown == nil {
			shown = map[string]bool{}
		}
		shown[url] = true
	}
	d.composedNew = nil
	if shown != nil {
		d.replay.repaint = true
		d.kept.Landed(func(url string) bool { return shown[url] }, pagePictures{d}, d.fonts)
	}
	for _, got := range drawn {
		f.drawing--
		got.v.land(got.at, got.img, got.err)
		d.replay.repaint = true
	}
}

// image is the texture url names, decoded once; nil when there is none,
// with a warning, while the fetcher is getting it, and for a picture of
// shapes, which vector has.
func (d *Document) image(url string) *twod.Texture {
	if t, ok := d.images[url]; ok {
		return t
	}
	if computed.IsFadeAddress(url) {
		return d.composedAt(url)
	}
	var tex *twod.Texture
	address, _ := computed.RequestAt(url)
	b, ok := dataURL(address)
	if !ok {
		b, ok = d.imageBytes(address)
	}
	switch {
	case ok:
		tex = d.decodedNow(url, b)
	case d.fetch != nil:
		d.fetchImage(url)
	default:
		d.warn(&missingImageError{address})
	}
	if d.images == nil {
		d.images = map[string]*twod.Texture{}
	}
	d.images[url] = tex
	return tex
}

// composedAt is the cross-fade() picture url names, composed from the
// pictures the engine's table holds behind it; nil, and nothing kept, for
// an address the table has forgotten, which the element's next restyle
// names again.
func (d *Document) composedAt(url string) *twod.Texture {
	fades, ok := computed.FadesAt(url)
	if !ok {
		return nil
	}

	return d.composed(url, fades)
}

// composed is the cross-fade() url names, composed once its pictures
// are in and kept; nil, and asked again, while one is on its way.
func (d *Document) composed(url string, fades []computed.Fade) *twod.Texture {
	tex := d.crossFade(url, fades)
	if tex == nil {
		return nil
	}
	if d.images == nil {
		d.images = map[string]*twod.Texture{}
	}
	d.images[url] = tex
	d.composedNew = append(d.composedNew, url)
	d.replay.repaint = true
	return tex
}

// decoded is the texture of the picture file b that url names: nil with
// a warning when it can't be read, and for a picture of shapes, kept as
// url's vector.
func (d *Document) decoded(url string, b []byte) *twod.Texture {
	address, _ := computed.RequestAt(url)
	if format, shapes := vectorFormatOf(address, b); shapes {
		pic, err := format.parse(b)
		if err != nil {
			d.warn(imageError(url, err))
			return nil
		}
		d.keepVector(url, pic, format.undrawn(url, pic), false)
		return nil
	}
	if err := oversized(b); err != nil {
		d.warn(imageError(url, err))
		return nil
	}
	anim, err := animated.Decode(b)
	switch {
	case anim != nil && anim.Moves():
		return d.play(url, anim)
	case anim != nil:
		return twod.NewTexture(anim.Frames[0], twod.Encoded())
	}
	if err != nil {
		d.warn(imageError(url, err))
		return nil
	}
	if !d.fullSize {
		if tex := d.atShownSize(url, b, false); tex != nil {
			return tex
		}
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		d.warn(err)
		return nil
	}
	orientation := exif.Orientation(b)
	upright := exif.Turn(img, orientation)
	d.orient(url, orientation)

	return twod.NewTexture(upright, twod.Encoded())
}

// orient keeps the EXIF orientation the picture of url was turned
// upright by, for those an image-orientation of none shows as stored.
func (d *Document) orient(url string, orientation int) {
	if orientation == exif.Upright {
		return
	}
	if d.orientations == nil {
		d.orientations = map[string]int{}
	}
	d.orientations[url] = orientation
}

// ImageOrientation is the EXIF orientation the picture of url was
// turned upright by, exif.Upright for none.
func (d *Document) ImageOrientation(url string) int {
	if o, ok := d.orientations[url]; ok {
		return o
	}

	return exif.Upright
}

var _ box.OrientedImages = (*Document)(nil)

// playing is an animated picture on show: one texture every element
// showing its url draws, whose image is the frame of the moment, as
// Chrome's pictures of one address play as one.
type playing struct {
	pic   *animated.Picture
	tex   *twod.Texture
	frame int
	// start is the clock when the play under way began, -1 until the
	// picture is first drawn, and played the plays done before it; done is
	// set once it has played its times. shown is whether the last paint
	// drew it.
	start  float32
	played int
	shown  bool
	done   bool
}

// play is the texture of url's animation, which the Document's clock
// moves once it is drawn.
func (d *Document) play(url string, pic *animated.Picture) *twod.Texture {
	p := &playing{pic: pic, tex: twod.NewTexture(pic.Frames[0], twod.Encoded()), start: -1}
	if d.playing == nil {
		d.playing = map[string]*playing{}
	}
	d.playing[url] = p
	return p.tex
}

// paintImage is image for paint, which notes the animations it draws:
// one begins when first drawn. A picture decoded at the size it is shown
// at gets its pixels for the paint (ready).
func (d *Document) paintImage(url string) *twod.Texture {
	if p, ok := d.playing[url]; ok {
		if d.drawnPictures == nil {
			d.drawnPictures = map[string]bool{}
		}
		d.drawnPictures[url] = true
		if p.start < 0 {
			p.start = max(d.clock, 0)
		}
	}
	tex := d.image(url)
	if pic := d.pictures[url]; pic != nil && tex == pic.tex && !d.ready(pic) {
		return nil
	}
	return tex
}

// animate shows each animation's frame at the clock, and repaints where
// one changed. An animation moves only while the last paint drew it,
// as Chrome's only moves in view: drawn again within the play it left,
// it shows the frame of the moment; past it, the next play begins. The
// window's Document says how they play (AnimatedPictures).
func (d *Document) animate() {
	play := d.outermost().picturePlay
	d.playAs(play)
	for url, p := range d.playing {
		back := d.drawnPictures[url] && !p.shown
		p.shown = d.drawnPictures[url]
		if play == PlayNever || p.done || !p.shown || p.start < 0 {
			continue
		}
		whole := p.pic.Whole().Seconds()
		t := float64(d.clock - p.start)
		if t >= whole {
			if back {
				p.played++
				p.start, t = d.clock, 0
			} else {
				n := math.Floor(t / whole)
				p.played += int(n)
				p.start += float32(n * whole)
				t -= n * whole
			}
		}
		i := p.pic.Within(time.Duration(t * float64(time.Second)))
		if p.playedOut(play) {
			p.done, i = true, p.pic.Len()-1
		}
		if p.show(i) {
			d.replay.repaint = true
		}
	}
}

// imageError is err of the picture url names, which it gives by its address.
func imageError(url string, err error) error {
	address, _ := computed.RequestAt(url)

	return fmt.Errorf("ui: image %s: %w", address, err)
}

type missingImageError struct{ url string }

func (e *missingImageError) Error() string { return "ui: no image " + e.url }

// ImageSize is the natural size of the image url names, one point per
// pixel, for layout's replaced elements (box.Images).
func (d *Document) ImageSize(url string) (geom.Vec2, bool) {
	t := d.image(url)
	if v, ok := d.vectors[url]; ok {
		return v.Intrinsic().Natural(geom.V2(300, 150)), true
	}
	if t == nil {
		return geom.Vec2{}, false
	}
	return t.Size(), true
}

var _ box.Images = (*Document)(nil)

// pagePictures are a Document's for layout, which asks which of them are on their way.
type pagePictures struct{ *Document }

var _ box.LoadingImages = pagePictures{}

// ImageLoading reports whether the picture url names is asked for and neither landed nor failed.
func (p pagePictures) ImageLoading(url string) bool { return p.fetching.onWay[url] }
