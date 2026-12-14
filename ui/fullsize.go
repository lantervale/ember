package ui

// FullSizePictures decodes every picture at all the pixels of its file,
// as ember did before it decoded them at the size they are shown at: a
// dev setting, to compare the two or to read a texture's pixels whole.
// By default a picture of pixels is decoded down to the largest size the
// page draws it at, in device pixels, and decoded again when drawn larger
// (decision 0279).
func FullSizePictures() DocumentOption { return func(d *Document) { d.SetFullSizePictures(true) } }

// FullSizePictures reports whether the Document decodes its pictures
// whole (FullSizePictures).
func (d *Document) FullSizePictures() bool { return d.fullSize }

// SetFullSizePictures has the Document decode the pictures it reads from
// now on whole, or at the size they are shown at; those it holds keep
// their pixels.
func (d *Document) SetFullSizePictures(on bool) { d.fullSize = on }
