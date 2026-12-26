//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

const kwTransparent = "transparent"

var _ = func() bool {
	writesDeclaredShorthand(computed.ShortBackground, backgroundDeclaredText)

	return true
}()

// backgroundDeclaredText is the background shorthand as a script reads it
// from a block that sets its nine longhands, as Chrome writes it: each
// layer's image, position with its size after a slash (a lone length with
// auto after it), repeat, attachment
// and boxes, a value left out where it is the longhand's initial value, the
// colour after the last layer, alone where that layer has nothing else;
// none for a layer with nothing to say. The
// values come in the shorthand's order: colour, image, repeat, the two
// positions, size, attachment, origin, clip.
func backgroundDeclaredText(v []string) string {
	colour := v[0]
	layered := v[1:]
	lists := make([][]string, len(layered))
	for i, value := range layered {
		lists[i] = topLevelCommas(value)
	}
	count := len(lists[0])
	for _, list := range lists[1:] {
		if len(list) != count {
			return ""
		}
	}

	layers := make([]string, count)
	for i := range count {
		layer := declaredBackgroundLayer{
			image:      lists[0][i],
			repeat:     lists[1][i],
			positionX:  lists[2][i],
			positionY:  lists[3][i],
			size:       lists[4][i],
			attachment: lists[5][i],
			origin:     lists[6][i],
			clip:       lists[7][i],
		}
		layers[i] = layer.text()
	}
	last := count - 1
	switch {
	case colour != kwTransparent && layers[last] == "":
		layers[last] = colour
	case colour != kwTransparent:
		layers[last] += " " + colour
	}
	for i, layer := range layers {
		if layer == "" {
			layers[i] = kwNone
		}
	}

	return strings.Join(layers, ", ")
}

// declaredBackgroundLayer is one layer of a background, each part as written.
type declaredBackgroundLayer struct {
	image, repeat, positionX, positionY, size, attachment, origin, clip string
}

// text is the layer's words, the initial values left out, "" where nothing
// is left.
func (l declaredBackgroundLayer) text() string {
	var words []string
	if l.image != kwNone {
		words = append(words, l.image)
	}
	position := l.positionX + " " + l.positionY
	switch {
	case l.size != kwAuto:
		words = append(words, position+" / "+sizeWords(l.size))
	case position != "0% 0%":
		words = append(words, position)
	}
	if l.repeat != kwRepeat {
		words = append(words, l.repeat)
	}
	if l.attachment != kwScroll {
		words = append(words, l.attachment)
	}
	words = append(words, boxesWords(l.origin, l.clip)...)

	return strings.Join(words, " ")
}

// sizeWords is a layer's size as the shorthand writes it: one length or
// percentage with auto for its height, as Chrome writes it there.
func sizeWords(size string) string {
	oneWord := !strings.Contains(size, " ")
	if oneWord && size != kwCover && size != kwContain {
		return size + " " + kwAuto
	}

	return size
}

// boxesWords are a layer's origin and clip: nothing for the initial pair,
// one word where both are the same box, else both.
func boxesWords(origin, clip string) []string {
	switch {
	case origin == kwPaddingBox && clip == kwBorderBox:
		return nil
	case origin == clip:
		return []string{origin}
	}

	return []string{origin, clip}
}

// topLevelCommas splits a value at the commas outside its parentheses and
// strings, the spaces round each part dropped.
func topLevelCommas(value string) []string {
	var parts []string
	depth := 0
	var quote byte
	start := 0
	for i := 0; i < len(value); i++ {
		c := value[i]
		if quote != 0 {
			switch c {
			case '\\':
				i++
			case quote:
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(value[start:i]))
				start = i + 1
			}
		}
	}

	return append(parts, strings.TrimSpace(value[start:]))
}
