package ui

import (
	"bytes"
	"fmt"
	"image"
	"math"

	xdraw "golang.org/x/image/draw"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/exif"
)

// pixelPicture is a picture of pixels the Document decodes at the size it
// is shown at (decision 0280): its file, kept to decode it again larger;
// its natural size, upright; and the texture every element showing it
// draws, of that size whatever pixels it holds.
type pixelPicture struct {
	url         string
	data        []byte
	natural     geom.Vec2
	orientation int
	tex         *twod.Texture
	// scale is the largest share of its natural size a draw has asked for
	// so far, up to 1; asked is set once a draw asked since fitPictures
	// last looked.
	scale float32
	asked bool
	// whole is set while tex holds the whole picture, decoded on the frame
	// for a paint that has not yet told the size it draws it at.
	whole bool
	// fetched pictures are decoded off the frame, and pending until the
	// first decoding lands: tex holds a clear pixel. decoding is the size
	// being decoded off the frame, zero for none.
	fetched  bool
	pending  bool
	decoding image.Point
}

// resizedPicture is a fetched picture decoded off the frame at a size.
type resizedPicture struct {
	url string
	at  image.Point
	img image.Image
	err error
}

// atShownSize is the texture of the picture file data that url names,
// kept to be decoded at the size it is shown at: of its natural size,
// upright, with no pixels until a paint draws it, or a clear one for a
// fetched picture, decoded off the frame. It is nil for a file whose size
// can't be read, which is decoded whole at once as before.
func (d *Document) atShownSize(url string, data []byte, fetched bool) *twod.Texture {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return nil
	}
	orientation := exif.Orientation(data)
	natural := geom.V2(float32(config.Width), float32(config.Height))
	if exif.Swaps(orientation) {
		natural = geom.V2(natural.Y, natural.X)
	}
	var img image.Image
	if fetched {
		img = image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	tex := twod.NewTexture(img, twod.Encoded(), twod.Natural(natural.X, natural.Y))
	if d.pictures == nil {
		d.pictures = map[string]*pixelPicture{}
	}
	d.pictures[url] = &pixelPicture{url: url, data: data, natural: natural, orientation: orientation, tex: tex,
		fetched: fetched, pending: fetched}
	d.orient(url, orientation)

	return tex
}

// ready gives pic's texture pixels for the paint drawing it: the whole
// picture, decoded now, the first time a paint draws one of the
// Document's files; fitPictures brings it down to the size the paint drew
// it at before the GPU takes it. A fetched picture waits for its decoding
// off the frame. It reports false when the file can't be decoded.
func (d *Document) ready(pic *pixelPicture) bool {
	if pic.tex.Image != nil {
		return true
	}
	img, err := decodeUpright(pic.data)
	if err != nil {
		d.pictureBroke(pic.url, err)
		return false
	}
	pic.tex.Image, pic.whole = img, true
	pic.tex.Touch()
	return true
}

// pictureShown is Shown's for the Document: the picture name is drawn
// covering pixels, upright.
func (d *Document) pictureShown(name string, pixels geom.Vec2) {
	pic := d.pictures[name]
	if pic == nil {
		return
	}
	s := min(max(pixels.X/pic.natural.X, pixels.Y/pic.natural.Y), 1)
	pic.scale = max(pic.scale, s)
	if !pic.asked {
		pic.asked = true
		d.toFit = append(d.toFit, pic)
	}
}

// fitPictures gives each picture drawn since it last ran the pixels its
// largest draw asks for: one decoded whole for a paint comes down to that
// size, one drawn larger than it holds is decoded again, larger, off the
// frame when it was fetched. None ever shrinks after.
func (d *Document) fitPictures() {
	for _, pic := range d.toFit {
		pic.asked = false
		if d.pictures[pic.url] == pic && pic.scale > 0 {
			d.fit(pic)
		}
	}
	clear(d.toFit)
	d.toFit = d.toFit[:0]
}

// fit gives pic the pixels its largest draw asks for (fitPictures).
func (d *Document) fit(pic *pixelPicture) {
	want := pic.target()
	have := image.Point{}
	if !pic.pending && pic.tex.Image != nil {
		have = pic.tex.Image.Bounds().Size()
	}
	if pic.whole {
		pic.whole = false
		if want.X < have.X || want.Y < have.Y {
			d.resized(pic, scaledTo(pic.tex.Image, want))
		}
		return
	}
	if want.X <= have.X && want.Y <= have.Y {
		return
	}
	want = pic.grown(want, have)
	if pic.fetched {
		if want.X > pic.decoding.X || want.Y > pic.decoding.Y {
			d.decodeOffTheFrame(pic, want)
		}
		return
	}
	img, err := decodeAt(pic.data, want)
	if err != nil {
		d.pictureBroke(pic.url, err)
		return
	}
	d.resized(pic, img)
}

