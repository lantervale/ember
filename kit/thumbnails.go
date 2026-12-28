package kit

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Thumbnails is a box of class "kit-thumbnails", a listbox of Thumbnail
// cells laid out in lines, 118 by 112 points each, that scrolls when they run past its
// height. ui gives it WAI-ARIA's listbox behaviour: a click or the arrows select a cell,
// emitting Changed for the Thumbnails (Document.Selected reads it); a double click,
// Enter or South activates it, emitting Submitted. SetDimmed shows a cell that can't be
// selected.
func Thumbnails(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{
		ui.Class("kit-thumbnails"),
		ui.BaseStyle(thumbnailsStyle),
		ui.Attr("role", "listbox"),
	}

	return newBox(append(own, args...)...)
}

// Thumbnail is a cell of Thumbnails: the picture src, an image of the Document's
// stylesheets' files ("" for none), fitted above name.
func Thumbnail(name, src string, args ...ui.Arg) *ui.Node {
	label := newText(
		ui.Class("kit-thumbnail-name"),
		ui.BaseStyle(thumbnailNameStyle),
		ui.Text(name),
	)
	own := []ui.Arg{
		ui.Class("kit-thumbnail"),
		ui.BaseStyle(thumbnailStyle),
		ui.Attr("role", "option"),
		thumbnailPicture(src),
		label,
	}

	return newBox(append(own, args...)...)
}

func thumbnailPicture(src string) *ui.Node {
	own := []ui.Arg{
		ui.Class("kit-thumbnail-picture"),
		ui.BaseStyle(thumbnailPictureStyle),
	}
	if src == "" {
		return newBox(own...)
	}

	return Image(src, append(own, ui.Class("kit-keep-aspect-centered"))...)
}

// ThumbnailSize sizes Thumbnails' cells, the old ember/ui's ThumbnailSize: w by h points, the
// picture above, the name under it.
func ThumbnailSize(w, h float32) ui.Arg {
	width := style.TrackOf(points(w))
	height := style.TrackOf(points(h))

	return ui.Styled(
		style.GridTemplateColumns(style.AutoFill(width)),
		style.GridAutoRows(height),
	)
}
