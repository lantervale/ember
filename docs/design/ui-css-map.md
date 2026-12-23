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
| `css` | 160 | 31712 | 36 | 68 | 8 | 48 |
| `ui/internal` | 58 | 15766 | 43 | 2 | 7 | 6 |
| `ui/style` | 3 | 952 | 2 | 0 | 0 | 1 |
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
| `css` | `ui/internal` | no | 463 | `interp`, `shorthands`, `Transitions`, `anim`, `same`, `lerpf`, `colourExpr`, `ctx.units` and 214 more |
| `ui/internal` | `css` | no | 404 | `ctx`, `prop`, `Media`, `describedFlagged`, `describedFlagged.prop`, `Dim`, `one`, `colour` and 130 more |
| `ui/internal` | `ui/style` | no | 95 | `Declaration`, `Sheet`, `newRegistry`, `registry.get`, `CounterStyle`, `registration`, `registration.current`, `sheetRule` and 6 more |
| `ui/style` | `css` | no | 28 | `Color`, `customFunction`, `ctx`, `rgbText`, `Dim`, `Tokenize`, `Warning`, `clamp01` and 14 more |
| `ui/internal` | `ui/selector` | no | 8 | `Selector`, `Specificity` |
| `ui/internal` | `html` | no | 7 | `Default`, `BrowserDefault`, `hintSource`, `hintedBelow` |
| `ui/media` | `css` | no | 6 | `Media`, `Dim`, `Units`, `relUnit` |
| `html` | `css` | no | 3 | `ParseInline`, `isHex`, `named` |
| `css` | `html` | no | 3 | `cssString`, `hints` |
| `ui/internal` | `ui/media` | no | 1 | `initialUnits` |
| `css` | `ui/style` | yes | 102 | `Declaration`, `Sheet`, `cssWide`, `syntax`, `sheetRule`, `parseSyntax`, `syntaxKind`, `CounterStyle` and 15 more |
| `css` | `ui/selector` | yes | 14 | `Selector` |
| `ui/style` | `ui/internal` | yes | 7 | `ctx.units`, `fontFaceRule`, `index`, `initialStyle`, `keyframesRule`, `measures`, `takesDeclared` |
| `css` | `ui/media` | yes | 3 | `MediaQueries`, `Sizes`, `sourceSize` |
| `ui/style` | `ui/selector` | yes | 2 | `Selector` |
| `ui/media` | `ui/internal` | yes | 2 | `matches`, `viewportSubject` |
| `html` | `ui/style` | yes | 1 | `Declaration` |

<!-- end -->

## Each file

*Leaves it* counts the declarations that go to another home than the file's: those that hold a token in a file of the engine, and the few 0299 names. *What stops the rest* tells, for those that stay, the types whose methods would part from them, the files they name in a home theirs may not import, and the internal packages a home outside `ui` cannot.

<!-- cssmap: files -->

