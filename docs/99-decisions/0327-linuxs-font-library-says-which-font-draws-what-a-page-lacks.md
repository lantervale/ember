# 0327. Linux's font library says which font draws what a page lacks

- Status: Accepted
- Date: 2027-01-01
- Area: rendering
- Owner: engine

## Context

Chrome on Linux has no table of the fonts for a script: it asks fontconfig for the machine's fonts, sorted for the page's language, and takes the first that has the letter. Ember's fixed list chose another font for most scripts ([ember#2153](https://github.com/lantervale/ember/issues/2153)). [0081](0081-system-fonts-are-an-option-of-a-document.md) had ruled that no font library of the system is called, for the C it brings to `ui`; on Linux, and for this one question, that changes here.

## Decision

- `internal/fontconfig` opens `libfontconfig.so.1` while the program runs, where it is installed, the way `internal/wgpu` opens the GPU's library: `dlopen` through cgo. Nothing links to it, no header of it is read, nothing is shipped and no program is started.
- It is asked only under `ui.SystemFonts()`, off the frame, by one goroutine, once for each language.
- Without the library, or in a build without C, a fixed order stands in, and every page still draws.
- Fonts are still found and read by ember itself, in pure Go, on every system.

## Alternatives

- The program `fc-match`: another program started on the user's machine, which a sandbox may refuse.
- Reading fontconfig's rules and caches in Go: hundreds of lines to be nearly as good, and each new version of the rules ours to follow.
- A longer fixed order: right on one machine and wrong on the next.
- Opening the library without cgo, as purego does: a way of calling C that ember uses nowhere, for no gain, as a window on Linux takes cgo already.

## Consequences

- **Building:** a Linux build with a window needs a C compiler, as before (the GPU's library, GLFW), and no package of fontconfig. Cross-building one from a Mac needs a C compiler for Linux, as before. `CGO_ENABLED=0` builds `ui/internal/fonts` for servers and for the browser with no C in it, so 0081's reason holds.
- **A released archive** on a machine without the library starts and draws, in the fixed order: light was built with this and run on Linux with the library taken away.
- **Time:** a page of 22 languages has all its fonts some 30 ms later the first time on GitHub's Linux, 90 ms after it was made and not 60, off the frame; its first layout and those after take as long as before.
- The font of a letter now depends on the machine's fontconfig rules, as in Chrome.
