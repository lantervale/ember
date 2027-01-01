package fonts

import (
	"runtime"
	"sync"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/fontconfig"
)

// libraryOrder is the machine's fonts in the order its font library has them for each language, as Chrome on Linux
// asks it: once for a language, off the frame.
type libraryOrder struct {
	sorted func(lang string) []fontconfig.Font
	files  map[fontconfig.Font]listedFace

	mu         sync.Mutex
	byLanguage map[string]*languageOrder
}

// listedFace is an installed face and its family.
type listedFace struct {
	family *installedFamily
	face   *installedFace
}

// languageOrder is the faces sorted for a language, once done is closed.
type languageOrder struct {
	done  chan struct{}
	faces []listedFace
}

// orderedBy has idx, made of found, draw what no font of a text has in the order sorted gives.
func (idx *Installed) orderedBy(sorted func(lang string) []fontconfig.Font, found []scanned) {
	files := make(map[fontconfig.Font]listedFace, len(found))
	for i := range found {
		face := &found[i].installedFace
		files[fontconfig.Font{Path: face.path, Index: face.index}] = listedFace{idx.family(found[i].family), face}
	}
	idx.order = &libraryOrder{
		sorted:     sorted,
		files:      files,
		byLanguage: map[string]*languageOrder{},
	}
}

// languageOf is the language of f where the library sorts by it, "" on a machine without one.
func (idx *Installed) languageOf(f computed.Font) string {
	if idx == nil || idx.order == nil {
		return ""
	}

	return f.Lang
}

// in is the faces sorted for lang, done false while the library is asked.
func (o *libraryOrder) in(lang string) ([]listedFace, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	order := o.byLanguage[lang]
	if order == nil {
		order = &languageOrder{done: make(chan struct{})}
		o.byLanguage[lang] = order
		go o.sort(lang, order)
	}

	select {
	case <-order.done:
		return order.faces, true
	default:
		return nil, false
	}
}

func (o *libraryOrder) sort(lang string, order *languageOrder) {
	defer close(order.done)
	for _, font := range o.sorted(lang) {
		if listed, ok := o.files[font]; ok && listed.family != nil {
			order.faces = append(order.faces, listed)
		}
	}
}

// begun are the languages asked for so far.
func (o *libraryOrder) begun() []*languageOrder {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	orders := make([]*languageOrder, 0, len(o.byLanguage))
	for _, order := range o.byLanguage {
		orders = append(orders, order)
	}

	return orders
}

// settled reports whether the library has answered for every language asked.
func (o *libraryOrder) settled() bool {
	for _, order := range o.begun() {
		select {
		case <-order.done:
		default:
			return false
		}
	}

	return true
}

// await waits for the library to answer for every language asked.
func (o *libraryOrder) await() {
	for _, order := range o.begun() {
		<-order.done
	}
}

// firstSorted is the first of sorted that has r, in the weight and the style of cx that its family has.
func (s *Set) firstSorted(sorted []listedFace, r rune, cx fallbackContext) *Face {
	for _, listed := range sorted {
		if cx.bold || cx.italic {
			styled := closestFace(listed.family.faces, cx.weight(), cx.italic)
			if c := s.outlineFace(listed.family, styled, r); c != nil {
				return c
			}
		}
		if c := s.outlineFace(listed.family, listed.face, r); c != nil {
			return c
		}
	}

	return nil
}

// sortsByLanguage is whether the system may have such a library.
const sortsByLanguage = runtime.GOOS == "linux"

// sortedLanguage is the language that picks the machine's faces for f where the library sorts them, "" elsewhere.
func sortedLanguage(f computed.Font) string {
	if !sortsByLanguage {
		return ""
	}

	return f.Lang
}