| File | Lines | Goes to | Holds | Leaves it | What stops the rest |
|---|---|---|---|---|---|
| `align` | 216 | `css` | both |  | → `ui/internal`: compute, properties; imports `computed` |
| `alignfamily` | 23 | `ui/internal` | engine, token leak | 1 of 1 |  |
| `ancestors` | 143 | `ui/internal` | token-free |  | → `ui/selector`: selector |
| `anchor` | 99 | `css` | readers |  | imports `computed`, `values` |
| `anchorarea` | 223 | `css` | readers |  |  |
| `anchormoving` | 170 | `css` | both |  | imports `computed` |
| `anchorprops` | 385 | `css` | both |  | → `ui/internal`: interpolate, logical, namesfamily; imports `computed` |
| `animations` | 662 | `ui/internal` | token-free |  | methods of `prop`; → `css`: compute, declaration, parse, transitions; → `ui/style`: declaration, property |
| `anplusb` | 98 | `css` | readers |  |  |
| `aspectratio` | 88 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `backgroundposition` | 146 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `baselines` | 64 | `css` | token-free |  | → `ui/internal`: interpolate; imports `computed` |
| `borderimage` | 50 | `css` | engine, token leak |  | → `ui/internal`: interpolate; imports `computed` |
| `bordershape` | 176 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `boxshadow` | 32 | `css` | token-free |  | imports `computed` |
| `calcsize` | 285 | `css` | both |  | → `ui/internal`: compute, interpolate; imports `computed`, `values` |
| `calcsizemoving` | 36 | `css` | token-free |  | imports `computed` |
| `cascade` | 945 | `ui/internal` | token-free |  | methods of `Sheet`; → `css`: compute, declaration; → `ui/style`: declaration, sheet; → `ui/selector`: selector |
| `clip` | 101 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `clipmargin` | 114 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `clipmask` | 85 | `css` | token-free |  | imports `computed` |
| `clippath` | 699 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `outline` |
| `clipref` | 212 | `css` | both |  | imports `computed`, `dom`, `outline` |
| `colorlayers` | 33 | `css` | readers |  | imports `blend` |
| `colors` | 335 | `css` | readers |  | → `ui/internal`: colourexpr; imports `values` |
| `colourexpr` | 33 | `ui/internal` | token-free |  |  |
| `colourfamily` | 258 | `ui/internal` | both | 4 of 15 | methods of `ctx`; → `css`: colors, colourfamily, compute, described, values |
| `colourread` | 469 | `css` | readers |  | → `ui/internal`: colourexpr; imports `values` |
| `columnwrap` | 21 | `css` | token-free |  | imports `computed` |
| `compute` | 4109 | `ui/internal` | both | 55 of 199 | methods of `ctx`, `prop`; → `css`: colourfamily, compute, declaration, decoration, described, features, grammar, keywordfamily, late, media, overlay, parse, taint, token, values; → `ui/style`: declaration, property, sheet; → `html`: default, hints |
| `computedmath` | 214 | `css` | engine, token leak |  | → `ui/internal`: compute; imports `computed`, `values` |
| `conditionreader` | 117 | `ui/internal` | token-free |  | → `css`: media, stylerange, values; → `ui/media`: sizes |
| `container` | 124 | `css` | readers |  | → `ui/internal`: conditionreader; imports `conditions`, `values` |
| `containerstate` | 235 | `ui/internal` | token-free |  | → `css`: values; → `ui/style`: sheet |
| `containintrinsic` | 145 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `containment` | 132 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `content` | 295 | `css` | both |  | → `ui/internal`: interpolate, namesfamily; imports `computed`, `dom` |
| `contentvisibility` | 59 | `css` | token-free |  | → `ui/internal`: compute, interpolate; imports `computed` |
| `contrastcolor` | 26 | `css` | readers |  |  |
| `controlparts` | 151 | `ui/internal` | token-free |  |  |
| `cornershape` | 201 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `cornershorthands` | 231 | `css` | readers |  | → `ui/internal`: properties |
| `counterlonghand` | 61 | `css` | readers |  | imports `computed` |
| `counters` | 394 | `ui/internal` | token-free |  |  |
| `counterstyle` | 376 | `css` | readers | 1 of 26 | methods of `CounterStyle`; imports `computed`, `counterstyles`, `values` |
| `counterstyleset` | 73 | `ui/internal` | token-free |  | methods of `Sheet`; → `css`: counterstyle, media, parse; → `ui/style`: counterstyle, sheet |
| `crossfade` | 194 | `css` | both |  | → `ui/internal`: transitions; imports `computed`, `values` |
| `cssom` | 172 | `css` | readers |  | → `ui/internal`: logical, properties; imports `rules` |
| `cursor` | 99 | `css` | readers |  |  |
| `cycles` | 84 | `ui/internal` | both | 3 of 5 | methods of `ctx`; → `css`: compute, declaration, grammar |
| `declaration` | 184 | `css` | readers | 1 of 14 | → `ui/internal`: compute, logical, properties; imports `rules` |
| `declared` | 434 | `css` | both |  | methods of `Transitions`; → `ui/internal`: properties, transitions; imports `computed`, `dom`, `rules`, `selectors` |
| `decode` | 81 | `css` | token-free |  |  |
| `decoration` | 204 | `css` | both |  | imports `computed`, `selectors` |
| `default` | 33 | `html` | token-free |  | imports `agent` |
| `deferredcolour` | 272 | `css` | readers |  | imports `computed`, `values` |
| `described` | 101 | `ui/internal` | both | 4 of 5 | → `css`: calcsize, compute, described |
| `discretemoving` | 188 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `displayfamily` | 87 | `ui/internal` | token-free |  | → `css`: compute, described, flagged, readdisplay |
| `elementfamily` | 28 | `ui/internal` | engine, token leak | 2 of 2 |  |
| `emphasis` | 151 | `css` | both |  | imports `computed` |
| `expand` | 902 | `css` | readers |  | → `ui/internal`: properties |
| `fadesource` | 61 | `css` | token-free |  | → `ui/internal`: gradientdraw; imports `computed`, `values` |
| `families` | 33 | `css` | readers |  | imports `computed` |
| `features` | 151 | `css` | readers |  | imports `computed`, `fontfaces` |
| `filtertext` | 76 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `firsts` | 383 | `ui/internal` | token-free |  | → `css`: compute, content, initialletter |
| `flagged` | 46 | `ui/internal` | engine, token leak | 2 of 2 |  |
| `flexmoving` | 32 | `css` | token-free |  | imports `computed` |
| `flexwrap` | 108 | `css` | readers |  | imports `computed` |
| `fontface` | 419 | `css` | readers |  | imports `computed`, `fontfaces`, `rules` |
| `fontfacerules` | 75 | `ui/internal` | token-free |  | methods of `Sheet`; → `ui/style`: sheet |
| `fontmoving` | 48 | `css` | token-free |  | imports `computed` |
| `fontpalette` | 151 | `css` | readers |  | imports `fontfaces` |
| `fontshorthand` | 114 | `css` | readers |  |  |
| `fontsizeadjust` | 128 | `css` | both |  | → `ui/internal`: interpolate, measures; imports `computed`, `conditions` |
| `fontstretch` | 14 | `css` | token-free |  | imports `computed` |
| `fontstyle` | 161 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `fontsynthesis` | 159 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `fontvariations` | 65 | `css` | token-free |  | → `ui/internal`: interpolate; → `html`: hints; imports `computed` |
| `fontweight` | 12 | `css` | token-free |  | imports `computed` |
| `function` | 346 | `css` | both |  | methods of `registry`; → `ui/internal`: conditionreader; imports `conditions` |
| `gapmoving` | 28 | `css` | token-free |  | imports `computed` |
| `gaprules` | 241 | `css` | readers |  | imports `computed` |
| `generated` | 379 | `ui/internal` | token-free |  | → `css`: compute, content, overlay |
| `gradient` | 407 | `css` | both |  | → `ui/internal`: compute, gradientdraw; imports `computed`, `values` |
| `gradientdraw` | 230 | `ui/internal` | token-free |  | → `css`: colors, gradientmethod |
| `gradientmethod` | 268 | `css` | both |  | imports `computed` |
| `grammar` | 1653 | `css` | readers |  | → `ui/internal`: logical, properties; imports `values` |
| `gridareas` | 273 | `css` | readers |  | imports `computed` |
| `gridlanes` | 115 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `hints` | 617 | `html` | token-free |  | → `css`: named, parse, token; imports `dom`, `selectors` |
| `hyphenation` | 136 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `imagefamily` | 246 | `ui/internal` | engine, token leak | 1 of 11 | methods of `ctx`; → `css`: colors, compute, fadesource, imagefamily, movingimages, readimage |
| `imagefunction` | 178 | `css` | both |  | imports `computed` |
| `import` | 245 | `css` | readers |  | methods of `Sheet`; → `ui/internal`: counterstyleset, fontfacerules, keyframesrules; imports `rules` |
| `individualtransforms` | 80 | `css` | token-free |  | imports `computed` |
| `initialletter` | 114 | `css` | both |  | methods of `restyler`; → `ui/internal`: compute, measures; imports `computed`, `conditions` |
| `inspect` | 1019 | `css` | both |  | methods of `Transitions`, `measures`; → `ui/internal`: animations, cascade, compute, generated, logical, measures, properties, resolveelement, transitions; → `html`: hints; imports `computed`, `conditions`, `dom`, `rules`, `selectors`, `values` |
| `interactivity` | 20 | `css` | token-free |  | imports `computed` |
| `interpolate` | 1090 | `ui/internal` | token-free |  | methods of `prop`; → `css`: clippath, compute, moving, shapefunc |
| `join` | 182 | `css` | readers |  | methods of `sheetRule`; → `ui/internal`: counterstyleset, fontfacerules, keyframesrules; imports `conditions`, `rules` |
| `justification` | 39 | `css` | both |  | imports `computed` |
| `keyframesrules` | 33 | `ui/internal` | token-free |  |  |
| `keywordfamily` | 22 | `ui/internal` | engine, token leak | 1 of 1 |  |
| `keywords` | 173 | `css` | token-free |  |  |
| `late` | 389 | `css` | both |  | imports `dom`, `rules` |
| `laterandom` | 57 | `css` | readers |  |  |
| `legacygradient` | 128 | `css` | readers |  |  |
| `lengthfamily` | 20 | `ui/internal` | token-free |  | → `css`: compute, described, readlength |
| `linebreak` | 42 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute |
| `logical` | 205 | `ui/internal` | token-free |  | → `ui/style`: declaration |
| `maskborder` | 129 | `css` | token-free |  | imports `computed` |
| `math` | 439 | `css` | both |  | imports `computed`, `values` |
| `measures` | 191 | `ui/internal` | engine, token leak | 1 of 11 | → `css`: media, values; → `ui/style`: property |
| `media` | 494 | `css` | readers |  | → `ui/internal`: conditionreader; imports `conditions`, `values` |
| `mediarules` | 49 | `ui/internal` | token-free |  | → `css`: media; → `ui/style`: sheet |
| `motion` | 364 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `moving` | 179 | `css` | engine, token leak |  | methods of `Transitions`; → `ui/internal`: animations, compute, transitions; imports `computed`, `dom` |
| `movingborders` | 49 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `movingcolours` | 91 | `css` | token-free |  | imports `computed`, `values` |
| `movingimages` | 47 | `css` | engine, token leak |  | imports `computed` |
| `movingoutline` | 15 | `css` | token-free |  | imports `computed` |
| `named` | 156 | `css` | token-free |  |  |
| `namesfamily` | 149 | `ui/internal` | token-free |  | → `css`: compute, described, flagged, readnames |
| `nesting` | 153 | `css` | readers |  | imports `selectors` |
| `objectviewbox` | 204 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `opticalsizing` | 16 | `css` | token-free |  | imports `computed` |
| `origins` | 62 | `css` | engine, token leak |  | → `ui/internal`: interpolate; imports `computed` |
| `overlay` | 66 | `css` | engine, token leak |  | → `ui/internal`: compute; imports `computed`, `dom` |
| `palettemix` | 302 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `parse` | 1165 | `css` | readers |  | → `ui/internal`: animations, fontfacerules, keyframesrules, properties; imports `conditions`, `fontfaces`, `rules`, `selectors` |
| `pathdata` | 77 | `ui/internal` | token-free |  | → `css`: moving |
| `pathshape` | 137 | `ui/internal` | token-free |  |  |
| `plainfamily` | 32 | `ui/internal` | engine, token leak | 2 of 2 |  |
| `positiontry` | 229 | `ui/internal` | both | 3 of 12 | methods of `ctx`; → `css`: compute, declaration, grammar, positiontry; → `ui/style`: declaration |
| `properties` | 500 | `ui/internal` | token-free |  | → `css`: variant |
| `property` | 824 | `ui/style` | both | 11 of 39 | methods of `ctx`; → `css`: compute, expand, function, grammar, parse, property, token, values |
| `pseudo` | 373 | `css` | readers | 3 of 28 | imports `selectors` |
| `radius` | 130 | `css` | readers |  | → `ui/internal`: logical, properties |
| `random` | 548 | `css` | both |  | → `ui/internal`: compute; imports `selectors`, `values` |
| `readalign` | 42 | `css` | readers |  | imports `computed` |
| `readdisplay` | 64 | `css` | readers |  | → `ui/internal`: displayfamily; imports `computed` |
| `readelement` | 445 | `css` | readers |  | → `html`: hints; imports `computed`, `values` |
| `readfilter` | 82 | `css` | readers |  | → `ui/internal`: compute; imports `computed`, `values` |
| `readimage` | 342 | `css` | readers |  | → `ui/internal`: colourfamily; imports `computed` |
| `readlength` | 77 | `css` | readers |  | imports `computed`, `values` |
| `readnames` | 74 | `css` | readers |  | → `ui/internal`: namesfamily; imports `computed` |
| `readscrollbar` | 28 | `css` | readers |  | → `ui/internal`: scrollbarfamily |
| `readshadow` | 57 | `css` | readers |  | → `ui/internal`: colourfamily |
| `readsnap` | 44 | `css` | readers |  | → `ui/internal`: snapfamily; imports `computed` |
| `readtracks` | 148 | `css` | readers |  | imports `computed` |
| `readtransform` | 120 | `css` | readers |  |  |
| `readwhitespace` | 29 | `css` | readers |  | imports `computed` |
| `relativespecified` | 72 | `css` | readers |  | imports `values` |
| `resolveelement` | 340 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: clippath, compute, fontsizeadjust, hyphenation, readelement, readlength, values |
| `resolvefilter` | 62 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, readfilter, values |
| `resolvelength` | 88 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: calcsize, compute, readlength |
| `resolveshadow` | 45 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, readshadow |
| `resolvetracks` | 72 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, readtracks |
| `resolvetransform` | 176 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, grammar, readtransform |
| `rotate3d` | 143 | `ui/internal` | token-free |  |  |
| `ruleinsets` | 204 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `rulelists` | 294 | `css` | engine, token leak |  | → `ui/internal`: interpolate, measures; imports `computed` |
| `runningtransitions` | 68 | `ui/internal` | token-free |  |  |
| `scheme` | 204 | `css` | readers |  | imports `computed`, `values` |
| `scope` | 79 | `ui/internal` | readers | 2 of 2 |  |
| `scripted` | 156 | `ui/internal` | token-free |  | → `css`: parse, transitions |
| `scrollbar` | 204 | `ui/internal` | token-free |  | → `css`: compute; → `ui/style`: declaration |
| `scrollbarfamily` | 78 | `ui/internal` | token-free |  | → `css`: compute, described, flagged, readscrollbar |
| `scrollstate` | 75 | `css` | readers |  | imports `conditions` |
| `selector` | 852 | `css` | readers | 2 of 46 | imports `rules`, `selectors` |
| `shapefunc` | 436 | `css` | readers |  | → `ui/internal`: interpolate; imports `computed` |
| `shapeoutside` | 102 | `css` | both |  | imports `computed` |
| `shapespecified` | 278 | `css` | readers |  |  |
| `sheet` | 72 | `ui/style` | token-free |  | → `css`: function, sheettext |
| `sheetchange` | 239 | `ui/internal` | token-free |  | → `ui/style`: sheet; → `ui/selector`: selector |
| `sheetof` | 56 | `ui/style` | token-free |  | → `css`: parse |
| `sheettext` | 296 | `css` | token-free |  | methods of `Sheet`; imports `conditions`, `rules` |
| `shorthandtext` | 98 | `css` | token-free |  | methods of `Transitions`; → `ui/internal`: logical, properties, transitions; imports `dom` |
| `shorthandtext_grid` | 250 | `css` | token-free |  | → `ui/internal`: properties |
| `sizes` | 122 | `ui/media` | readers | 3 of 9 | → `css`: media, values |
| `sizetext` | 32 | `css` | token-free |  | imports `computed` |
| `snap` | 53 | `css` | engine, token leak |  | → `ui/internal`: compute, interpolate, snapfamily; imports `computed` |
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
| `stylerange` | 216 | `css` | both |  | methods of `conditionReader`; → `ui/internal`: compute, conditionreader; imports `values` |
| `subcache` | 150 | `css` | both |  | → `ui/internal`: varscache; imports `computed`, `rules` |
| `substitute` | 481 | `css` | both |  | → `ui/internal`: compute, conditionreader, properties; imports `dom` |
| `symbols` | 82 | `css` | readers |  | imports `computed`, `counterstyles` |
| `systemfonts` | 68 | `css` | readers |  |  |
| `taint` | 135 | `css` | both |  | methods of `registry` |
| `textindent` | 141 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `textmoving` | 40 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `textshadow` | 24 | `css` | token-free |  | imports `computed` |
| `texttransform` | 85 | `css` | both |  | imports `computed` |
| `textwrap` | 156 | `css` | both |  | → `ui/internal`: compute, interpolate, namesfamily, whitespacefamily; imports `computed` |
| `token` | 514 | `css` | readers |  | imports `rules` |
| `tracksmoving` | 139 | `css` | token-free |  | imports `computed` |
| `transform3d` | 164 | `ui/internal` | readers | 1 of 21 | → `css`: grammar |
| `transformlist` | 64 | `css` | token-free |  | → `ui/internal`: transform3d; imports `computed` |
| `transitionevents` | 82 | `ui/internal` | token-free |  |  |
| `transitions` | 1319 | `ui/internal` | both | 1 of 91 | → `css`: inspect, media, parse, taint, transitions; → `ui/style`: property, sheet |
| `unmatrix` | 242 | `ui/internal` | token-free |  |  |
| `urlparam` | 100 | `css` | readers |  |  |
| `values` | 371 | `css` | readers |  | imports `computed`, `values` |
| `variant` | 151 | `css` | readers |  | imports `computed` |
| `varscache` | 151 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, subcache; → `ui/style`: declaration, property |
| `vendors` | 395 | `css` | readers |  |  |
| `webkitmask` | 235 | `css` | both |  | imports `computed` |
| `whitespacefamily` | 60 | `ui/internal` | token-free |  | → `css`: compute, described, flagged, readwhitespace |
| `whitespacetrim` | 181 | `css` | both |  | imports `computed` |
| `zindexmoving` | 19 | `css` | token-free |  | imports `computed` |

