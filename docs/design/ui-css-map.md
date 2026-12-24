# What holds ui/css together

Status: **measured** ([ember#888](https://github.com/lantervale/ember/issues/888), part of [ember#867](https://github.com/lantervale/ember/issues/867)), on ember main `8377d327`, with the selectors moved out ([ember#892](https://github.com/lantervale/ember/issues/892)), and light's main beside it, 24 December 2026. The tables are facts of that day; the homes are those of [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md).

`tools/cssmap` reads the syntax and the types of `ui/css`, tests apart, and writes every table of this page. **doc-writer runs it, with each update of the diagrams. No other pull request changes this page**, which may be behind `main` until then: nothing compares the two.

```sh
go run ./tools/cssmap -w -users light=../light
```

The home of each file is a table by hand, `tools/cssmap/homes.go`: a file is listed where most of it goes. Whatever names `Token` or `Component` goes to `css`, from any file. **No pull request that adds, renames or removes a file of `ui/css` touches that table.** A new file is *unplaced* and an old name is *gone*: the tool warns of both, nothing fails, and doc-writer puts them right with the next measure. To see today's numbers without writing them, run the command without `-w`.

## What it says

- **By files, the package is one block; by declarations, it is not.** Nearly every file reaches every other, but the circles of declarations are few, and most are a type whose methods are spread over files. Go keeps a method in the package of its type, so that is what binds.
- **`ctx` is the first to break.** It carries the tokens of a value and the style being computed, and its methods read, resolve and store all at once. `parser`, `Declaration` and `Sheet` come next: the parser and the engine share them. `Transitions` and `restyler` are large but almost wholly the engine's: they can move whole once `ctx` is apart.
- **The engine names what 0299 puts above it.** `ember/internal` imports nothing above it, yet the cascade and the animations work on `Declaration`, `Sheet`, `Rule` and `Media`. The record settles it: those types are defined under `ember/internal`, and `ui/style`, `ui/selector` and `ui/media` give them their public names.
- **The selectors have left.** Their types and their matching are in `ember/internal/selectors`, and the two circles they were in are gone. `ui/css` keeps their parser, their CSSOM text and two aliases, `Selector` and `Specificity`: the engine's files still name the first, and can name `selectors.Selector` instead. The lists of what a pseudo-element takes stand in `pseudo.go` beside the parser's table, and the cascade asks them: they go with the property table.
- **The language names what it cannot import.** `css` is outside `ui`, so it cannot see `ui/internal`; it sees `ember/internal`, where the ten packages the engine and the language share now live, and most of its files import `ember/internal/computed` for the computed style. `Dim` is the engine name it uses most: the maths of a value needs a public home in `ui/style`.
- **Six files can go today** without a change: they are listed below. The others wait for a knot.

## The files by home

Token-free is the guard's list (`withoutcss_test.go`). Of the others, *readers* never name the engine (`Computed`, `Node`, `ctx`, `measures`, `restyler`, `Transitions`), *engine, token leak* name it in every declaration that holds a token, and *both* are phase 3's splits.

<!-- cssmap: homes -->

| Home | Files | Lines | Token-free | Readers | Engine, token leak | Both |
|---|---|---|---|---|---|---|
| `css` | 184 | 33827 | 52 | 86 | 4 | 42 |
| `ember/internal` | 80 | 17246 | 63 | 4 | 4 | 9 |
| `ui/style` | 3 | 911 | 2 | 0 | 0 | 1 |
| `ui/selector` | 0 | 0 | 0 | 0 | 0 | 0 |
| `ui/media` | 1 | 122 | 0 | 1 | 0 | 0 |
| `ui/font` | 0 | 0 | 0 | 0 | 0 | 0 |
| `html` | 2 | 527 | 2 | 0 | 0 | 0 |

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
| `css` | `ember/internal` | no | 652 | `shorthands`, `interp`, `Transitions`, `specifiedShape`, `same`, `colourExpr`, `lerpf`, `specifiedImage` and 311 more |
| `ember/internal` | `css` | no | 601 | `ctx`, `prop`, `reads`, `Media`, `one`, `Dim`, `colour`, `Warning` and 181 more |
| `ember/internal` | `ui/style` | no | 100 | `Declaration`, `Sheet`, `newRegistry`, `registry.get`, `registration`, `registry`, `PropertyDefinition`, `register` and 2 more |
| `ui/style` | `css` | no | 34 | `Color`, `Warning`, `customFunction`, `rgbText`, `Dim`, `Media`, `Tokenize`, `clamp01` and 20 more |
| `ember/internal` | `ui/selector` | no | 8 | `Selector`, `Specificity` |
| `ember/internal` | `html` | no | 8 | `Default`, `BrowserDefault`, `hintedBelow`, `hints`, `writtenHints` |
| `ui/media` | `css` | no | 6 | `Media`, `Dim`, `Units`, `relUnit` |
| `css` | `html` | no | 5 | `cssString`, `hints` |
| `html` | `css` | no | 3 | `ParseInline`, `appendDeclarations`, `appendTypedHints` |
| `html` | `ember/internal` | no | 2 | `inlineCache`, `inlineCache.keep` |
| `ember/internal` | `ui/media` | no | 1 | `initialUnits` |
| `css` | `ui/style` | yes | 116 | `Declaration`, `Sheet`, `cssWide`, `syntax`, `registration`, `parseSyntax`, `syntaxKind`, `cssNum` and 13 more |
| `css` | `ui/selector` | yes | 14 | `Selector` |
| `ui/style` | `ember/internal` | yes | 4 | `ctx.reader`, `initialStyle`, `measures`, `takesDeclared` |
| `css` | `ui/media` | yes | 3 | `MediaQueries`, `Sizes`, `sourceSize` |
| `ui/media` | `ember/internal` | yes | 2 | `matches`, `viewportSubject` |
| `ui/style` | `ui/selector` | yes | 2 | `Selector` |
| `html` | `ui/style` | yes | 2 | `Declaration` |

<!-- end -->

## Each file

*Leaves it* counts the declarations that go to another home than the file's: those that hold a token in a file of the engine, and the few 0299 names. *What stops the rest* tells, for those that stay, the types whose methods would part from them, the files they name in a home theirs may not import, and the internal packages a home outside `ui` cannot.

<!-- cssmap: files -->

| File | Lines | Goes to | Holds | Leaves it | What stops the rest |
|---|---|---|---|---|---|
| `align` | 219 | `css` | both |  | → `ember/internal`: alignfamily, compute, described, properties; imports `computed` |
| `alignfamily` | 22 | `ember/internal` | token-free |  | → `css`: compute |
| `ancestors` | 143 | `ember/internal` | token-free |  | → `ui/selector`: selector |
| `anchor` | 99 | `css` | readers |  | imports `computed`, `values` |
| `anchorarea` | 223 | `css` | readers |  |  |
| `anchormoving` | 170 | `css` | both |  | → `ember/internal`: positionfamily; imports `computed` |
| `anchorprops` | 182 | `css` | readers |  | → `ember/internal`: familyvalues, flagged, namesfamily, positionfamily; imports `computed`, `values` |
| `animations` | 661 | `ember/internal` | token-free |  | methods of `prop`; → `css`: compute; → `ui/style`: declaration |
| `anplusb` | 98 | `css` | readers |  |  |
| `answers` | 52 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, function, reader, substitute; → `ui/style`: property |
| `aspectratio` | 90 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `backgroundposition` | 128 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `baselines` | 64 | `css` | token-free |  | → `ember/internal`: interpolate; imports `computed` |
| `borderimage` | 25 | `css` | token-free |  | imports `computed` |
| `bordershape` | 113 | `css` | both |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `bordersides` | 59 | `ember/internal` | both | 1 of 4 | methods of `ctx`; → `css`: bordersides, compute, elementfamily, language, readelement, values |
| `boxshadow` | 32 | `css` | token-free |  | imports `computed` |
| `calcsize` | 285 | `css` | both |  | → `ember/internal`: compute, interpolate; imports `computed`, `values` |
| `calcsizemoving` | 36 | `css` | token-free |  | imports `computed` |
| `cascade` | 954 | `ember/internal` | token-free |  | → `css`: compute, declaration; → `ui/style`: declaration, sheet; → `ui/selector`: selector |
| `clip` | 65 | `css` | readers |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `clipmargin` | 104 | `css` | both |  | → `ember/internal`: interpolate, restfamily; imports `computed` |
| `clipmask` | 85 | `css` | token-free |  | imports `computed` |
| `clippath` | 335 | `css` | both |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `clipref` | 179 | `css` | both |  | imports `dom` |
| `colorlayers` | 33 | `css` | readers |  | imports `blend` |
| `colors` | 335 | `css` | readers |  | → `ember/internal`: colourexpr; imports `values` |
| `colourexpr` | 33 | `ember/internal` | token-free |  |  |
| `colourfamily` | 260 | `ember/internal` | both | 5 of 14 | methods of `ctx`, `describedColour`; → `css`: colourfamily, compute, language, latemaker, values |
| `colourread` | 469 | `css` | readers |  | → `ember/internal`: colourexpr; imports `values` |
| `colourvalue` | 19 | `ember/internal` | token-free |  |  |
| `columnwrap` | 21 | `css` | token-free |  | imports `computed` |
| `compute` | 3252 | `ember/internal` | both | 20 of 170 | methods of `ctx`, `prop`; → `css`: compute, customproperties, declaration, decoration, features, grammar, keywordfamily, language, late, media, overlay, parse, plainfamily, readlength, restfamily, token, typedhints, typedtext, values; → `ui/style`: declaration, property, sheet; → `html`: default, hints |
| `computedmath` | 214 | `css` | engine, token leak |  | → `ember/internal`: compute; imports `computed`, `values` |
| `conditionreader` | 117 | `ember/internal` | token-free |  | → `css`: media, stylerange, values; → `ui/media`: sizes |
| `container` | 124 | `css` | readers |  | → `ember/internal`: conditionreader; imports `conditions`, `values` |
| `containerstate` | 235 | `ember/internal` | token-free |  | → `css`: values; → `ui/style`: sheet |
| `containintrinsic` | 128 | `css` | both |  | → `ember/internal`: interpolate, restfamily; imports `computed` |
| `containment` | 134 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `content` | 204 | `css` | both |  | → `ember/internal`: contentfamily, namesfamily; imports `computed`, `dom` |
| `contentdeclared` | 111 | `css` | token-free |  | → `ember/internal`: contentfamily, familyvalues; → `html`: hints; imports `computed`, `values` |
| `contentfamily` | 122 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, contentdeclared, language, plainfamily, readcontent |
| `contentvisibility` | 59 | `css` | token-free |  | → `ember/internal`: compute, interpolate; imports `computed` |
| `contrastcolor` | 26 | `css` | readers |  |  |
| `controlparts` | 151 | `ember/internal` | token-free |  |  |
| `cornerfamily` | 50 | `ember/internal` | both | 1 of 3 | methods of `ctx`; → `css`: compute, cornerfamily, cornershape, elementfamily, language, values |
| `cornershape` | 176 | `css` | both |  | → `ember/internal`: interpolate; imports `computed`, `values` |
| `cornershorthands` | 231 | `css` | readers |  | → `ember/internal`: properties |
| `counterlonghand` | 61 | `css` | readers |  | imports `computed` |
| `counters` | 394 | `ember/internal` | token-free |  |  |
| `counterstyle` | 365 | `css` | readers |  | imports `computed`, `counterstyles`, `rules`, `values` |
| `counterstyleset` | 74 | `ember/internal` | token-free |  | → `css`: counterstyle, media, parse; → `ui/style`: sheet |
| `crossfade` | 86 | `css` | readers |  | imports `values` |
| `cssom` | 172 | `css` | readers |  | → `ember/internal`: logical, properties; imports `rules` |
| `cursor` | 99 | `css` | readers |  |  |
| `custommove` | 11 | `ember/internal` | token-free |  |  |
| `customproperties` | 117 | `css` | readers |  | → `ember/internal`: animations, customvalue, cycles; imports `computed`, `rules` |
| `customvalue` | 15 | `ember/internal` | token-free |  |  |
| `cycles` | 91 | `ember/internal` | readers | 3 of 7 | methods of `reader`; → `css`: declaration, grammar, reader; → `ui/style`: declaration |
| `declaration` | 242 | `css` | readers | 1 of 18 | → `ember/internal`: logical, properties; imports `rules` |
| `declared` | 435 | `css` | both |  | methods of `Transitions`; → `ember/internal`: properties, transitions; imports `computed`, `dom`, `rules`, `selectors`, `values` |
| `decode` | 81 | `css` | token-free |  |  |
| `decoration` | 204 | `css` | both |  | imports `computed`, `selectors` |
| `default` | 33 | `html` | token-free |  | imports `agent` |
| `deferredcolour` | 333 | `css` | readers |  | imports `computed`, `values` |
| `definitions` | 99 | `css` | token-free |  | → `ember/internal`: conditionreader; imports `rules` |
| `described` | 86 | `ember/internal` | engine, token leak | 1 of 6 | → `css`: calcsize, compute, described, language, latemaker, readlength |
| `discretemoving` | 188 | `css` | token-free |  | → `ember/internal`: compute; imports `computed` |
| `displayfamily` | 76 | `ember/internal` | token-free |  | → `css`: compute, language, readdisplay |
| `elementfamily` | 29 | `ember/internal` | engine, token leak | 1 of 2 | → `css`: compute |
| `emphasis` | 145 | `css` | both |  | imports `computed`, `values` |
| `expand` | 902 | `css` | readers |  | → `ember/internal`: properties |
| `fadesource` | 61 | `css` | token-free |  | → `ember/internal`: gradientdraw, imagefamily; imports `computed`, `values` |
| `families` | 33 | `css` | readers |  | imports `computed` |
| `familyvalues` | 48 | `ember/internal` | token-free |  |  |
| `features` | 151 | `css` | readers |  | imports `computed`, `fontfaces` |
| `filtertext` | 76 | `css` | token-free |  | → `ember/internal`: compute; imports `computed` |
| `firsts` | 383 | `ember/internal` | token-free |  | → `css`: compute, content, initialletter |
| `flagged` | 43 | `ember/internal` | token-free |  | → `css`: compute, described, language, latemaker |
| `flexmoving` | 32 | `css` | token-free |  | imports `computed` |
| `flexwrap` | 108 | `css` | readers |  | imports `computed` |
| `fontface` | 419 | `css` | readers |  | imports `computed`, `fontfaces`, `rules` |
| `fontfacerules` | 49 | `ember/internal` | token-free |  | → `ui/style`: sheet |
| `fontmoving` | 48 | `css` | token-free |  | imports `computed` |
| `fontpalette` | 151 | `css` | readers |  | imports `fontfaces`, `rules` |
| `fontshorthand` | 114 | `css` | readers |  |  |
| `fontsizeadjust` | 128 | `css` | both |  | → `ember/internal`: interpolate, measures; imports `computed`, `conditions` |
| `fontstretch` | 14 | `css` | token-free |  | imports `computed` |
| `fontstyle` | 133 | `css` | both |  | → `ember/internal`: interpolate; imports `computed`, `values` |
| `fontsynthesis` | 142 | `css` | both |  | imports `computed` |
| `fontvariations` | 65 | `css` | token-free |  | → `ember/internal`: interpolate; → `html`: hints; imports `computed` |
| `fontweight` | 12 | `css` | token-free |  | imports `computed` |
| `function` | 386 | `css` | readers |  | methods of `registry`; imports `conditions` |
| `gapmoving` | 28 | `css` | token-free |  | imports `computed` |
| `gaprules` | 241 | `css` | readers |  | imports `computed` |
| `generated` | 379 | `ember/internal` | token-free |  | → `css`: compute, content, overlay |
| `gradient` | 284 | `css` | readers |  | imports `computed`, `values` |
| `gradientdraw` | 230 | `ember/internal` | token-free |  | → `css`: colors |
| `gradientmethod` | 210 | `css` | readers |  | → `ember/internal`: imagevalue; imports `computed`, `values` |
| `grammar` | 1654 | `css` | readers |  | → `ember/internal`: logical, properties; imports `values` |
| `gridareas` | 273 | `css` | readers |  | imports `computed` |
| `gridlanes` | 115 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `gridtemplatedeclared` | 101 | `css` | token-free |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `gridtemplatefamily` | 92 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, gridtemplatedeclared, language, plainfamily, readtracks |
| `hints` | 494 | `html` | token-free |  | → `css`: parse, typedhints; → `ember/internal`: compute; imports `agent`, `dom`, `selectors` |
| `hyphenation` | 136 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `imagedeclared` | 35 | `css` | token-free |  | → `ember/internal`: imagevalue; imports `values` |
| `imagefamily` | 257 | `ember/internal` | engine, token leak | 1 of 12 | methods of `ctx`; → `css`: colors, compute, fadesource, imagefamily, imagetext, readimage |
| `imagefunction` | 110 | `css` | readers |  |  |
| `imagesourcefamily` | 160 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, elementfamily, fadesource, imagetext, language, readimageslice |
| `imagetext` | 355 | `css` | token-free |  | → `ember/internal`: colourexpr, colourfamily, colourvalue, compute, imagevalue, interpolate, resolveelement, resolvefilter, resolvelength; imports `computed`, `rules`, `values` |
| `imagevalue` | 28 | `ember/internal` | token-free |  |  |
| `import` | 266 | `css` | readers |  | → `ember/internal`: counterstyleset, fontfacerules, keyframesrules; imports `rules` |
| `individualtransforms` | 80 | `css` | token-free |  | imports `computed` |
| `inheritedcustoms` | 40 | `ember/internal` | token-free |  | methods of `registry`; → `ui/style`: property |
| `initialletter` | 114 | `css` | both |  | methods of `restyler`; → `ember/internal`: compute, measures; imports `computed`, `conditions` |
| `inspect` | 1020 | `css` | both |  | methods of `Transitions`, `measures`; → `ember/internal`: animations, cascade, compute, customvalue, generated, logical, measures, properties, resolveelement, transitions; → `html`: hints; imports `computed`, `conditions`, `dom`, `rules`, `selectors`, `values` |
| `interactivity` | 20 | `css` | token-free |  | imports `computed` |
| `interpolate` | 1090 | `ember/internal` | token-free |  | methods of `prop`; → `css`: clippath, compute, moving, shapefunc |
| `join` | 199 | `css` | readers |  | → `ember/internal`: counterstyleset, fontfacerules, keyframesrules; imports `conditions`, `rules` |
| `justification` | 39 | `css` | both |  | imports `computed` |
| `keyframesrules` | 23 | `ember/internal` | token-free |  |  |
| `keywordfamily` | 44 | `ember/internal` | both | 1 of 3 | → `css`: compute |
| `keywords` | 192 | `css` | token-free |  |  |
| `language` | 77 | `css` | readers |  |  |
| `late` | 389 | `css` | both |  | → `ember/internal`: answers; imports `dom`, `rules` |
| `latemaker` | 37 | `css` | engine, token leak |  | imports `rules` |
| `laterandom` | 57 | `css` | readers |  |  |
| `layersfamily` | 173 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: backgroundposition, compute, imagefamily, readlayers, webkitmask |
| `layerstext` | 49 | `css` | token-free |  | → `ember/internal`: familyvalues, layersfamily; imports `computed`, `values` |
| `legacygradient` | 128 | `css` | readers |  |  |
| `lengthfamily` | 19 | `ember/internal` | token-free |  | → `css`: compute, readlength |
| `linebreak` | 42 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute |
| `logical` | 205 | `ember/internal` | token-free |  | → `ui/style`: declaration |
| `maskborder` | 129 | `css` | token-free |  | imports `computed` |
| `math` | 439 | `css` | both |  | imports `computed`, `values` |
| `measures` | 191 | `ember/internal` | engine, token leak | 1 of 11 | → `css`: media, values; → `ui/style`: property |
| `media` | 494 | `css` | readers |  | → `ember/internal`: conditionreader; imports `conditions`, `values` |
| `mediarules` | 56 | `ember/internal` | token-free |  | → `css`: media; → `ui/style`: sheet |
| `motion` | 207 | `css` | both |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `moving` | 179 | `css` | engine, token leak |  | methods of `Transitions`; → `ember/internal`: animations, compute, transitions; imports `computed`, `dom` |
| `movingborders` | 49 | `css` | token-free |  | → `ember/internal`: compute; imports `computed` |
| `movingcolours` | 91 | `css` | token-free |  | imports `computed`, `values` |
| `movingimages` | 32 | `css` | token-free |  | imports `computed` |
| `movingoutline` | 15 | `css` | token-free |  | imports `computed` |
| `namesfamily` | 148 | `ember/internal` | token-free |  | → `css`: compute, language, readnames |
| `nesting` | 153 | `css` | readers |  | imports `selectors` |
| `objectviewbox` | 121 | `css` | both |  | → `ember/internal`: interpolate, shapevalues; imports `computed` |
| `opticalsizing` | 16 | `css` | token-free |  | imports `computed` |
| `origins` | 53 | `css` | token-free |  | → `ember/internal`: interpolate; imports `computed` |
| `overlay` | 57 | `css` | token-free |  | → `ember/internal`: compute; imports `computed`, `dom` |
| `palettemix` | 302 | `css` | both |  | → `ember/internal`: interpolate; imports `computed`, `values` |
| `parse` | 1167 | `css` | readers |  | → `ember/internal`: animations, properties; imports `conditions`, `fontfaces`, `rules`, `selectors` |
| `pathdata` | 77 | `ember/internal` | token-free |  | → `css`: moving |
| `pathshape` | 137 | `ember/internal` | token-free |  |  |
| `plainfamily` | 65 | `ember/internal` | both | 4 of 5 | → `css`: compute |
| `positionfamily` | 208 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, overlay |
| `positiontry` | 229 | `ember/internal` | both | 3 of 12 | methods of `ctx`; → `css`: compute, declaration, grammar, positiontry; → `ui/style`: declaration |
| `properties` | 499 | `ember/internal` | token-free |  | → `css`: variant |
| `property` | 779 | `ui/style` | both | 11 of 36 | methods of `reader`; → `css`: compute, definitions, expand, function, grammar, media, parse, property, reader, token, values |
| `pseudo` | 373 | `css` | readers | 3 of 28 | imports `selectors` |
| `radius` | 130 | `css` | readers |  | → `ember/internal`: logical, properties |
| `random` | 548 | `css` | both |  | → `ember/internal`: compute; imports `selectors`, `values` |
| `readalign` | 42 | `css` | readers |  | imports `computed` |
| `readcontent` | 128 | `css` | readers |  | → `ember/internal`: contentfamily, familyvalues; imports `computed`, `values` |
| `readdisplay` | 65 | `css` | readers |  | imports `computed`, `values` |
| `readelement` | 308 | `css` | readers |  | → `ember/internal`: compute, imagevalue; → `html`: hints; imports `values` |
| `reader` | 243 | `css` | readers |  | imports `computed`, `conditions`, `rules` |
| `readfilter` | 69 | `css` | readers |  | → `ember/internal`: compute, familyvalues; imports `computed`, `values` |
| `readimage` | 270 | `css` | readers |  | → `ember/internal`: imagevalue; imports `computed`, `values` |
| `readimageslice` | 58 | `css` | both |  | → `ember/internal`: familyvalues, imagevalue; imports `computed`, `values` |
| `readlayers` | 99 | `css` | both |  | → `ember/internal`: familyvalues, interpolate, layersfamily; imports `computed`, `values` |
| `readlength` | 83 | `css` | readers |  | imports `computed`, `values` |
| `readnames` | 74 | `css` | readers |  | → `ember/internal`: namesfamily; imports `computed` |
| `readoffsets` | 177 | `css` | readers |  | → `ember/internal`: shapevalues; imports `computed`, `values` |
| `readposition` | 139 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readscrollbar` | 28 | `css` | readers |  | → `ember/internal`: scrollbarfamily |
| `readshadow` | 48 | `css` | readers |  | → `ember/internal`: colourvalue, familyvalues; imports `values` |
| `readshape` | 617 | `css` | readers |  | → `ember/internal`: shapevalues; imports `computed`, `outline`, `values` |
| `readshapecommands` | 258 | `css` | readers |  | → `ember/internal`: shapevalues; imports `computed`, `values` |
| `readsnap` | 44 | `css` | readers |  | → `ember/internal`: snapfamily; imports `computed` |
| `readtext` | 129 | `css` | readers |  | → `ember/internal`: compute, familyvalues, textfamily; imports `computed`, `values` |
| `readtimes` | 211 | `css` | both |  | → `ember/internal`: familyvalues, interpolate; imports `computed`, `values` |
| `readtracks` | 177 | `css` | readers |  | → `ember/internal`: familyvalues; imports `computed`, `values` |
| `readtransform` | 88 | `css` | readers |  | → `ember/internal`: familyvalues; imports `values` |
| `readwhitespace` | 29 | `css` | readers |  | imports `computed` |
| `refusedvalue` | 145 | `css` | token-free |  | imports `computed`, `rules`, `values` |
| `registeredmove` | 25 | `ember/internal` | token-free |  | methods of `registry`; → `ui/style`: property |
| `relativespecified` | 72 | `css` | readers |  | imports `values` |
| `resolveelement` | 367 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: clippath, compute, fontsizeadjust, hyphenation, readelement, readlength, values |
| `resolvefilter` | 62 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, values |
| `resolvelength` | 88 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: calcsize, compute, readlength |
| `resolveshadow` | 45 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute |
| `resolveshape` | 195 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: clipref, compute, readlength |
| `resolvetracks` | 81 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute |
| `resolvetransform` | 176 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, grammar |
| `restfamily` | 360 | `ember/internal` | both | 10 of 27 | methods of `ctx`; → `css`: compute, origins, values |
| `rotate3d` | 143 | `ember/internal` | token-free |  |  |
| `rulefamily` | 132 | `ember/internal` | both | 2 of 7 | methods of `ctx`; → `css`: colourfamily, compute, elementfamily, language, readelement, rulelists, values |
| `ruleinsets` | 197 | `css` | both |  | → `ember/internal`: interpolate, rulefamily; imports `computed` |
| `rulelists` | 273 | `css` | engine, token leak |  | → `ember/internal`: interpolate, measures, rulefamily; imports `computed`, `values` |
| `runningtransitions` | 68 | `ember/internal` | token-free |  |  |
| `scheme` | 204 | `css` | readers |  | imports `computed`, `values` |
| `scope` | 79 | `ember/internal` | readers | 2 of 2 |  |
| `scripted` | 156 | `ember/internal` | token-free |  | → `css`: parse, readtimes |
| `scrollbar` | 204 | `ember/internal` | token-free |  | → `css`: compute; → `ui/style`: declaration |
| `scrollbarfamily` | 76 | `ember/internal` | token-free |  | → `css`: compute, language, readscrollbar |
| `scrollstate` | 75 | `css` | readers |  | imports `conditions` |
| `selector` | 852 | `css` | readers | 2 of 46 | imports `rules`, `selectors` |
| `shapefunc` | 193 | `css` | token-free |  | → `ember/internal`: interpolate; imports `computed` |
| `shapeoutside` | 55 | `css` | both |  | → `ember/internal`: shapevalues; imports `computed` |
| `shapespecified` | 278 | `css` | readers |  |  |
| `shapevalues` | 21 | `ember/internal` | token-free |  |  |
| `sheet` | 11 | `ui/style` | token-free |  |  |
| `sheetchange` | 239 | `ember/internal` | token-free |  | → `ui/style`: sheet; → `ui/selector`: selector |
| `sheetof` | 121 | `ui/style` | token-free |  | → `css`: declaration, parse, refusedvalue, selector |
| `sheettext` | 318 | `css` | token-free |  | imports `conditions`, `rules` |
| `shorthandtext` | 98 | `css` | token-free |  | methods of `Transitions`; → `ember/internal`: logical, properties, transitions; imports `dom` |
| `shorthandtext_grid` | 250 | `css` | token-free |  | → `ember/internal`: properties |
| `sizes` | 122 | `ui/media` | readers | 3 of 9 | → `css`: media, values |
| `sizetext` | 32 | `css` | token-free |  | imports `computed` |
| `snap` | 54 | `css` | token-free |  | → `ember/internal`: compute, interpolate, snapfamily; imports `computed` |
| `snapfamily` | 74 | `ember/internal` | token-free |  | → `css`: compute, language, readsnap |
| `spacingmoving` | 30 | `css` | token-free |  | imports `computed` |
| `specified_align` | 49 | `css` | readers |  | → `ember/internal`: properties |
| `specified_anchor` | 35 | `css` | readers |  |  |
| `specified_fonts` | 4 | `css` | token-free |  |  |
| `specified_gaprules` | 94 | `css` | readers |  | → `ember/internal`: properties |
| `specified_gridflex` | 262 | `css` | readers |  | → `ember/internal`: properties |
| `specified_gridtemplate` | 134 | `css` | readers |  |  |
| `specifiedcolours` | 123 | `css` | readers |  | imports `values` |
| `specifiedmath` | 642 | `css` | readers |  | imports `computed` |
| `specifiedmix` | 107 | `css` | readers |  |  |
| `stillkeyword` | 15 | `ember/internal` | token-free |  | → `css`: compute, keywordfamily |
| `stylecache` | 329 | `ember/internal` | token-free |  | → `css`: compute, overlay; → `ui/style`: declaration, sheet |
| `stylerange` | 216 | `css` | readers |  | methods of `conditionReader`; → `ember/internal`: conditionreader, customvalue; imports `computed`, `values` |
| `subcache` | 150 | `css` | both |  | → `ember/internal`: answers, varscache; imports `computed`, `rules` |
| `substitute` | 472 | `css` | both |  | → `ember/internal`: answers, compute, properties; imports `dom` |
| `symbols` | 82 | `css` | readers |  | imports `computed`, `counterstyles` |
| `systemfonts` | 68 | `css` | readers |  |  |
| `taint` | 108 | `css` | readers |  |  |
| `textdeclared` | 87 | `css` | token-free |  | → `ember/internal`: familyvalues, textfamily; imports `computed`, `values` |
| `textfamily` | 307 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, fontstyle, fontsynthesis, language, plainfamily, readtext, textindent |
| `textindent` | 130 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `textmoving` | 40 | `css` | token-free |  | → `ember/internal`: compute; imports `computed` |
| `textshadow` | 24 | `css` | token-free |  | imports `computed` |
| `texttransform` | 85 | `css` | both |  | imports `computed` |
| `textwrap` | 148 | `css` | both |  | → `ember/internal`: compute, interpolate, namesfamily, whitespacefamily; imports `computed` |
| `timesfamily` | 165 | `ember/internal` | token-free |  | → `css`: compute, readtimes; → `ui/style`: declaration |
| `timestext` | 61 | `css` | token-free |  | imports `computed` |
| `token` | 514 | `css` | readers |  | imports `rules` |
| `tracksmoving` | 139 | `css` | token-free |  | imports `computed` |
| `transform3d` | 164 | `ember/internal` | readers | 1 of 21 | → `css`: grammar |
| `transformlist` | 64 | `css` | token-free |  | → `ember/internal`: transform3d; imports `computed` |
| `transitionevents` | 82 | `ember/internal` | token-free |  |  |
| `transitions` | 1280 | `ember/internal` | token-free |  | → `css`: definitions, inspect, media, parse, taint; → `ui/style`: property, sheet |
| `typedhints` | 94 | `css` | token-free |  | imports `agent`, `dom`, `rules` |
| `typedtext` | 654 | `css` | token-free |  | → `ember/internal`: colourexpr, colourvalue, compute, familyvalues, imagevalue, keywordfamily; imports `computed`, `values` |
| `unmatrix` | 242 | `ember/internal` | token-free |  |  |
| `urlmodifiers` | 86 | `css` | readers |  |  |
| `urlparam` | 100 | `css` | readers |  |  |
| `valuelength` | 46 | `ember/internal` | readers | 2 of 4 |  |
| `values` | 409 | `css` | readers |  | imports `computed`, `values` |
| `variant` | 161 | `css` | both |  | → `ember/internal`: interpolate; imports `computed` |
| `varscache` | 146 | `ember/internal` | token-free |  | methods of `ctx`; → `css`: compute, subcache; → `ui/style`: declaration, property |
| `vendors` | 395 | `css` | readers |  |  |
| `webkitmask` | 217 | `css` | readers |  | imports `computed` |
| `whitespacefamily` | 58 | `ember/internal` | token-free |  | → `css`: compute, language, readwhitespace |
| `whitespacetrim` | 181 | `css` | both |  | imports `computed` |
| `zindexmoving` | 19 | `css` | token-free |  | imports `computed` |

<!-- end -->

## The property table

Each entry of `props`, by what builds it, under the file of the function that reads its value; one that reads in place is under the file it is written in. An entry with readers in two files counts in both, one written in a loop counts once.

<!-- cssmap: rows -->

| File of the reader | Entries, by what builds them |
|---|---|
| `anchorprops` | `describedTryOrder().lateProp` 1 |
| `aspectratio` | `plain` 1 |
| `bordershape` | `onElement` 1 |
| `bordersides` | `describedBorderStyle(side).lateProp` 1, `onElement` 1 |
| `clip` | `onElement` 1 |
| `clippath` | `onElement` 1 |
| `compute` | `alignField` 1, `autoColor` 2, `colorField` 1, `currentField` 5, `describedOverflowWrap().lateProp` 1, `describedSmoothing().lateProp` 1, `describedTextFill().lateProp` 1, `describedVerticalAlign().lateProp` 1, `describedVisibility().lateProp` 1, `describedZIndex().lateProp` 1, `gapField` 2, `justifyContentField` 1, `keyword` 40, `lengthField` 10, `onElement` 27, `plain` 21, `ruleColourList` 2, `ruleInsetField` 1, `ruleWidthList` 2, `selfAlignField` 4, `sizeProp` 6, `stillKeyword` 3, `synthesisProp` 4, `templateTracks` 2, `variantProp` 5 |
| `containment` | `plain` 1 |
| `content` | `countersProp` 3 |
| `contentfamily` | `listStyle.lateProp` 1 |
| `contentvisibility` | `keyword` 1 |
| `cornerfamily` | `onElement` 1 |
| `decoration` | `plain` 2 |
| `described` | `describedLength(width, sizeLength).lateProp` 1 |
| `displayfamily` | `describedDisplay().lateProp` 1 |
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
| `namesfamily` | `describedHyphenateCharacter().lateProp` 1, `describedPositionAnchor().lateProp` 1 |
| `objectviewbox` | `onElement` 1 |
| `palettemix` | `plain` 1 |
| `readcontent` | `content.lateProp` 1 |
| `readelement` | `onElement` 13 |
| `readfilter` | `onElement` 2 |
| `readimage` | `describedLayers` 2 |
| `readimageslice` | `describedFlagged[specifiedImage, computed.Image]{…}.lateProp` 2, `describedFlagged[specifiedImage, listImage]{…}.lateProp` 1, `onElement` 1 |
| `readnames` | `describedAnchorNames().lateProp` 1, `describedAnchorScope().lateProp` 1, `describedQuotes().lateProp` 1 |
| `readoffsets` | `onElement` 2 |
| `readposition` | `describedPositionArea().lateProp` 1, `describedPositionVisibility().lateProp` 1, `describedTryFallbacks().lateProp` 1 |
| `readscrollbar` | `describedScrollbarGutter().lateProp` 1 |
| `readshadow` | `onElement` 2 |
| `readsnap` | `describedSnapAlign().lateProp` 1, `describedSnapType().lateProp` 1 |
| `readtext` | `describedFontStyle().lateProp` 1, `describedIndent().lateProp` 1, `describedLineClamp().lateProp` 1, `plain` 1 |
| `readtracks` | `onElement` 8 |
| `readtransform` | `onElement` 4 |
| `restfamily` | `describedContainerType().lateProp` 1, `describedOrigin().lateProp` 1, `describedScrollbarColour().lateProp` 1, `onElement` 4 |
| `scheme` | `plain` 1 |
| `scrollbarfamily` | `describedScrollbarWidth().lateProp` 1 |
| `shapeoutside` | `onElement` 1 |
| `snap` | `keyword` 2, `plain` 2 |
| `texttransform` | `plain` 1 |
| `textwrap` | `keyword` 7 |
| `timesfamily` | `describedTimes` 14 |
| `whitespacefamily` | `describedCollapse().lateProp` 1, `describedWrapMode().lateProp` 1 |
| `whitespacetrim` | `plain` 1 |

<!-- end -->

These entries set a flag beside their value, so one typed value has to stand for both. Those a builder makes do too, inside it, and the count below leaves them out:

- `currentField`, for `currentcolor`: `column-rule-color`, `row-rule-color`, `-webkit-text-stroke-color`, `text-decoration-color`, `text-emphasis-color`, `outline-color` and the four `border-*-color`.
- `autoColor`, for `auto`: `accent-color`, `caret-color`.
- `templateTracks`, for `subgrid`: `grid-template-columns`, `grid-template-rows`.

`list-style-image` sets two values and no flag.

<!-- cssmap: flags -->

0 of 292 entries: .

<!-- end -->

## The names others use

A method goes with its type and is not listed. The game uses none.

<!-- cssmap: names -->

| Name | Goes to | Named by |
|---|---|---|
| `Agent` | `css` | `css`, `light/internal/devtools/inspector` |
| `AnimationCancel` | `ember/internal` | `ui` |
| `AnimationEnd` | `ember/internal` | `ui` |
| `AnimationIteration` | `ember/internal` | `ui` |
| `AnimationStart` | `ember/internal` | `ui` |
| `Author` | `css` | `css`, `light/internal/devtools/inspector` |
| `Browser` | `css` | `css`, `light/internal/dom`, `ui` |
| `BrowserDefault` | `html` | `ui/export` |
| `Declaration` | `ui/style` | `css` |
| `Declared` | `css` | `ui` |
| `DeclaredLonghands` | `css` | `css` |
| `Decode` | `css` | `ui`, `ui/internal/reftest` |
| `Default` | `html` | `ui/export` |
| `DefaultImages` | `html` | `ui` |
| `FontFaceRanks` | `ember/internal` | `ui` |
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
| `NewTransitions` | `ember/internal` | `ui` |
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
| `RunningTransition` | `ember/internal` | `ui` |
| `ScriptKeyframe` | `ember/internal` | `ui` |
| `ScriptTiming` | `ember/internal` | `ui` |
| `Scripted` | `ember/internal` | `ui` |
| `Selector` | `ui/selector` | `css`, `light/internal/dom` |
| `Sheet` | `ui/style` | `css`, `ui` |
| `SheetText` | `css` | `ui/export` |
| `ShorthandOf` | `css` | `css` |
| `SideShorthands` | `css` | `ui` |
| `SpecifiedOf` | `css` | `css` |
| `TransformAt` | `css` | `ui` |
| `TransitionCancel` | `ember/internal` | `ui` |
| `TransitionEnd` | `ember/internal` | `ui` |
| `TransitionRun` | `ember/internal` | `ui` |
| `TransitionStart` | `ember/internal` | `ui` |
| `Transitions` | `ember/internal` | `ui` |
| `Warning` | `css` | `css`, `ui` |
| `WithImports` | `css` | `ui` |

Named by nobody outside `ui/css`, tests apart: `AnimationEvent`, `AnimationEventKind`, `AtKeyword`, `BadString`, `BadURL`, `CDC`, `CDO`, `Colon`, `Color`, `Comma`, `Component`, `Compute`, `Delim`, `Dim`, `Dimension`, `EOF`, `FadeSource`, `Function`, `Hash`, `Ident`, `Import`, `IsFadeSource`, `Kind`, `LBrace`, `LBracket`, `LParen`, `Number`, `Percentage`, `Pos`, `RBrace`, `RBracket`, `RParen`, `RuleSource`, `SelectorError`, `Semicolon`, `SheetOf`, `Sizes`, `Specificity`, `Specified`, `String`, `Token`, `Tokenize`, `TransitionEvent`, `TransitionEventKind`, `URL`, `Units`, `Whitespace`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`.

<!-- end -->

## The files that can go today

All they hold goes to one home that may take it, and so does all they name.

<!-- cssmap: ready -->

`colourexpr.go`, `colourvalue.go`, `custommove.go`, `customvalue.go`, `decode.go`, `familyvalues.go`, `imagevalue.go`, `keyframesrules.go`, `keywords.go`, `pathshape.go`, `shapevalues.go`, `sheet.go`

<!-- end -->

## The cycles to break first

A knot is a group of declarations that name each other in a circle, a type and its methods being one: none can leave without the rest. These cross homes, so the cut waits for them. The last column gives, in order, the types whose methods should become functions, or go to a second type, and the size of the largest knot after each.

<!-- cssmap: knots -->

| Declarations | Files | Homes | Types to part from their methods, and the largest knot then left |
|---|---|---|---|
| 551 | `align`, `alignfamily`, `anchorprops`, `animations`, `answers`, `aspectratio`, `bordersides`, `calcsize` and 91 more | `css` 251, `ember/internal` 293, `ui/style` 7 | `parser` 452, `ctx` 363, `reader` 293, `override` 45, `measures` 19 |
| 103 | `animations`, `containerstate`, `declared`, `inspect`, `moving`, `runningtransitions`, `scripted`, `shorthandtext` and 2 more | `css` 18, `ember/internal` 85 | `Transitions` 10 |
| 89 | `compute`, `controlparts`, `counters`, `firsts`, `generated`, `initialletter`, `positiontry`, `scrollbar` and 1 more | `css` 1, `ember/internal` 88 | `restyler` 13 |

<!-- end -->

The files that reach each other, whatever their homes:

<!-- cssmap: tangles -->

| Files | Which |
|---|---|
| 233 | `align`, `alignfamily`, `ancestors`, `anchor`, `anchorarea`, `anchormoving`, `anchorprops`, `animations` and 225 more |

<!-- end -->

## The cut sets

Once the crossings above are gone, these are the files of each home that still need each other and so move in one step. A file that goes alone can move after what it names.

<!-- cssmap: sets -->

| Home | Files that go together | Files that go alone |
|---|---|---|
| `css` | **130**: align, anchor, anchorarea, anchorprops, anplusb, aspectratio, backgroundposition, baselines, bordershape, calcsize, clip, clipmargin, clippath, clipref, colorlayers, colors, colourread, computedmath, container, containintrinsic, containment, content, contrastcolor, cornershape, cornershorthands, counterlonghand, counterstyle, crossfade, cssom, cursor, customproperties, declaration, declared, decoration, deferredcolour, definitions, discretemoving, emphasis, expand, features, flexwrap, fontface, fontpalette, fontsizeadjust, fontstyle, fontsynthesis, function, gaprules, gradient, gradientmethod, grammar, gridareas, gridlanes, hyphenation, imagedeclared, imagefunction, imagetext, import, individualtransforms, initialletter, inspect, interactivity, join, justification, language, late, laterandom, layerstext, legacygradient, math, media, motion, moving, movingcolours, nesting, objectviewbox, palettemix, parse, pseudo, radius, random, readalign, readdisplay, readelement, reader, readfilter, readimage, readlength, readoffsets, readposition, readshadow, readshape, readshapecommands, readtext, relativespecified, ruleinsets, scheme, scrollstate, selector, shapefunc, shapeoutside, sheettext, shorthandtext, shorthandtext_grid, specified_anchor, specified_gridflex, specifiedcolours, specifiedmath, specifiedmix, stylerange, subcache, substitute, symbols, systemfonts, taint, textdeclared, textindent, textmoving, texttransform, textwrap, timestext, tracksmoving, typedtext, urlmodifiers, urlparam, values, variant, vendors, webkitmask, whitespacetrim | anchormoving, borderimage, boxshadow, calcsizemoving, clipmask, columnwrap, contentdeclared, contentvisibility, decode, fadesource, families, filtertext, flexmoving, fontmoving, fontshorthand, fontstretch, fontvariations, fontweight, gapmoving, gridtemplatedeclared, keywords, latemaker, maskborder, movingborders, movingimages, movingoutline, opticalsizing, origins, overlay, readcontent, readimageslice, readlayers, readnames, readscrollbar, readsnap, readtimes, readtracks, readtransform, readwhitespace, refusedvalue, rulelists, shapespecified, sizetext, snap, spacingmoving, specified_align, specified_fonts, specified_gaprules, specified_gridtemplate, textshadow, token, transformlist, typedhints, zindexmoving |
| `ember/internal` | **35**: animations, answers, cascade, colourfamily, compute, conditionreader, containerstate, controlparts, counters, counterstyleset, described, firsts, flagged, generated, gradientdraw, interpolate, keywordfamily, lengthfamily, measures, mediarules, pathdata, positiontry, resolveelement, resolvelength, restfamily, rotate3d, runningtransitions, scripted, scrollbar, sheetchange, stylecache, transform3d, transitionevents, transitions, unmatrix | alignfamily, ancestors, bordersides, colourexpr, colourvalue, contentfamily, cornerfamily, custommove, customvalue, cycles, displayfamily, elementfamily, familyvalues, fontfacerules, gridtemplatefamily, imagefamily, imagesourcefamily, imagevalue, inheritedcustoms, keyframesrules, layersfamily, linebreak, logical, namesfamily, pathshape, plainfamily, positionfamily, properties, registeredmove, resolvefilter, resolveshadow, resolveshape, resolvetracks, resolvetransform, rulefamily, scope, scrollbarfamily, shapevalues, snapfamily, stillkeyword, textfamily, timesfamily, valuelength, varscache, whitespacefamily |
| `ui/style` |  | property, sheet, sheetof |
| `ui/selector` |  |  |
| `ui/media` |  | sizes |
| `ui/font` |  |  |
| `html` |  | default, hints |

<!-- end -->