// resized has pic's texture hold img from now on, and the next frame
// painted again, for the copies paint made of its last pixels.
func (d *Document) resized(pic *pixelPicture, img image.Image) {
	pic.tex.Image, pic.pending = img, false
	pic.tex.Touch()
	d.replay.repaint = true
}

// target is the size pic is decoded at for the largest of its draws:
// its natural size at the share they asked for, whole pixels, at least
// one, at most its own.
func (pic *pixelPicture) target() image.Point {
	side := func(n float32) int {
		return min(max(int(math.Ceil(float64(n*pic.scale)-0.01)), 1), int(n))
	}
	return image.Pt(side(pic.natural.X), side(pic.natural.Y))
}

// grown is want, the size pic is to be decoded at, larger than have,
// the pixels it holds: at least half as large again, up to its natural
// size, so a picture growing frame by frame, as a transition zooms it, is
// decoded a few times rather than at every frame.
func (pic *pixelPicture) grown(want, have image.Point) image.Point {
	if have.X <= 0 || have.Y <= 0 {
		return want
	}
	at := image.Pt(max(want.X, have.X*3/2), max(want.Y, have.Y*3/2))
	return image.Pt(min(at.X, int(pic.natural.X)), min(at.Y, int(pic.natural.Y)))
}

// decodeOffTheFrame decodes the fetched pic at the size at off the frame,
// landing with the next layout (landImages).
func (d *Document) decodeOffTheFrame(pic *pixelPicture, at image.Point) {
	pic.decoding = at
	f := &d.fetching
	if f.slots == nil {
		f.slots = make(chan struct{}, fetchesAtOnce)
	}
	f.resizing++
	f.Add(1)
	f.mu.Lock()
	f.wake = d.asker.ask
	f.mu.Unlock()
	url, data := pic.url, pic.data
	go func() {
		defer f.Done()
		f.slots <- struct{}{}
		img, err := decodeAt(data, at)
		<-f.slots
		f.mu.Lock()
		f.resized = append(f.resized, resizedPicture{url: url, at: at, img: img, err: err})
		wake := f.wake
		f.mu.Unlock()
		woken(wake)
	}()
}

// landResized takes a fetched picture decoded off the frame.
func (d *Document) landResized(got resizedPicture) {
	d.fetching.resizing--
	pic := d.pictures[got.url]
	if pic == nil || pic.decoding != got.at {
		return
	}
	pic.decoding = image.Point{}
	if got.err != nil {
		d.pictureBroke(got.url, got.err)
		return
	}
	d.resized(pic, got.img)
}

// pictureBroke gives up the picture url names, whose file read as a
// picture of a size but can't be decoded: a warning, and its boxes laid
// out and painted again with none, as a broken picture.
func (d *Document) pictureBroke(url string, err error) {
	d.warn(fmt.Errorf("ui: image %s: %w", url, err))
	delete(d.pictures, url)
	d.images[url] = nil
	d.composedNew = append(d.composedNew, url)
	d.replay.repaint = true
}

// wholePicture is the pixels of all the picture url names holds, for
// what composes pictures (cross-fade()): decoded again from its file when
// its texture holds fewer; nil for none.
func (d *Document) wholePicture(url string, tex *twod.Texture) image.Image {
	pic := d.pictures[url]
	if pic == nil || !pic.pending && tex.Image != nil && tex.Pixels() == pic.natural {
		return tex.Image
	}
	img, err := decodeUpright(pic.data)
	if err != nil {
		d.pictureBroke(url, err)
		return nil
	}
	return img
}

// decodeUpright is the picture file data decoded whole, turned upright by
// its EXIF orientation.
func decodeUpright(data []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return exif.Turn(img, exif.Orientation(data)), nil
}

// decodeAt is the picture file data decoded upright at the size at, the
// whole picture brought down to it.
func decodeAt(data []byte, at image.Point) (image.Image, error) {
	img, err := decodeUpright(data)
	if err != nil {
		return nil, err
	}
	return scaledTo(img, at), nil
}

// scaledTo is img brought down to the size at, by a filter weighing every
// pixel it covers, as a browser's mipmaps do; img itself at its own size
// or past it.
func scaledTo(img image.Image, at image.Point) image.Image {
	size := img.Bounds().Size()
	if at.X >= size.X && at.Y >= size.Y {
		return img
	}
	out := image.NewRGBA(image.Rectangle{Max: at})
	xdraw.BiLinear.Scale(out, out.Bounds(), img, img.Bounds(), xdraw.Src, nil)
	return out
}