<!-- end -->

## The property table

Each entry of `props`, by what builds it, under the file of the function that reads its value; one that reads in place is under the file it is written in. An entry with readers in two files counts in both, one written in a loop counts once.

<!-- cssmap: rows -->

| File of the reader | Entries, by what builds them |
|---|---|
| `anchorprops` | `anchorProp` 4 |
| `aspectratio` | `field` 1 |
| `backgroundposition` | `layered` 2 |
| `bordershape` | `field` 1 |
| `clip` | `field` 1 |
| `clipmargin` | `field` 1 |
| `clippath` | `field` 1 |
| `compute` | `alignField` 1, `autoColor` 2, `by hand` 14, `colorField` 1, `currentField` 7, `field` 9, `imageSourceField` 1, `justifyContentField` 1, `keyword` 40, `layered` 12, `lengthField` 12, `onElement` 25, `plain` 26, `ruleInsetField` 1, `selfAlignField` 4, `sizeProp` 6, `stillKeyword` 3, `synthesisProp` 4, `templateTracks` 2 |
| `containintrinsic` | `field` 2 |
| `containment` | `field` 1 |
| `content` | `by hand` 1, `field` 2, `list` 3 |
| `contentvisibility` | `keyword` 1 |
| `cornershape` | `field` 1 |
| `decoration` | `plain` 2 |
| `emphasis` | `plain` 1 |
| `families` | `plain` 1 |
| `features` | `plain` 1 |
| `flexwrap` | `plain` 1 |
| `fontface` | `plain` 1 |
| `fontstyle` | `by hand` 1 |
| `gradient` | `by hand` 1 |
| `grammar` | `by hand` 2 |
| `gridareas` | `plain` 1 |
| `gridlanes` | `plain` 1 |
| `initialletter` | `plain` 1 |
| `justification` | `plain` 6 |
| `motion` | `field` 4 |
| `objectviewbox` | `field` 1 |
| `overlay` | `field` 1 |
| `palettemix` | `plain` 1 |
| `readelement` | `onElement` 13 |
| `readfilter` | `onElement` 2 |
| `readimage` | `describedLayers` 2 |
| `readshadow` | `onElement` 2 |
| `readtracks` | `onElement` 8 |
| `readtransform` | `onElement` 4 |
| `scheme` | `plain` 1 |
| `shapeoutside` | `field` 1 |
| `snap` | `field` 2, `keyword` 2 |
| `textindent` | `by hand` 1 |
| `texttransform` | `plain` 1 |
| `textwrap` | `field` 1, `keyword` 7 |
| `webkitmask` | `layered` 2 |
| `whitespacetrim` | `plain` 1 |

