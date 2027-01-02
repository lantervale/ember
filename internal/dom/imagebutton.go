package dom

import "strings"

// ImageButton reports an input of type image: a button that shows a picture as an img does.
func ImageButton(n *Node) bool {
	if n.tag != Input {
		return false
	}
	kind, _ := n.Attr("type")

	return strings.EqualFold(kind, "image")
}

// ShowsItsPicture reports an element that shows the picture its src names: by what it does, or an
// image button.
func ShowsItsPicture(n *Node) bool { return BehaviourOf(n) == ShowsPicture || ImageButton(n) }

// AsksForPicture reports an element that shows something where its picture does not: it names one, is
// an image button, or has an alt to show. An img with neither src nor alt is nothing, as in Chrome, and
// so is one that waits to be near before it loads its picture.
func AsksForPicture(n *Node) bool {
	if _, named := Picture(n); named {
		return true
	}
	if waitsToBeNear(n) {
		return false
	}
	alt, _ := n.Attr("alt")

	return ImageButton(n) || BehaviourOf(n) == ShowsPicture && alt != ""
}

// waitsToBeNear reports an img that names a picture and loads it lazily, and is not near the viewport yet.
func waitsToBeNear(n *Node) bool {
	loading, _ := n.Attr("loading")
	if !strings.EqualFold(loading, "lazy") || Data(n).Near() {
		return false
	}
	src, _ := n.Attr("src")
	srcset, _ := n.Attr("srcset")
	parent := ParentOf(n)
	within := parent != nil && TagOf(parent) == PictureElement

	return src != "" || srcset != "" || within
}

// Alternative is what n says where its picture does not show, and whether it says anything: its alt,
// for an image button else its title, else its value, else Submit, as Chrome's.
func Alternative(n *Node) (string, bool) {
	alt, says := n.Attr("alt")
	if says || !ImageButton(n) {
		return alt, says
	}

	for _, name := range []string{"title", "value"} {
		if said, given := n.Attr(name); given {
			return said, true
		}
	}

	return "Submit", true
}
