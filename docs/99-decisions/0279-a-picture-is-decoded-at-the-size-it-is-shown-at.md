# 0279. A picture is decoded at the size it is shown at

- Status: Accepted
- Date: 2026-12-14
- Area: rendering
- Owner: user

## Context

ui decoded every picture of pixels whole and the GPU held it whole: a 4000×3000 photo shown at 400×300 took 48 MB of texture for 0.48 MB of use. A browser like light shows many such photos.

## Decision

- A still picture of pixels is decoded down to the largest size the page draws it at, in device pixels (its `img` box, a background tile, a border image, each at the paint's scale, zoom and render scale in, grown by a transform that scales up), and decoded again, larger, when drawn larger; it never shrinks after.
- Layout reads its natural size from the file's header (and its EXIF orientation), never decoding it: a picture laid out and never drawn is never decoded. `twod.Natural(w, h)` gives its texture that size apart from its pixels, so `Size()` stays the natural size and texture coordinates stay fractions of the picture.
- The first paint drawing one of the Document's files decodes it whole on the frame, as before, and brings it down to the size drawn before the GPU takes it. A fetched picture keeps its file and is decoded off the frame once a paint told its size, showing clear until then. Growing, it is decoded at least half as large again, so a zoom is a few decodings.
- Kept whole: animated pictures, every frame; pictures drawn `image-rendering: pixelated`, whose texels show; the pictures composed in a `cross-fade()`, decoded whole again from their file for it. Pictures of shapes were already drawn at their size.
- `ui.FullSizePictures()` (`doc.SetFullSizePictures`) keeps the old whole decoding, a dev setting.

## Alternatives

- Decode whole and let the GPU mipmap: the memory stays whole; only the sampling improves.
- Decode at a size layout predicts: layout knows the box, not the tile, the zoom or the transform, and a picture drawn twice at two sizes needs the larger.
- Shrink again when a picture is drawn smaller: a page scrolling or resizing would decode over and over; Chrome keeps what it decoded too.

## Consequences

A large photo shown small costs its shown size: 48 MB to 0.48 MB for the photo above at one pixel a point. A local picture growing is decoded again on the frame, a fetched one off it, a frame or so late. Each picture keeps its file in memory to decode again.