<!-- end -->

These entries set a flag beside their value, so one typed value has to stand for both. Those a builder makes do too, inside it, and the count below leaves them out:

- `currentField`, for `currentcolor`: `column-rule-color`, `row-rule-color`, `-webkit-text-stroke-color`, `text-decoration-color`, `text-emphasis-color`, `outline-color` and the four `border-*-color`.
- `autoColor`, for `auto`: `accent-color`, `caret-color`.
- `templateTracks`, for `subgrid`: `grid-template-columns`, `grid-template-rows`.

`list-style-image` sets two values and no flag.

<!-- cssmap: flags -->

11 of 269 entries: `"border-" + side + "-style"`, `-webkit-font-smoothing`, `container-type`, `fontStyleProp`, `line-clamp`, `overflow-wrap`, `scrollbarColor`, `textFill`, `textIndentProp`, `visibility`, `z-index`.

<!-- end -->

## The names others use

A method goes with its type and is not listed. The game uses none.

<!-- cssmap: names -->

| Name | Goes to | Named by |
|---|---|---|
| `Agent` | `css` | `light/internal/devtools/inspector` |
| `AnimationCancel` | `ui/internal` | `ui` |
| `AnimationEnd` | `ui/internal` | `ui` |
| `AnimationIteration` | `ui/internal` | `ui` |
| `AnimationStart` | `ui/internal` | `ui` |
| `Author` | `css` | `light/internal/devtools/inspector` |
| `Browser` | `css` | `light/internal/dom`, `ui` |
| `BrowserDefault` | `html` | `ui/export` |
| `Declared` | `css` | `ui` |
| `Decode` | `css` | `ui`, `ui/internal/reftest` |
| `Default` | `html` | `ui/export` |
| `DefaultImages` | `html` | `ui` |
| `FontFaceRanks` | `ui/internal` | `ui` |
| `FontFamily` | `css` | `ui` |
| `From` | `css` | `ui` |
| `Hint` | `css` | `light/internal/devtools/inspector` |
| `Inline` | `css` | `light/internal/devtools/inspector` |
| `Join` | `css` | `ui` |
| `Load` | `css` | `ui` |
| `Match` | `css` | `light/internal/devtools/inspector`, `ui` |
| `Media` | `css` | `ui`, `ui/internal/assets`, `ui/internal/chrome` |
| `NewTransitions` | `ui/internal` | `ui` |
| `Parse` | `css` | `light/internal/dom`, `ui` |
| `ParseFades` | `css` | `ui` |
| `ParseInline` | `css` | `light/internal/dom`, `ui/kit` |
| `ParseMediaQueries` | `css` | `ui` |
| `ParseOption` | `css` | `ui` |
| `ParseRules` | `css` | `ui` |
| `ParseSelectors` | `css` | `light/internal/dom` |
| `ParseSizes` | `css` | `ui` |
| `Property` | `css` | `ui` |
| `PropertyDefinition` | `ui/style` | `ui` |
| `RunningTransition` | `ui/internal` | `ui` |
| `ScriptKeyframe` | `ui/internal` | `ui` |
| `ScriptTiming` | `ui/internal` | `ui` |
| `Scripted` | `ui/internal` | `ui` |
| `Selector` | `ui/selector` | `light/internal/dom` |
| `Sheet` | `ui/style` | `ui` |
| `SideShorthands` | `css` | `ui` |
| `TransformAt` | `css` | `ui` |
| `TransitionCancel` | `ui/internal` | `ui` |
| `TransitionEnd` | `ui/internal` | `ui` |
| `TransitionRun` | `ui/internal` | `ui` |
| `TransitionStart` | `ui/internal` | `ui` |
| `Transitions` | `ui/internal` | `ui` |
| `Warning` | `css` | `ui` |

