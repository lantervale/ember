# What holds ui/css together

Status: **measured** ([ember#888](https://github.com/lantervale/ember/issues/888), part of [ember#867](https://github.com/lantervale/ember/issues/867)), on ember main `d23a4170`, with the selectors moved out ([ember#892](https://github.com/lantervale/ember/issues/892)), and light's main beside it, 23 December 2026. The tables are facts of that day; the homes are those of [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md).

`tools/cssmap` reads the syntax and the types of `ui/css`, tests apart, and writes every table of this page. **doc-writer runs it, with each update of the diagrams. No other pull request changes this page**, which may be behind `main` until then: nothing compares the two.

```sh
go run ./tools/cssmap -w -users light=../light
```

The home of each file is a table by hand, `tools/cssmap/homes.go`: a file is listed where most of it goes. Whatever names `Token` or `Component` goes to `css`, from any file. **No pull request that adds, renames or removes a file of `ui/css` touches that table.** A new file is *unplaced* and an old name is *gone*: the tool warns of both, nothing fails, and doc-writer puts them right with the next measure. To see today's numbers without writing them, run the command without `-w`.

## What it says

- **By files, the package is one block; by declarations, it is not.** Nearly every file reaches every other, but the circles of declarations are few, and most are a type whose methods are spread over files. Go keeps a method in the package of its type, so that is what binds.
- **`ctx` is the first to break.** It carries the tokens of a value and the style being computed, and its methods read, resolve and store all at once. `parser`, `Declaration` and `Sheet` come next: the parser and the engine share them. `Transitions` and `restyler` are large but almost wholly the engine's: they can move whole once `ctx` is apart.
- **The engine names what 0299 puts above it.** `ui/internal` imports nothing above it, yet the cascade and the animations work on `Declaration`, `Sheet`, `Rule` and `Media`. The record settles it: those types are defined under `ui/internal`, and `ui/style`, `ui/selector` and `ui/media` give them their public names.
- **The selectors have left.** Their types and their matching are in `ui/internal/selectors`, and the two circles they were in are gone. `ui/css` keeps their parser, their CSSOM text and two aliases, `Selector` and `Specificity`: the engine's files still name the first, and can name `selectors.Selector` instead. The lists of what a pseudo-element takes stand in `pseudo.go` beside the parser's table, and the cascade asks them: they go with the property table.
- **The language names what it cannot import.** `css` is outside `ui`, so it cannot see `ui/internal`, and most of its files import today's `ui/internal/computed` for the computed style. `Dim` is the engine name it uses most: the maths of a value needs a public home in `ui/style`.
- **Six files can go today** without a change: they are listed below. The others wait for a knot.

## The files by home

Token-free is the guard's list (`withoutcss_test.go`). Of the others, *readers* never name the engine (`Computed`, `Node`, `ctx`, `measures`, `restyler`, `Transitions`), *engine, token leak* name it in every declaration that holds a token, and *both* are phase 3's splits.

<!-- cssmap: homes -->

| Home | Files | Lines | Token-free | Readers | Engine, token leak | Both |
|---|---|---|---|---|---|---|
| `css` | 179 | 33824 | 52 | 77 | 3 | 47 |
| `ui/internal` | 73 | 17600 | 55 | 2 | 6 | 10 |
| `ui/style` | 3 | 932 | 2 | 0 | 0 | 1 |
| `ui/selector` | 0 | 0 | 0 | 0 | 0 | 0 |
| `ui/media` | 1 | 122 | 0 | 1 | 0 | 0 |
| `ui/font` | 0 | 0 | 0 | 0 | 0 | 0 |
| `html` | 2 | 650 | 2 | 0 | 0 | 0 |

<!-- end -->

The files `homes.go` does not place yet. What they hold is left out of the crossings and of the knots' homes, unless it names a token, which goes to `css` from any file.

<!-- cssmap: unplaced -->

None.

<!-- end -->

The token-free files of `css` write values back as text: they hold no token, and 0299 gives them to the language all the same.

## What crosses, home by home

Each time a declaration names one of another home. A constant is left out here and below: each home can have its own.

<!-- cssmap: edges -->

| From | To | 0299 allows it | Times | What is named, the most first |
|---|---|---|---|---|
| `ui/internal` | `css` | no | 653 | `ctx`, `prop`, `describedFlagged`, `one`, `describedFlagged.prop`, `Dim`, `Media`, `specifiedLength` and 203 more |
| `css` | `ui/internal` | no | 587 | `interp`, `shorthands`, `Transitions`, `same`, `colourExpr`, `lerpf`, `specifiedImage`, `ctx.units` and 287 more |
| `ui/internal` | `ui/style` | no | 96 | `Declaration`, `Sheet`, `newRegistry`, `registry.get`, `registration`, `registration.current`, `registry`, `PropertyDefinition` and 3 more |
| `ui/style` | `css` | no | 34 | `Color`, `Warning`, `ctx`, `customFunction`, `rgbText`, `Dim`, `Media`, `Tokenize` and 19 more |
| `ui/internal` | `ui/selector` | no | 8 | `Selector`, `Specificity` |
| `ui/internal` | `html` | no | 7 | `Default`, `BrowserDefault`, `hintSource`, `hintedBelow` |
| `ui/media` | `css` | no | 6 | `Media`, `Dim`, `Units`, `relUnit` |
| `css` | `html` | no | 5 | `cssString`, `hints` |
| `html` | `css` | no | 3 | `ParseInline`, `isHex`, `named` |
| `ui/internal` | `ui/media` | no | 1 | `initialUnits` |
| `css` | `ui/style` | yes | 111 | `Declaration`, `Sheet`, `cssWide`, `syntax`, `parseSyntax`, `registration`, `syntaxKind`, `cssNum` and 14 more |
| `css` | `ui/selector` | yes | 14 | `Selector` |
| `ui/style` | `ui/internal` | yes | 4 | `ctx.units`, `initialStyle`, `measures`, `takesDeclared` |
| `css` | `ui/media` | yes | 3 | `MediaQueries`, `Sizes`, `sourceSize` |
| `ui/media` | `ui/internal` | yes | 2 | `matches`, `viewportSubject` |
| `ui/style` | `ui/selector` | yes | 2 | `Selector` |
| `html` | `ui/style` | yes | 1 | `Declaration` |

<!-- end -->

## Each file

*Leaves it* counts the declarations that go to another home than the file's: those that hold a token in a file of the engine, and the few 0299 names. *What stops the rest* tells, for those that stay, the types whose methods would part from them, the files they name in a home theirs may not import, and the internal packages a home outside `ui` cannot.

<!-- cssmap: files -->

| File | Lines | Goes to | Holds | Leaves it | What stops the rest |
|---|---|---|---|---|---|
| `align` | 219 | `css` | both |  | → `ui/internal`: compute, properties; imports `computed` |
| `alignfamily` | 23 | `ui/internal` | engine, token leak | 1 of 1 |  |
| `ancestors` | 143 | `ui/internal` | token-free |  | → `ui/selector`: selector |
| `anchor` | 99 | `css` | readers |  | imports `computed`, `values` |
| `anchorarea` | 223 | `css` | readers |  |  |
| `anchormoving` | 170 | `css` | both |  | → `ui/internal`: positionfamily; imports `computed` |
| `anchorprops` | 182 | `css` | readers |  | → `ui/internal`: namesfamily, positionfamily; imports `computed` |
| `animations` | 663 | `ui/internal` | token-free |  | methods of `prop`; → `css`: compute; → `ui/style`: declaration, property |
| `anplusb` | 98 | `css` | readers |  |  |
| `aspectratio` | 90 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `backgroundposition` | 128 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `baselines` | 64 | `css` | token-free |  | → `ui/internal`: interpolate; imports `computed` |
| `borderimage` | 25 | `css` | token-free |  | imports `computed` |
| `bordershape` | 113 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `bordersides` | 68 | `ui/internal` | both | 1 of 5 | methods of `ctx`; → `css`: bordersides, compute, described, elementfamily, flagged, readelement |
| `boxshadow` | 32 | `css` | token-free |  | imports `computed` |
| `calcsize` | 285 | `css` | both |  | → `ui/internal`: compute, interpolate; imports `computed`, `values` |
| `calcsizemoving` | 36 | `css` | token-free |  | imports `computed` |
| `cascade` | 954 | `ui/internal` | token-free |  | → `css`: compute, declaration; → `ui/style`: declaration, sheet; → `ui/selector`: selector |
| `clip` | 65 | `css` | readers |  | → `ui/internal`: interpolate; imports `computed` |
| `clipmargin` | 104 | `css` | both |  | → `ui/internal`: interpolate, restfamily; imports `computed` |
| `clipmask` | 85 | `css` | token-free |  | imports `computed` |
| `clippath` | 335 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `clipref` | 179 | `css` | both |  | imports `dom` |
| `colorlayers` | 33 | `css` | readers |  | imports `blend` |
| `colors` | 335 | `css` | readers |  | → `ui/internal`: colourexpr; imports `values` |
| `colourexpr` | 33 | `ui/internal` | token-free |  |  |
| `colourfamily` | 282 | `ui/internal` | both | 6 of 14 | methods of `ctx`; → `css`: colourfamily, compute, described, values |
| `colourread` | 469 | `css` | readers |  | → `ui/internal`: colourexpr; imports `values` |
| `colourvalue` | 19 | `ui/internal` | token-free |  |  |
| `columnwrap` | 21 | `css` | token-free |  | imports `computed` |
| `compute` | 3515 | `ui/internal` | both | 31 of 179 | methods of `ctx`, `prop`; → `css`: colourfamily, compute, declaration, decoration, described, features, flagged, grammar, keywordfamily, late, media, overlay, parse, plainfamily, taint, token, typedtext, values; → `ui/style`: declaration, property, sheet; → `html`: default, hints |
| `computedmath` | 214 | `css` | engine, token leak |  | → `ui/internal`: compute; imports `computed`, `values` |
| `conditionreader` | 117 | `ui/internal` | token-free |  | → `css`: media, stylerange, values; → `ui/media`: sizes |
| `container` | 124 | `css` | readers |  | → `ui/internal`: conditionreader; imports `conditions`, `values` |
| `containerstate` | 235 | `ui/internal` | token-free |  | → `css`: values; → `ui/style`: sheet |
| `containintrinsic` | 128 | `css` | both |  | → `ui/internal`: interpolate, restfamily; imports `computed` |
| `containment` | 134 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `content` | 204 | `css` | both |  | → `ui/internal`: contentfamily, namesfamily; imports `computed`, `dom` |
| `contentdeclared` | 111 | `css` | token-free |  | → `ui/internal`: contentfamily; → `html`: hints; imports `computed` |
| `contentfamily` | 125 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, contentdeclared, described, flagged, plainfamily, readcontent |
| `contentvisibility` | 59 | `css` | token-free |  | → `ui/internal`: compute, interpolate; imports `computed` |
| `contrastcolor` | 26 | `css` | readers |  |  |
| `controlparts` | 151 | `ui/internal` | token-free |  |  |
| `cornerfamily` | 59 | `ui/internal` | both | 1 of 4 | methods of `ctx`; → `css`: compute, cornerfamily, cornershape, described, elementfamily, values |
| `cornershape` | 176 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `cornershorthands` | 231 | `css` | readers |  | → `ui/internal`: properties |
| `counterlonghand` | 61 | `css` | readers |  | imports `computed` |
| `counters` | 394 | `ui/internal` | token-free |  |  |
| `counterstyle` | 365 | `css` | readers |  | imports `computed`, `counterstyles`, `rules`, `values` |
| `counterstyleset` | 74 | `ui/internal` | token-free |  | → `css`: counterstyle, media, parse; → `ui/style`: sheet |
| `crossfade` | 86 | `css` | readers |  | imports `values` |
| `cssom` | 172 | `css` | readers |  | → `ui/internal`: logical, properties; imports `rules` |
| `cursor` | 99 | `css` | readers |  |  |
| `cycles` | 84 | `ui/internal` | both | 3 of 5 | methods of `ctx`; → `css`: compute, declaration, grammar |
| `declaration` | 234 | `css` | readers | 1 of 17 | → `ui/internal`: logical, properties; imports `rules` |
| `declared` | 435 | `css` | both |  | methods of `Transitions`; → `ui/internal`: properties, transitions; imports `computed`, `dom`, `rules`, `selectors`, `values` |
| `decode` | 81 | `css` | token-free |  |  |
| `decoration` | 204 | `css` | both |  | imports `computed`, `selectors` |
| `default` | 33 | `html` | token-free |  | imports `agent` |
| `deferredcolour` | 333 | `css` | readers |  | imports `computed`, `values` |
| `definitions` | 99 | `css` | token-free |  | → `ui/internal`: conditionreader; imports `rules` |
| `described` | 144 | `ui/internal` | both | 5 of 6 | → `css`: calcsize, compute, described |
| `discretemoving` | 188 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `displayfamily` | 77 | `ui/internal` | token-free |  | → `css`: compute, described, flagged, readdisplay |
| `elementfamily` | 30 | `ui/internal` | engine, token leak | 2 of 2 |  |
| `emphasis` | 151 | `css` | both |  | imports `computed` |
| `expand` | 902 | `css` | readers |  | → `ui/internal`: properties |
| `fadesource` | 61 | `css` | token-free |  | → `ui/internal`: gradientdraw, imagefamily; imports `computed`, `values` |
| `families` | 33 | `css` | readers |  | imports `computed` |
| `features` | 151 | `css` | readers |  | imports `computed`, `fontfaces` |
| `filtertext` | 76 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `firsts` | 383 | `ui/internal` | token-free |  | → `css`: compute, content, initialletter |
| `flagged` | 81 | `ui/internal` | engine, token leak | 3 of 3 |  |
| `flexmoving` | 32 | `css` | token-free |  | imports `computed` |
| `flexwrap` | 108 | `css` | readers |  | imports `computed` |
| `fontface` | 419 | `css` | readers |  | imports `computed`, `fontfaces`, `rules` |
| `fontfacerules` | 49 | `ui/internal` | token-free |  | → `ui/style`: sheet |
| `fontmoving` | 48 | `css` | token-free |  | imports `computed` |
| `fontpalette` | 151 | `css` | readers |  | imports `fontfaces`, `rules` |
| `fontshorthand` | 114 | `css` | readers |  |  |
| `fontsizeadjust` | 128 | `css` | both |  | → `ui/internal`: interpolate, measures; imports `computed`, `conditions` |
| `fontstretch` | 14 | `css` | token-free |  | imports `computed` |
| `fontstyle` | 133 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `fontsynthesis` | 142 | `css` | both |  | imports `computed` |
| `fontvariations` | 65 | `css` | token-free |  | → `ui/internal`: interpolate; → `html`: hints; imports `computed` |
| `fontweight` | 12 | `css` | token-free |  | imports `computed` |
| `function` | 348 | `css` | both |  | methods of `registry`; → `ui/internal`: conditionreader; imports `conditions` |
| `gapmoving` | 28 | `css` | token-free |  | imports `computed` |
| `gaprules` | 241 | `css` | readers |  | imports `computed` |
| `generated` | 379 | `ui/internal` | token-free |  | → `css`: compute, content, overlay |
| `gradient` | 391 | `css` | both |  | → `ui/internal`: compute, gradientdraw; imports `computed`, `values` |
| `gradientdraw` | 230 | `ui/internal` | token-free |  | → `css`: colors |
| `gradientmethod` | 210 | `css` | readers |  | → `ui/internal`: imagevalue; imports `computed`, `values` |
| `grammar` | 1654 | `css` | readers |  | → `ui/internal`: logical, properties; imports `values` |
| `gridareas` | 273 | `css` | readers |  | imports `computed` |
| `gridlanes` | 115 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `gridtemplatedeclared` | 101 | `css` | token-free |  | imports `computed` |
| `gridtemplatefamily` | 93 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, flagged, gridtemplatedeclared, plainfamily, readtracks |
| `hints` | 617 | `html` | token-free |  | → `css`: named, parse, token; imports `dom`, `selectors` |
| `hyphenation` | 136 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `imagedeclared` | 35 | `css` | token-free |  | → `ui/internal`: imagevalue; imports `values` |
| `imagefamily` | 257 | `ui/internal` | engine, token leak | 1 of 12 | methods of `ctx`; → `css`: colors, compute, fadesource, imagefamily, imagetext, readimage |
| `imagefunction` | 159 | `css` | both |  | imports `computed` |
| `imagesourcefamily` | 160 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, elementfamily, fadesource, flagged, imagetext, readimageslice |
| `imagetext` | 355 | `css` | token-free |  | → `ui/internal`: colourexpr, colourfamily, colourvalue, compute, imagevalue, interpolate, resolveelement, resolvefilter, resolvelength; imports `computed`, `rules`, `values` |
| `imagevalue` | 28 | `ui/internal` | token-free |  |  |
| `import` | 266 | `css` | readers |  | → `ui/internal`: counterstyleset, fontfacerules, keyframesrules; imports `rules` |
| `individualtransforms` | 80 | `css` | token-free |  | imports `computed` |
| `inheritedcustoms` | 40 | `ui/internal` | token-free |  | methods of `registry`; → `ui/style`: property |
| `initialletter` | 114 | `css` | both |  | methods of `restyler`; → `ui/internal`: compute, measures; imports `computed`, `conditions` |
| `inspect` | 1019 | `css` | both |  | methods of `Transitions`, `measures`; → `ui/internal`: animations, cascade, compute, generated, logical, measures, properties, resolveelement, transitions; → `html`: hints; imports `computed`, `conditions`, `dom`, `rules`, `selectors`, `values` |
| `interactivity` | 20 | `css` | token-free |  | imports `computed` |
| `interpolate` | 1090 | `ui/internal` | token-free |  | methods of `prop`; → `css`: clippath, compute, moving, shapefunc |
| `join` | 199 | `css` | readers |  | → `ui/internal`: counterstyleset, fontfacerules, keyframesrules; imports `conditions`, `rules` |
| `justification` | 39 | `css` | both |  | imports `computed` |
| `keyframesrules` | 23 | `ui/internal` | token-free |  |  |
| `keywordfamily` | 43 | `ui/internal` | engine, token leak | 1 of 2 |  |
| `keywords` | 192 | `css` | token-free |  |  |
| `late` | 389 | `css` | both |  | imports `dom`, `rules` |
| `laterandom` | 57 | `css` | readers |  |  |
| `layersfamily` | 187 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: backgroundposition, compute, imagefamily, readlayers, readlength, webkitmask |
| `layerstext` | 49 | `css` | token-free |  | → `ui/internal`: layersfamily; imports `computed` |
| `legacygradient` | 128 | `css` | readers |  |  |
| `lengthfamily` | 20 | `ui/internal` | token-free |  | → `css`: compute, described, readlength |
| `linebreak` | 42 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute |
| `logical` | 205 | `ui/internal` | token-free |  | → `ui/style`: declaration |
| `maskborder` | 129 | `css` | token-free |  | imports `computed` |
| `math` | 439 | `css` | both |  | imports `computed`, `values` |
| `measures` | 191 | `ui/internal` | engine, token leak | 1 of 11 | → `css`: media, values; → `ui/style`: property |
| `media` | 494 | `css` | readers |  | → `ui/internal`: conditionreader; imports `conditions`, `values` |
| `mediarules` | 56 | `ui/internal` | token-free |  | → `css`: media; → `ui/style`: sheet |
| `motion` | 207 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `moving` | 179 | `css` | engine, token leak |  | methods of `Transitions`; → `ui/internal`: animations, compute, transitions; imports `computed`, `dom` |
| `movingborders` | 49 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `movingcolours` | 91 | `css` | token-free |  | imports `computed`, `values` |
| `movingimages` | 32 | `css` | token-free |  | imports `computed` |
| `movingoutline` | 15 | `css` | token-free |  | imports `computed` |
| `named` | 156 | `css` | token-free |  |  |
| `namesfamily` | 149 | `ui/internal` | token-free |  | → `css`: compute, described, flagged, readnames |
| `nesting` | 153 | `css` | readers |  | imports `selectors` |
| `objectviewbox` | 121 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `opticalsizing` | 16 | `css` | token-free |  | imports `computed` |
| `origins` | 53 | `css` | token-free |  | → `ui/internal`: interpolate; imports `computed` |
| `overlay` | 57 | `css` | token-free |  | → `ui/internal`: compute; imports `computed`, `dom` |
| `palettemix` | 302 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `parse` | 1167 | `css` | readers |  | → `ui/internal`: animations, properties; imports `conditions`, `fontfaces`, `rules`, `selectors` |
| `pathdata` | 77 | `ui/internal` | token-free |  | → `css`: moving |
| `pathshape` | 137 | `ui/internal` | token-free |  |  |
| `plainfamily` | 63 | `ui/internal` | both | 4 of 4 |  |
| `positionfamily` | 247 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, described, flagged, overlay, readposition |
| `positiontry` | 229 | `ui/internal` | both | 3 of 12 | methods of `ctx`; → `css`: compute, declaration, grammar, positiontry; → `ui/style`: declaration |
| `properties` | 499 | `ui/internal` | token-free |  | → `css`: variant |
| `property` | 800 | `ui/style` | both | 11 of 38 | methods of `ctx`; → `css`: compute, definitions, expand, function, grammar, media, parse, property, token, values |
| `pseudo` | 373 | `css` | readers | 3 of 28 | imports `selectors` |
| `radius` | 130 | `css` | readers |  | → `ui/internal`: logical, properties |
| `random` | 548 | `css` | both |  | → `ui/internal`: compute; imports `selectors`, `values` |
| `readalign` | 42 | `css` | readers |  | imports `computed` |
| `readcontent` | 165 | `css` | readers |  | → `ui/internal`: contentfamily, imagevalue; imports `computed` |
| `readdisplay` | 65 | `css` | readers |  | imports `computed`, `values` |
| `readelement` | 484 | `css` | readers |  | → `ui/internal`: compute, imagevalue; → `html`: hints; imports `computed`, `values` |
| `readfilter` | 82 | `css` | readers |  | → `ui/internal`: compute; imports `computed`, `values` |
| `readimage` | 267 | `css` | readers |  | → `ui/internal`: imagevalue; imports `computed`, `values` |
| `readimageslice` | 65 | `css` | both |  | → `ui/internal`: imagevalue; imports `computed`, `values` |
| `readlayers` | 99 | `css` | both |  | → `ui/internal`: interpolate, layersfamily; imports `computed` |
| `readlength` | 77 | `css` | readers |  | imports `computed`, `values` |
| `readnames` | 74 | `css` | readers |  | → `ui/internal`: namesfamily; imports `computed` |
| `readoffsets` | 217 | `css` | readers |  | imports `computed` |
| `readposition` | 139 | `css` | readers |  | → `ui/internal`: positionfamily; imports `computed` |
| `readscrollbar` | 28 | `css` | readers |  | → `ui/internal`: scrollbarfamily |
| `readshadow` | 57 | `css` | readers |  | → `ui/internal`: colourvalue; imports `values` |
| `readshape` | 667 | `css` | readers |  | imports `computed`, `outline`, `values` |
| `readshapecommands` | 272 | `css` | readers |  | imports `computed` |
| `readsnap` | 44 | `css` | readers |  | → `ui/internal`: snapfamily; imports `computed` |
| `readtext` | 152 | `css` | readers |  | → `ui/internal`: compute, textfamily; imports `computed`, `values` |
| `readtimes` | 216 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `readtracks` | 217 | `css` | readers |  | imports `computed`, `values` |
| `readtransform` | 120 | `css` | readers |  |  |
| `readwhitespace` | 29 | `css` | readers |  | imports `computed` |
| `refusedvalue` | 145 | `css` | token-free |  | imports `computed`, `rules`, `values` |
| `relativespecified` | 72 | `css` | readers |  | imports `values` |
| `resolveelement` | 367 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: clippath, compute, fontsizeadjust, hyphenation, readelement, readlength, values |
| `resolvefilter` | 62 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, readfilter, values |
| `resolvelength` | 88 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: calcsize, compute, readlength |
| `resolveshadow` | 45 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, readshadow |
| `resolveshape` | 195 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: clipref, compute, readlength, readoffsets, readshape, readshapecommands |
| `resolvetracks` | 81 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, readtracks |
| `resolvetransform` | 176 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, grammar, readtransform |
| `restfamily` | 418 | `ui/internal` | both | 10 of 35 | methods of `ctx`; → `css`: compute, described, flagged, origins, readelement, readlength, restfamily |
| `rotate3d` | 143 | `ui/internal` | token-free |  |  |
| `rulefamily` | 155 | `ui/internal` | both | 2 of 10 | methods of `ctx`; → `css`: colourfamily, compute, described, elementfamily, readelement, readlength, rulelists, values |
| `ruleinsets` | 197 | `css` | both |  | → `ui/internal`: interpolate, rulefamily; imports `computed` |
| `rulelists` | 269 | `css` | engine, token leak |  | → `ui/internal`: interpolate, measures, rulefamily; imports `computed` |
| `runningtransitions` | 68 | `ui/internal` | token-free |  |  |
| `scheme` | 204 | `css` | readers |  | imports `computed`, `values` |
| `scope` | 79 | `ui/internal` | readers | 2 of 2 |  |
| `scripted` | 156 | `ui/internal` | token-free |  | → `css`: parse, readtimes |
| `scrollbar` | 204 | `ui/internal` | token-free |  | → `css`: compute; → `ui/style`: declaration |
| `scrollbarfamily` | 78 | `ui/internal` | token-free |  | → `css`: compute, described, flagged, readscrollbar |
| `scrollstate` | 75 | `css` | readers |  | imports `conditions` |
| `selector` | 852 | `css` | readers | 2 of 46 | imports `rules`, `selectors` |
| `shapefunc` | 193 | `css` | token-free |  | → `ui/internal`: interpolate; imports `computed` |
| `shapeoutside` | 55 | `css` | both |  | imports `computed` |
| `shapespecified` | 278 | `css` | readers |  |  |
| `sheet` | 11 | `ui/style` | token-free |  |  |
| `sheetchange` | 239 | `ui/internal` | token-free |  | → `ui/style`: sheet; → `ui/selector`: selector |
| `sheetof` | 121 | `ui/style` | token-free |  | → `css`: declaration, parse, refusedvalue, selector |
| `sheettext` | 318 | `css` | token-free |  | imports `conditions`, `rules` |
| `shorthandtext` | 98 | `css` | token-free |  | methods of `Transitions`; → `ui/internal`: logical, properties, transitions; imports `dom` |
| `shorthandtext_grid` | 250 | `css` | token-free |  | → `ui/internal`: properties |
| `sizes` | 122 | `ui/media` | readers | 3 of 9 | → `css`: media, values |
| `sizetext` | 32 | `css` | token-free |  | imports `computed` |
| `snap` | 54 | `css` | token-free |  | → `ui/internal`: compute, interpolate, snapfamily; imports `computed` |
| `snapfamily` | 76 | `ui/internal` | token-free |  | → `css`: compute, flagged, readsnap |
| `spacingmoving` | 30 | `css` | token-free |  | imports `computed` |
| `specified_align` | 49 | `css` | readers |  | → `ui/internal`: properties |
| `specified_anchor` | 35 | `css` | readers |  |  |
| `specified_fonts` | 4 | `css` | token-free |  |  |
| `specified_gaprules` | 94 | `css` | readers |  | → `ui/internal`: properties |
| `specified_gridflex` | 262 | `css` | readers |  | → `ui/internal`: properties |
| `specified_gridtemplate` | 134 | `css` | readers |  |  |
| `specifiedcolours` | 123 | `css` | readers |  | imports `values` |
| `specifiedmath` | 642 | `css` | readers |  | imports `computed` |
| `specifiedmix` | 107 | `css` | readers |  |  |
| `stillkeyword` | 15 | `ui/internal` | token-free |  | → `css`: compute, described, keywordfamily |
| `stylecache` | 329 | `ui/internal` | token-free |  | → `css`: compute, overlay; → `ui/style`: declaration, sheet |
| `stylerange` | 216 | `css` | both |  | methods of `conditionReader`; → `ui/internal`: compute, conditionreader; imports `computed`, `values` |
| `subcache` | 150 | `css` | both |  | → `ui/internal`: varscache; imports `computed`, `rules` |
| `substitute` | 481 | `css` | both |  | → `ui/internal`: compute, conditionreader, properties; imports `dom` |
| `symbols` | 82 | `css` | readers |  | imports `computed`, `counterstyles` |
| `systemfonts` | 68 | `css` | readers |  |  |
| `taint` | 108 | `css` | both |  |  |
| `textdeclared` | 87 | `css` | token-free |  | → `ui/internal`: textfamily; imports `computed`, `values` |
| `textfamily` | 307 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: colourfamily, compute, described, flagged, fontstyle, fontsynthesis, readtext, textindent |
| `textindent` | 130 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `textmoving` | 40 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `textshadow` | 24 | `css` | token-free |  | imports `computed` |
| `texttransform` | 85 | `css` | both |  | imports `computed` |
| `textwrap` | 148 | `css` | both |  | → `ui/internal`: compute, interpolate, namesfamily, whitespacefamily; imports `computed` |
| `timesfamily` | 199 | `ui/internal` | token-free |  | → `css`: compute, readtimes; → `ui/style`: declaration |
| `timestext` | 61 | `css` | token-free |  | imports `computed` |
| `token` | 514 | `css` | readers |  | imports `rules` |
| `tracksmoving` | 139 | `css` | token-free |  | imports `computed` |
| `transform3d` | 164 | `ui/internal` | readers | 1 of 21 | → `css`: grammar |
| `transformlist` | 64 | `css` | token-free |  | → `ui/internal`: transform3d; imports `computed` |
| `transitionevents` | 82 | `ui/internal` | token-free |  |  |
| `transitions` | 1278 | `ui/internal` | token-free |  | → `css`: definitions, inspect, media, parse, taint; → `ui/style`: property, sheet |
| `typedtext` | 654 | `css` | token-free |  | → `ui/internal`: colourexpr, colourvalue, compute, imagevalue, keywordfamily, layersfamily, restfamily; imports `computed`, `values` |
| `unmatrix` | 242 | `ui/internal` | token-free |  |  |
| `urlparam` | 100 | `css` | readers |  |  |
| `values` | 347 | `css` | readers |  | imports `computed`, `values` |
| `variant` | 161 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `varscache` | 146 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, subcache; → `ui/style`: declaration, property |
| `vendors` | 395 | `css` | readers |  |  |
| `webkitmask` | 217 | `css` | readers |  | imports `computed` |
| `whitespacefamily` | 60 | `ui/internal` | token-free |  | → `css`: compute, described, flagged, readwhitespace |
| `whitespacetrim` | 181 | `css` | both |  | imports `computed` |
| `zindexmoving` | 19 | `css` | token-free |  | imports `computed` |

<!-- end -->

## The property table

Each entry of `props`, by what builds it, under the file of the function that reads its value; one that reads in place is under the file it is written in. An entry with readers in two files counts in both, one written in a loop counts once.

<!-- cssmap: rows -->

| File of the reader | Entries, by what builds them |
|---|---|
| `aspectratio` | `plain` 1 |
| `bordershape` | `onElement` 1 |
| `bordersides` | `onElement` 1 |
| `clip` | `onElement` 1 |
| `clippath` | `onElement` 1 |
| `compute` | `alignField` 1, `autoColor` 2, `colorField` 1, `currentField` 5, `gapField` 2, `justifyContentField` 1, `keyword` 40, `lengthField` 10, `onElement` 27, `plain` 21, `ruleColourList` 2, `ruleInsetField` 1, `ruleWidthList` 2, `selfAlignField` 4, `sizeProp` 6, `stillKeyword` 3, `templateTracks` 2, `variantProp` 5 |
| `containment` | `plain` 1 |
| `content` | `countersProp` 3 |
| `contentvisibility` | `keyword` 1 |
| `cornerfamily` | `onElement` 1 |
| `decoration` | `plain` 2 |
| `emphasis` | `plain` 1 |
| `families` | `plain` 1 |
| `features` | `plain` 1 |
| `flexwrap` | `plain` 1 |
| `fontface` | `plain` 1 |
| `gridareas` | `plain` 1 |
| `gridlanes` | `plain` 1 |
| `imagesourcefamily` | `sliceProp` 3 |
| `initialletter` | `plain` 1 |
| `justification` | `plain` 6 |
| `layersfamily` | `sizeLayers` 2, `tilingLayers` 2, `wordLayers` 8, `xLayers` 2, `yLayers` 2 |
| `motion` | `onElement` 2 |
| `objectviewbox` | `onElement` 1 |
| `palettemix` | `plain` 1 |
| `readelement` | `onElement` 13 |
| `readfilter` | `onElement` 2 |
| `readimage` | `describedLayers` 2 |
| `readimageslice` | `onElement` 1 |
| `readoffsets` | `onElement` 2 |
| `readshadow` | `onElement` 2 |
| `readtext` | `plain` 1 |
| `readtracks` | `onElement` 8 |
| `readtransform` | `onElement` 4 |
| `restfamily` | `onElement` 4 |
| `scheme` | `plain` 1 |
| `shapeoutside` | `onElement` 1 |
| `snap` | `keyword` 2, `plain` 2 |
| `texttransform` | `plain` 1 |
| `textwrap` | `keyword` 7 |
| `timesfamily` | `describedTimes` 14 |
| `whitespacetrim` | `plain` 1 |

<!-- end -->

These entries set a flag beside their value, so one typed value has to stand for both. Those a builder makes do too, inside it, and the count below leaves them out:

- `currentField`, for `currentcolor`: `column-rule-color`, `row-rule-color`, `-webkit-text-stroke-color`, `text-decoration-color`, `text-emphasis-color`, `outline-color` and the four `border-*-color`.
- `autoColor`, for `auto`: `accent-color`, `caret-color`.
- `templateTracks`, for `subgrid`: `grid-template-columns`, `grid-template-rows`.

`list-style-image` sets two values and no flag.

<!-- cssmap: flags -->

0 of 253 entries: .

<!-- end -->

## The names others use

A method goes with its type and is not listed. The game uses none.

<!-- cssmap: names -->

| Name | Goes to | Named by |
|---|---|---|
| `Agent` | `css` | `css`, `light/internal/devtools/inspector` |
| `AnimationCancel` | `ui/internal` | `ui` |
| `AnimationEnd` | `ui/internal` | `ui` |
| `AnimationIteration` | `ui/internal` | `ui` |
| `AnimationStart` | `ui/internal` | `ui` |
| `Author` | `css` | `css`, `light/internal/devtools/inspector` |
| `Browser` | `css` | `css`, `light/internal/dom`, `ui` |
| `BrowserDefault` | `html` | `ui/export` |
| `Declaration` | `ui/style` | `css` |
| `Declared` | `css` | `ui` |
| `DeclaredLonghands` | `css` | `css` |
| `Decode` | `css` | `ui`, `ui/internal/reftest` |
| `Default` | `html` | `ui/export` |
| `DefaultImages` | `html` | `ui` |
| `FontFaceRanks` | `ui/internal` | `ui` |
| `FontFamily` | `css` | `ui` |
| `From` | `css` | `ui` |
| `Hint` | `css` | `css`, `light/internal/devtools/inspector` |
| `Imports` | `css` | `ui` |
| `Inline` | `css` | `css`, `light/internal/devtools/inspector` |
| `Join` | `css` | `ui` |
| `Load` | `css` | `ui` |
| `Longhand` | `css` | `css` |
| `LonghandsOf` | `css` | `css` |
| `Match` | `css` | `css`, `light/internal/devtools/inspector`, `ui` |
| `MatchedDeclaration` | `css` | `css` |
| `Media` | `css` | `css`, `ui`, `ui/internal/assets`, `ui/internal/chrome` |
| `MediaQueries` | `ui/media` | `css` |
| `NewTransitions` | `ui/internal` | `ui` |
| `Origin` | `css` | `css` |
| `Parse` | `css` | `css`, `light/internal/dom`, `ui`, `ui/internal/sheettest` |
| `ParseFades` | `css` | `ui` |
| `ParseInline` | `css` | `css`, `light/internal/dom`, `ui/kit` |
| `ParseMediaQueries` | `css` | `css`, `ui` |
| `ParseOption` | `css` | `css`, `ui` |
| `ParseRules` | `css` | `ui` |
| `ParseSelectors` | `css` | `css`, `light/internal/dom` |
| `ParseSizes` | `css` | `ui` |
| `Prepare` | `ui/style` | `ui` |
| `Property` | `css` | `css`, `ui` |
| `PropertyDefinition` | `ui/style` | `css`, `ui` |
| `Refused` | `css` | `ui` |
| `RuleText` | `ui/style` | `ui/internal/sheettest` |
| `RuleWritten` | `css` | `ui` |
| `RunningTransition` | `ui/internal` | `ui` |
| `ScriptKeyframe` | `ui/internal` | `ui` |
| `ScriptTiming` | `ui/internal` | `ui` |
| `Scripted` | `ui/internal` | `ui` |
| `Selector` | `ui/selector` | `css`, `light/internal/dom` |
| `Sheet` | `ui/style` | `css`, `ui` |
| `SheetText` | `css` | `ui/export` |
| `ShorthandOf` | `css` | `css` |
| `SideShorthands` | `css` | `ui` |
| `SpecifiedOf` | `css` | `css` |
| `TransformAt` | `css` | `ui` |
| `TransitionCancel` | `ui/internal` | `ui` |
| `TransitionEnd` | `ui/internal` | `ui` |
| `TransitionRun` | `ui/internal` | `ui` |
| `TransitionStart` | `ui/internal` | `ui` |
| `Transitions` | `ui/internal` | `ui` |
| `Warning` | `css` | `css`, `ui` |
| `WithImports` | `css` | `ui` |

Named by nobody outside `ui/css`, tests apart: `AnimationEvent`, `AnimationEventKind`, `AtKeyword`, `BadString`, `BadURL`, `CDC`, `CDO`, `Colon`, `Color`, `Comma`, `Component`, `Compute`, `Delim`, `Dim`, `Dimension`, `EOF`, `FadeSource`, `Function`, `Hash`, `Ident`, `Import`, `IsFadeSource`, `Kind`, `LBrace`, `LBracket`, `LParen`, `Number`, `Percentage`, `Pos`, `RBrace`, `RBracket`, `RParen`, `RuleSource`, `SelectorError`, `Semicolon`, `SheetOf`, `Sizes`, `Specificity`, `Specified`, `String`, `Token`, `Tokenize`, `TransitionEvent`, `TransitionEventKind`, `URL`, `Units`, `Whitespace`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`.

<!-- end -->

## The files that can go today

All they hold goes to one home that may take it, and so does all they name.

<!-- cssmap: ready -->

`colourexpr.go`, `colourvalue.go`, `decode.go`, `imagevalue.go`, `keyframesrules.go`, `keywords.go`, `named.go`, `pathshape.go`, `sheet.go`

<!-- end -->

## The cycles to break first

A knot is a group of declarations that name each other in a circle, a type and its methods being one: none can leave without the rest. These cross homes, so the cut waits for them. The last column gives, in order, the types whose methods should become functions, or go to a second type, and the size of the largest knot after each.

<!-- cssmap: knots -->

| Declarations | Files | Homes | Types to part from their methods, and the largest knot then left |
|---|---|---|---|
| 530 | `align`, `alignfamily`, `anchorprops`, `animations`, `aspectratio`, `bordersides`, `calcsize`, `cascade` and 86 more | `css` 254, `ui/internal` 267, `ui/style` 9 | `ctx` 416, `parser` 287, `override` 45, `measures` 24, `registration` 18 |
| 103 | `animations`, `containerstate`, `declared`, `inspect`, `moving`, `runningtransitions`, `scripted`, `shorthandtext` and 2 more | `css` 18, `ui/internal` 85 | `Transitions` 10 |
| 89 | `compute`, `controlparts`, `counters`, `firsts`, `generated`, `initialletter`, `positiontry`, `scrollbar` and 1 more | `css` 1, `ui/internal` 88 | `restyler` 13 |

<!-- end -->

The files that reach each other, whatever their homes:

<!-- cssmap: tangles -->

| Files | Which |
|---|---|
| 224 | `align`, `alignfamily`, `ancestors`, `anchor`, `anchorarea`, `anchormoving`, `anchorprops`, `animations` and 216 more |

<!-- end -->

## The cut sets

Once the crossings above are gone, these are the files of each home that still need each other and so move in one step. A file that goes alone can move after what it names.

<!-- cssmap: sets -->

| Home | Files that go together | Files that go alone |
|---|---|---|
| `css` | **128**: align, anchor, anchorarea, anchorprops, anplusb, aspectratio, backgroundposition, baselines, bordershape, calcsize, clip, clipmargin, clippath, clipref, colorlayers, colors, colourread, computedmath, container, containintrinsic, containment, content, contrastcolor, cornershape, cornershorthands, counterlonghand, counterstyle, crossfade, cssom, cursor, declaration, declared, decoration, deferredcolour, definitions, discretemoving, emphasis, expand, fadesource, features, flexwrap, fontface, fontpalette, fontsizeadjust, fontstyle, fontsynthesis, function, gaprules, gradient, gradientmethod, grammar, gridareas, gridlanes, hyphenation, imagedeclared, imagefunction, imagetext, import, individualtransforms, initialletter, inspect, interactivity, join, justification, late, laterandom, layerstext, legacygradient, math, media, motion, moving, movingcolours, nesting, objectviewbox, palettemix, parse, pseudo, radius, random, readalign, readdisplay, readelement, readfilter, readimage, readlength, readoffsets, readposition, readshadow, readshape, readshapecommands, readtext, readtracks, relativespecified, ruleinsets, scheme, scrollstate, selector, shapefunc, shapeoutside, sheettext, shorthandtext, shorthandtext_grid, specified_anchor, specified_gridflex, specifiedcolours, specifiedmath, specifiedmix, stylerange, subcache, substitute, symbols, systemfonts, taint, textdeclared, textindent, textmoving, texttransform, textwrap, timestext, tracksmoving, typedtext, urlparam, values, variant, vendors, webkitmask, whitespacetrim | anchormoving, borderimage, boxshadow, calcsizemoving, clipmask, columnwrap, contentdeclared, contentvisibility, decode, families, filtertext, flexmoving, fontmoving, fontshorthand, fontstretch, fontvariations, fontweight, gapmoving, gridtemplatedeclared, keywords, maskborder, movingborders, movingimages, movingoutline, named, opticalsizing, origins, overlay, readcontent, readimageslice, readlayers, readnames, readscrollbar, readsnap, readtimes, readtransform, readwhitespace, refusedvalue, rulelists, shapespecified, sizetext, snap, spacingmoving, specified_align, specified_fonts, specified_gaprules, specified_gridtemplate, textshadow, token, transformlist, zindexmoving |
| `ui/internal` | **31**: animations, cascade, colourfamily, compute, conditionreader, containerstate, controlparts, counters, counterstyleset, firsts, generated, gradientdraw, interpolate, lengthfamily, measures, mediarules, pathdata, positiontry, resolveelement, resolvelength, restfamily, rotate3d, runningtransitions, scripted, scrollbar, sheetchange, stylecache, transform3d, transitionevents, transitions, unmatrix | alignfamily, ancestors, bordersides, colourexpr, colourvalue, contentfamily, cornerfamily, cycles, described, displayfamily, elementfamily, flagged, fontfacerules, gridtemplatefamily, imagefamily, imagesourcefamily, imagevalue, inheritedcustoms, keyframesrules, keywordfamily, layersfamily, linebreak, logical, namesfamily, pathshape, plainfamily, positionfamily, properties, resolvefilter, resolveshadow, resolveshape, resolvetracks, resolvetransform, rulefamily, scope, scrollbarfamily, snapfamily, stillkeyword, textfamily, timesfamily, varscache, whitespacefamily |
| `ui/style` |  | property, sheet, sheetof |
| `ui/selector` |  |  |
| `ui/media` |  | sizes |
| `ui/font` |  |  |
| `html` |  | default, hints |

<!-- end -->
