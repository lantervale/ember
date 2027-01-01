//go:build linux && cgo

package fontconfig

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>

typedef struct { int nfont, sfont; void **fonts; } ember_fontset;

static struct {
	void *(*pattern)(void);
	void (*destroy)(void *);
	int (*add_string)(void *, const char *, const unsigned char *);
	int (*add_bool)(void *, const char *, int);
	int (*substitute)(void *, void *, int);
	void (*defaults)(void *);
	ember_fontset *(*sort)(void *, void *, int, void **, int *);
	void *(*match)(void *, void *, int *);
	void (*destroy_set)(ember_fontset *);
	int (*get_string)(void *, const char *, int, unsigned char **);
	int (*get_integer)(void *, const char *, int, int *);
	int (*get_bool)(void *, const char *, int, int *);
} fc;

// ember_fc_open is whether the library is there with every function asked of it.
static int ember_fc_open(void) {
	void *lib = dlopen("libfontconfig.so.1", RTLD_NOW | RTLD_LOCAL);
	if (!lib) return 0;
	return (fc.pattern = dlsym(lib, "FcPatternCreate"))
		&& (fc.destroy = dlsym(lib, "FcPatternDestroy"))
		&& (fc.add_string = dlsym(lib, "FcPatternAddString"))
		&& (fc.add_bool = dlsym(lib, "FcPatternAddBool"))
		&& (fc.substitute = dlsym(lib, "FcConfigSubstitute"))
		&& (fc.defaults = dlsym(lib, "FcDefaultSubstitute"))
		&& (fc.sort = dlsym(lib, "FcFontSort"))
		&& (fc.match = dlsym(lib, "FcFontMatch"))
		&& (fc.destroy_set = dlsym(lib, "FcFontSetDestroy"))
		&& (fc.get_string = dlsym(lib, "FcPatternGetString"))
		&& (fc.get_integer = dlsym(lib, "FcPatternGetInteger"))
		&& (fc.get_bool = dlsym(lib, "FcPatternGetBool"));
}

// ember_fc_asked is what a scalable font is asked by: a family and a language, either of them empty for none.
static void *ember_fc_asked(const char *family, const char *lang) {
	void *pattern = fc.pattern();
	if (!pattern) return NULL;
	if (family[0]) fc.add_string(pattern, "family", (const unsigned char *)family);
	if (lang[0]) fc.add_string(pattern, "lang", (const unsigned char *)lang);
	fc.add_bool(pattern, "scalable", 1);
	fc.substitute(NULL, pattern, 0);
	fc.defaults(pattern);
	return pattern;
}

// ember_fc_sort is the scalable fonts sorted for lang, for the machine's own language where it is empty.
static ember_fontset *ember_fc_sort(const char *lang) {
	void *pattern = ember_fc_asked("", lang);
	if (!pattern) return NULL;
	int result = 0;
	ember_fontset *set = fc.sort(NULL, pattern, 0, NULL, &result);
	fc.destroy(pattern);
	return set;
}

static int ember_fc_count(ember_fontset *set) { return set->nfont; }

// ember_fc_file is the file of a font, its place in the collection in index: NULL for one that is no outline font.
static const char *ember_fc_file(void *font, int *index) {
	unsigned char *file = NULL, *format = NULL;
	int scalable = 0;
	if (fc.get_bool(font, "scalable", 0, &scalable) || !scalable) return NULL;
	if (fc.get_string(font, "fontformat", 0, &format) || !format) return NULL;
	if (format[0] != 'T' && format[0] != 'C') return NULL;
	if (fc.get_string(font, "file", 0, &file)) return NULL;
	*index = 0;
	fc.get_integer(font, "index", 0, index);
	return (const char *)file;
}

static const char *ember_fc_font(ember_fontset *set, int i, int *index) { return ember_fc_file(set->fonts[i], index); }

// ember_fc_match is the font the library has for family in lang, to be destroyed.
static void *ember_fc_match(const char *family, const char *lang) {
	void *pattern = ember_fc_asked(family, lang);
	if (!pattern) return NULL;
	int result = 0;
	void *font = fc.match(NULL, pattern, &result);
	fc.destroy(pattern);
	return font;
}

static void ember_fc_forget(void *font) { fc.destroy(font); }

static void ember_fc_done(ember_fontset *set) { fc.destroy_set(set); }
*/
import "C"

import (
	"sync"
	"unsafe"
)

//nolint:gochecknoglobals // the library is opened once for the program
var opened = sync.OnceValue(func() bool { return C.ember_fc_open() != 0 })

// Installed reports whether the machine has the library.
func Installed() bool { return opened() }

// Sorted is the machine's outline fonts in the library's order for lang, a BCP 47 tag, or for the machine's own
// language where lang is "": none without the library. It reads the library's caches of every font, which may take
// a while the first time.
func Sorted(lang string) []Font {
	if !Installed() {
		return nil
	}
	tag := C.CString(lang)
	defer C.free(unsafe.Pointer(tag))

	set := C.ember_fc_sort(tag)
	if set == nil {
		return nil
	}
	defer C.ember_fc_done(set)

	return listed(set)
}

// Match is the font the library has for family in lang, as for a generic family or one the machine lacks; false
// without the library or any font.
func Match(family, lang string) (Font, bool) {
	if !Installed() {
		return Font{}, false
	}
	name, tag := C.CString(family), C.CString(lang)
	defer C.free(unsafe.Pointer(name))
	defer C.free(unsafe.Pointer(tag))

	match := C.ember_fc_match(name, tag)
	if match == nil {
		return Font{}, false
	}
	defer C.ember_fc_forget(match)
	var index C.int
	path := C.ember_fc_file(match, &index)
	if path == nil {
		return Font{}, false
	}

	return Font{Path: C.GoString(path), Index: int(index) & collectionIndex}, true
}

// collectionIndex are the bits of a font's index that say which of a collection's it is: those above name an
// instance of a variable font.
const collectionIndex = 0xFFFF

func listed(set *C.ember_fontset) []Font {
	seen := map[Font]bool{}
	var fonts []Font
	for i := range C.ember_fc_count(set) {
		var index C.int
		path := C.ember_fc_font(set, i, &index)
		if path == nil {
			continue
		}
		font := Font{Path: C.GoString(path), Index: int(index) & collectionIndex}
		if !seen[font] {
			seen[font] = true
			fonts = append(fonts, font)
		}
	}

	return fonts
}