Named by nobody outside `ui/css`, tests apart: `AnimationEvent`, `AnimationEventKind`, `AtKeyword`, `BadString`, `BadURL`, `CDC`, `CDO`, `Colon`, `Color`, `Comma`, `Component`, `Compute`, `CounterStyle`, `Declaration`, `DeclaredLonghands`, `Delim`, `Dim`, `Dimension`, `EOF`, `FadeSource`, `Function`, `Hash`, `Ident`, `Import`, `IsFadeSource`, `Kind`, `LBrace`, `LBracket`, `LParen`, `Longhand`, `LonghandsOf`, `MatchedDeclaration`, `MediaQueries`, `Number`, `Origin`, `Percentage`, `Pos`, `RBrace`, `RBracket`, `RParen`, `SelectorError`, `Semicolon`, `SheetOf`, `ShorthandOf`, `Sizes`, `Specificity`, `Specified`, `SpecifiedOf`, `String`, `Token`, `Tokenize`, `TransitionEvent`, `TransitionEventKind`, `URL`, `Units`, `Whitespace`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`.

<!-- end -->

## The files that can go today

All they hold goes to one home that may take it, and so does all they name.

<!-- cssmap: ready -->

`colourexpr.go`, `decode.go`, `keyframesrules.go`, `keywords.go`, `named.go`, `pathshape.go`

<!-- end -->

## The cycles to break first

A knot is a group of declarations that name each other in a circle, a type and its methods being one: none can leave without the rest. These cross homes, so the cut waits for them. The last column gives, in order, the types whose methods should become functions, or go to a second type, and the size of the largest knot after each.

<!-- cssmap: knots -->

| Declarations | Files | Homes | Types to part from their methods, and the largest knot then left |
|---|---|---|---|
| 559 | `align`, `alignfamily`, `anchorprops`, `animations`, `aspectratio`, `backgroundposition`, `borderimage`, `bordershape` and 94 more | `css` 360, `ui/internal` 184, `ui/style` 15 | `ctx` 460, `parser` 348, `Sheet` 326, `measures` 305, `registration` 282, `override` 47, `index` 28, `shapeReader` 18 |
| 100 | `animations`, `containerstate`, `declared`, `inspect`, `moving`, `runningtransitions`, `scripted`, `shorthandtext` and 2 more | `css` 18, `ui/internal` 82 | `Transitions` 10 |
| 89 | `compute`, `controlparts`, `counters`, `firsts`, `generated`, `initialletter`, `positiontry`, `scrollbar` and 1 more | `css` 1, `ui/internal` 88 | `restyler` 13 |
| 2 | `counterstyle` | `css` 1, `ui/style` 1 | `CounterStyle` 1 |

<!-- end -->

The files that reach each other, whatever their homes:

<!-- cssmap: tangles -->

| Files | Which |
|---|---|
| 192 | `align`, `alignfamily`, `ancestors`, `anchor`, `anchorarea`, `anchormoving`, `anchorprops`, `animations` and 184 more |

<!-- end -->

## The cut sets

Once the crossings above are gone, these are the files of each home that still need each other and so move in one step. A file that goes alone can move after what it names.

<!-- cssmap: sets -->

| Home | Files that go together | Files that go alone |
|---|---|---|
| `css` | **109**: align, anchor, anchorarea, anchorprops, anplusb, aspectratio, backgroundposition, baselines, bordershape, calcsize, clip, clipmargin, clippath, clipref, colorlayers, colors, colourread, computedmath, container, containintrinsic, containment, content, contrastcolor, cornershape, cornershorthands, counterlonghand, counterstyle, crossfade, cssom, cursor, declaration, declared, decoration, deferredcolour, emphasis, expand, fadesource, features, flexwrap, fontface, fontpalette, fontsizeadjust, fontstyle, fontsynthesis, function, gaprules, gradient, gradientmethod, grammar, gridareas, gridlanes, hyphenation, imagefunction, import, initialletter, inspect, interactivity, join, justification, late, laterandom, legacygradient, math, media, motion, moving, movingcolours, movingimages, nesting, objectviewbox, palettemix, parse, pseudo, radius, random, readalign, readelement, readlength, relativespecified, ruleinsets, scheme, scrollstate, selector, shapefunc, shapeoutside, sheettext, shorthandtext, shorthandtext_grid, specified_anchor, specified_gridflex, specifiedcolours, specifiedmath, specifiedmix, stylerange, subcache, substitute, symbols, systemfonts, taint, textindent, texttransform, textwrap, tracksmoving, urlparam, values, variant, vendors, webkitmask, whitespacetrim | anchormoving, borderimage, boxshadow, calcsizemoving, clipmask, columnwrap, contentvisibility, decode, discretemoving, families, filtertext, flexmoving, fontmoving, fontshorthand, fontstretch, fontvariations, fontweight, gapmoving, individualtransforms, keywords, maskborder, movingborders, movingoutline, named, opticalsizing, origins, overlay, readdisplay, readfilter, readimage, readnames, readscrollbar, readshadow, readsnap, readtracks, readtransform, readwhitespace, rulelists, shapespecified, sizetext, snap, spacingmoving, specified_align, specified_fonts, specified_gaprules, specified_gridtemplate, textmoving, textshadow, token, transformlist, zindexmoving |
| `ui/internal` | **29**: animations, cascade, colourfamily, compute, conditionreader, containerstate, controlparts, counters, counterstyleset, firsts, generated, gradientdraw, interpolate, lengthfamily, measures, mediarules, pathdata, positiontry, resolvelength, rotate3d, runningtransitions, scripted, scrollbar, sheetchange, stylecache, transform3d, transitionevents, transitions, unmatrix | alignfamily, ancestors, colourexpr, cycles, described, displayfamily, elementfamily, flagged, fontfacerules, imagefamily, keyframesrules, keywordfamily, linebreak, logical, namesfamily, pathshape, plainfamily, properties, resolveelement, resolvefilter, resolveshadow, resolvetracks, resolvetransform, scope, scrollbarfamily, snapfamily, stillkeyword, varscache, whitespacefamily |
| `ui/style` | **2**: property, sheet | sheetof |
| `ui/selector` |  |  |
| `ui/media` |  | sizes |
| `ui/font` |  |  |
| `html` |  | default, hints |

<!-- end -->
