# What holds ui/css together

Status: **measured** ([ember#888](https://github.com/lantervale/ember/issues/888), part of [ember#867](https://github.com/lantervale/ember/issues/867)), on ember main `d23a4170`, with the selectors moved out ([ember#892](https://github.com/lantervale/ember/issues/892)), and light's main beside it, 23 December 2026. The tables are facts of that day; the homes are those of [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md).

`tools/cssmap` reads the syntax and the types of `ui/css`, tests apart, and writes every table of this page. Measure again after a pull request that splits files:

```sh
go run ./tools/cssmap -w -users light=../light
```

The home of each file is a table by hand, `tools/cssmap/homes.go`: a file is listed where most of it goes. Whatever names `Token` or `Component` goes to `css`, from any file. When a lane moves a file's home, it changes that table.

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
| `css` | 148 | 30432 | 35 | 53 | 10 | 50 |
| `ui/internal` | 45 | 14953 | 33 | 0 | 4 | 8 |
| `ui/style` | 2 | 926 | 1 | 0 | 0 | 1 |
| `ui/selector` | 0 | 0 | 0 | 0 | 0 | 0 |
| `ui/media` | 1 | 122 | 0 | 1 | 0 | 0 |
| `ui/font` | 1 | 181 | 0 | 1 | 0 | 0 |
| `html` | 2 | 1024 | 2 | 0 | 0 | 0 |

<!-- end -->

The token-free files of `css` write values back as text: they hold no token, and 0299 gives them to the language all the same.

## What crosses, home by home

Each time a declaration names one of another home. A constant is left out here and below: each home can have its own.

<!-- cssmap: edges -->

| From | To | 0299 allows it | Times | What is named, the most first |
|---|---|---|---|---|
| `css` | `ui/internal` | no | 425 | `interp`, `shorthands`, `Transitions`, `anim`, `same`, `lerpf`, `colourExpr`, `ctx.units` and 175 more |
| `ui/internal` | `css` | no | 249 | `ctx`, `Media`, `prop`, `Dim`, `Warning`, `colour`, `sourceOf`, `Parse` and 87 more |
| `ui/internal` | `ui/style` | no | 103 | `Declaration`, `Sheet`, `Keyframes`, `Rule`, `newRegistry`, `registry.get`, `CounterStyle`, `Keyframe` and 9 more |
| `ui/style` | `css` | no | 29 | `Color`, `Pos`, `customFunction`, `ctx`, `rgbText`, `Dim`, `Tokenize`, `clamp01` and 13 more |
| `ui/internal` | `ui/selector` | no | 10 | `Selector`, `Specificity` |
| `ui/media` | `css` | no | 6 | `Media`, `Dim`, `Units`, `relUnit` |
| `css` | `html` | no | 4 | `cssString`, `hints` |
| `html` | `css` | no | 3 | `ParseInline`, `isHex`, `named` |
| `ui/internal` | `html` | no | 2 | `hintSource`, `hintedBelow` |
| `ui/font` | `css` | no | 2 | `Color`, `rgbText` |
| `ui/font` | `ui/style` | no | 1 | `Sheet` |
| `ui/style` | `ui/font` | no | 1 | `FontPaletteValues` |
| `ui/internal` | `ui/media` | no | 1 | `initialUnits` |
| `css` | `ui/style` | yes | 105 | `Declaration`, `Sheet`, `cssWide`, `syntax`, `Rule`, `parseSyntax`, `syntaxKind`, `CounterStyle` and 16 more |
| `css` | `ui/selector` | yes | 14 | `Selector` |
| `ui/style` | `ui/internal` | yes | 6 | `ctx.units`, `fontFaceRule`, `index`, `initialStyle`, `measures`, `scopeRule` |
| `css` | `ui/font` | yes | 4 | `FontPaletteValues`, `PaletteOverride`, `paletteRules` |
| `css` | `ui/media` | yes | 3 | `MediaQueries`, `Sizes`, `sourceSize` |
| `ui/media` | `ui/internal` | yes | 2 | `matches`, `viewportSubject` |
| `ui/style` | `ui/selector` | yes | 1 | `Selector` |
| `html` | `ui/style` | yes | 1 | `Declaration` |

<!-- end -->

## Each file

*Leaves it* counts the declarations that go to another home than the file's: those that hold a token in a file of the engine, and the few 0299 names. *What stops the rest* tells, for those that stay, the types whose methods would part from them, the files they name in a home theirs may not import, and the internal packages a home outside `ui` cannot.

<!-- cssmap: files -->

| File | Lines | Goes to | Holds | Leaves it | What stops the rest |
|---|---|---|---|---|---|
| `align` | 219 | `css` | both |  | → `ui/internal`: compute, interpolate, properties; imports `computed` |
| `ancestors` | 142 | `ui/internal` | token-free |  | → `ui/selector`: selector |
| `anchor` | 99 | `css` | readers |  | imports `computed`, `values` |
| `anchorarea` | 223 | `css` | readers |  |  |
| `anchormoving` | 170 | `css` | both |  | imports `computed` |
| `anchorprops` | 406 | `css` | both |  | → `ui/internal`: interpolate, logical; imports `computed` |
| `animations` | 660 | `ui/internal` | token-free |  | methods of `prop`; → `css`: compute, declaration, parse, transitions; → `ui/style`: declaration, property, sheet |
| `anplusb` | 98 | `css` | readers |  |  |
| `aspectratio` | 88 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `backgroundposition` | 146 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `baselines` | 76 | `css` | engine, token leak |  | → `ui/internal`: interpolate; imports `computed` |
| `borderimage` | 50 | `css` | engine, token leak |  | → `ui/internal`: interpolate; imports `computed` |
| `bordershape` | 176 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `boxshadow` | 31 | `css` | token-free |  | imports `computed` |
| `calcsize` | 285 | `css` | both |  | → `ui/internal`: compute, interpolate; imports `computed`, `values` |
| `calcsizemoving` | 35 | `css` | token-free |  | imports `computed` |
| `cascade` | 939 | `ui/internal` | token-free |  | methods of `Sheet`; → `css`: compute, declaration; → `ui/style`: declaration, sheet; → `ui/selector`: selector |
| `clip` | 101 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `clipmargin` | 114 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `clipmask` | 84 | `css` | token-free |  | imports `computed` |
| `clippath` | 699 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `outline` |
| `clipref` | 212 | `css` | both |  | imports `computed`, `dom`, `outline` |
| `colorlayers` | 33 | `css` | readers |  | imports `blend` |
| `colors` | 330 | `css` | readers |  | → `ui/internal`: colourexpr; imports `values` |
| `colourexpr` | 32 | `ui/internal` | token-free |  |  |
| `colourfamily` | 258 | `ui/internal` | both | 4 of 15 | methods of `ctx`; → `css`: colors, colourfamily, compute, described, values |
| `colourread` | 469 | `css` | readers |  | → `ui/internal`: colourexpr; imports `values` |
| `columnwrap` | 20 | `css` | token-free |  | imports `computed` |
| `compute` | 4498 | `ui/internal` | both | 68 of 216 | methods of `ctx`, `prop`; → `css`: colourfamily, compute, declaration, decoration, described, features, grammar, keywordfamily, late, media, overlay, parse, taint, token, values; → `ui/style`: declaration, property, sheet; → `html`: hints |
| `computedmath` | 214 | `css` | engine, token leak |  | → `ui/internal`: compute; imports `computed`, `values` |
| `conditionreader` | 116 | `ui/internal` | token-free |  | → `css`: media, stylerange, values; → `ui/media`: sizes |
| `container` | 124 | `css` | readers |  | → `ui/internal`: conditionreader; imports `conditions`, `values` |
| `containerstate` | 234 | `ui/internal` | token-free |  | → `css`: values; → `ui/style`: sheet |
| `containintrinsic` | 145 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `containment` | 132 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `content` | 306 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `dom` |
| `contentvisibility` | 58 | `css` | token-free |  | → `ui/internal`: compute, interpolate; imports `computed` |
| `contrastcolor` | 26 | `css` | readers |  |  |
| `controlparts` | 150 | `ui/internal` | token-free |  |  |
| `cornershape` | 201 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `cornershorthands` | 231 | `css` | readers |  | → `ui/internal`: properties |
| `counterlonghand` | 61 | `css` | readers |  | imports `computed` |
| `counters` | 393 | `ui/internal` | token-free |  |  |
| `counterstyle` | 376 | `css` | readers | 1 of 26 | methods of `CounterStyle`; imports `computed`, `counterstyles`, `values` |
| `counterstyleset` | 72 | `ui/internal` | token-free |  | methods of `Sheet`; → `css`: counterstyle, media, parse; → `ui/style`: counterstyle, sheet |
| `crossfade` | 194 | `css` | both |  | → `ui/internal`: transitions; imports `computed`, `values` |
| `cssom` | 172 | `css` | readers |  | → `ui/internal`: logical, properties; imports `rules` |
| `cursor` | 99 | `css` | readers |  |  |
| `cycles` | 84 | `ui/internal` | both | 3 of 5 | methods of `ctx`; → `css`: compute, declaration, grammar |
| `declaration` | 184 | `css` | readers | 1 of 14 | → `ui/internal`: compute, logical, properties; imports `rules` |
| `declared` | 434 | `css` | both |  | methods of `Transitions`; → `ui/internal`: properties, transitions; imports `computed`, `dom`, `rules`, `selectors` |
| `decode` | 80 | `css` | token-free |  |  |
| `decoration` | 204 | `css` | both |  | imports `computed`, `selectors` |
| `default` | 408 | `html` | token-free |  |  |
| `deferredcolour` | 272 | `css` | readers |  | imports `computed`, `values` |
| `described` | 101 | `ui/internal` | both | 4 of 5 | → `css`: calcsize, compute, described |
| `discretemoving` | 187 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `elementfamily` | 28 | `ui/internal` | engine, token leak | 2 of 2 |  |
| `emphasis` | 178 | `css` | both |  | → `html`: hints; imports `computed` |
| `expand` | 902 | `css` | readers |  | → `ui/internal`: properties |
| `fadesource` | 60 | `css` | token-free |  | → `ui/internal`: gradientdraw; imports `computed`, `values` |
| `families` | 33 | `css` | readers |  | imports `computed` |
| `features` | 151 | `css` | both |  | imports `computed`, `fontfaces` |
| `filtertext` | 75 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `firsts` | 382 | `ui/internal` | token-free |  | → `css`: compute, content, initialletter |
| `flexmoving` | 31 | `css` | token-free |  | imports `computed` |
| `flexwrap` | 122 | `css` | both |  | imports `computed` |
| `fontface` | 419 | `css` | readers |  | imports `computed`, `fontfaces`, `rules` |
| `fontfacerules` | 70 | `ui/internal` | token-free |  | methods of `Sheet`; → `ui/style`: sheet |
| `fontmoving` | 47 | `css` | token-free |  | imports `computed` |
| `fontpalette` | 181 | `ui/font` | readers | 2 of 8 | methods of `Sheet`; → `css`: values; → `ui/style`: sheet |
| `fontshorthand` | 114 | `css` | readers |  |  |
| `fontsizeadjust` | 148 | `css` | both |  | → `ui/internal`: interpolate, measures; imports `computed`, `conditions` |
| `fontstretch` | 13 | `css` | token-free |  | imports `computed` |
| `fontstyle` | 161 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `fontsynthesis` | 159 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `fontvariations` | 64 | `css` | token-free |  | → `ui/internal`: interpolate; → `html`: hints; imports `computed` |
| `fontweight` | 11 | `css` | token-free |  | imports `computed` |
| `function` | 346 | `css` | both |  | methods of `registry`; → `ui/internal`: conditionreader; imports `conditions` |
| `gapmoving` | 27 | `css` | token-free |  | imports `computed` |
| `gaprules` | 241 | `css` | readers |  | imports `computed` |
| `generated` | 378 | `ui/internal` | token-free |  | → `css`: compute, content, overlay |
| `gradient` | 407 | `css` | both |  | → `ui/internal`: compute, gradientdraw; imports `computed`, `values` |
| `gradientdraw` | 229 | `ui/internal` | token-free |  | → `css`: colors, gradientmethod |
| `gradientmethod` | 268 | `css` | both |  | imports `computed` |
| `grammar` | 1653 | `css` | readers |  | → `ui/internal`: logical, properties; imports `values` |
| `gridareas` | 273 | `css` | readers |  | imports `computed` |
| `gridlanes` | 115 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `hints` | 616 | `html` | token-free |  | → `css`: named, parse, token; imports `dom`, `selectors` |
| `hyphenation` | 182 | `css` | both |  | → `ui/internal`: interpolate; → `html`: hints; imports `computed` |
| `imagefunction` | 178 | `css` | both |  | imports `computed` |
| `import` | 245 | `css` | readers |  | methods of `Sheet`; → `ui/internal`: counterstyleset, fontfacerules; imports `rules` |
| `individualtransforms` | 79 | `css` | token-free |  | imports `computed` |
| `initialletter` | 114 | `css` | both |  | methods of `restyler`; → `ui/internal`: compute, measures; imports `computed`, `conditions` |
| `inspect` | 1016 | `css` | both |  | methods of `Transitions`, `measures`; → `ui/internal`: animations, cascade, compute, generated, logical, measures, properties, scope, transitions; → `html`: hints; imports `computed`, `conditions`, `dom`, `rules`, `selectors`, `values` |
| `interactivity` | 19 | `css` | token-free |  | imports `computed` |
| `interpolate` | 1089 | `ui/internal` | token-free |  | methods of `prop`; → `css`: clippath, compute, moving, shapefunc |
| `join` | 196 | `css` | readers |  | methods of `Rule`; → `ui/internal`: counterstyleset, fontfacerules; imports `conditions`, `rules` |
| `justification` | 39 | `css` | engine, token leak |  | imports `computed` |
| `keywordfamily` | 22 | `ui/internal` | engine, token leak | 1 of 1 |  |
| `keywords` | 171 | `css` | token-free |  |  |
| `late` | 398 | `css` | both |  | imports `dom`, `rules` |
| `legacygradient` | 128 | `css` | readers |  |  |
| `lengthfamily` | 19 | `ui/internal` | token-free |  | → `css`: compute, described, readlength |
| `linebreak` | 41 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute |
| `logical` | 204 | `ui/internal` | token-free |  | → `ui/style`: declaration |
| `maskborder` | 128 | `css` | token-free |  | imports `computed` |
| `math` | 385 | `css` | both |  | imports `computed`, `values` |
| `measures` | 191 | `ui/internal` | engine, token leak | 1 of 11 | → `css`: media, values; → `ui/style`: property |
| `media` | 494 | `css` | readers |  | → `ui/internal`: conditionreader; imports `conditions`, `values` |
| `mediarules` | 48 | `ui/internal` | token-free |  | → `css`: media; → `ui/style`: sheet |
| `motion` | 364 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `moving` | 179 | `css` | engine, token leak |  | methods of `Transitions`; → `ui/internal`: animations, compute, transitions; imports `computed`, `dom` |
| `movingborders` | 48 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `movingcolours` | 90 | `css` | token-free |  | imports `computed`, `values` |
| `movingimages` | 41 | `css` | engine, token leak |  | imports `computed` |
| `movingoutline` | 14 | `css` | token-free |  | imports `computed` |
| `named` | 155 | `css` | token-free |  |  |
| `nesting` | 153 | `css` | readers |  | imports `selectors` |
| `objectviewbox` | 204 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `opticalsizing` | 15 | `css` | token-free |  | imports `computed` |
| `origins` | 69 | `css` | engine, token leak |  | → `ui/internal`: interpolate; imports `computed` |
| `overlay` | 66 | `css` | engine, token leak |  | → `ui/internal`: compute; imports `computed`, `dom` |
| `palettemix` | 302 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `values` |
| `parse` | 1152 | `css` | readers |  | → `ui/internal`: animations, fontfacerules, properties, pseudo, scope; imports `conditions`, `fontfaces`, `rules`, `selectors` |
| `pathdata` | 76 | `ui/internal` | token-free |  | → `css`: moving |
| `pathshape` | 136 | `ui/internal` | token-free |  |  |
| `plainfamily` | 31 | `ui/internal` | engine, token leak | 2 of 2 |  |
| `positiontry` | 235 | `ui/internal` | both | 4 of 13 | methods of `ctx`; → `css`: compute, declaration, grammar, positiontry; → `ui/style`: declaration, positiontry |
| `properties` | 499 | `ui/internal` | token-free |  | → `css`: variant |
| `property` | 824 | `ui/style` | both | 11 of 39 | methods of `ctx`; → `css`: compute, expand, function, grammar, parse, property, token, values |
| `pseudo` | 373 | `css` | readers | 3 of 28 | imports `selectors` |
| `radius` | 130 | `css` | readers |  | → `ui/internal`: logical, properties |
| `random` | 548 | `css` | both |  | → `ui/internal`: compute; imports `selectors`, `values` |
| `readelement` | 243 | `css` | readers |  | imports `values` |
| `readlength` | 102 | `css` | readers |  | imports `computed` |
| `readshadow` | 57 | `css` | readers |  | → `ui/internal`: colourfamily |
| `relativespecified` | 72 | `css` | readers |  | imports `values` |
| `resolveelement` | 165 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, readelement, readlength, values |
| `resolvelength` | 64 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: calcsize, compute, readlength |
| `resolveshadow` | 44 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, readshadow |
| `rotate3d` | 142 | `ui/internal` | token-free |  |  |
| `ruleinsets` | 204 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `rulelists` | 294 | `css` | engine, token leak |  | → `ui/internal`: interpolate, measures; imports `computed` |
| `runningtransitions` | 67 | `ui/internal` | token-free |  |  |
| `scheme` | 204 | `css` | readers |  | imports `computed`, `values` |
| `scope` | 191 | `ui/internal` | both | 2 of 10 | → `ui/selector`: selector |
| `scripted` | 153 | `ui/internal` | token-free |  | → `css`: parse, transitions; → `ui/style`: sheet |
| `scrollbar` | 203 | `ui/internal` | token-free |  | → `css`: compute; → `ui/style`: declaration |
| `scrollstate` | 75 | `css` | readers |  | imports `conditions` |
| `selector` | 852 | `css` | readers | 2 of 46 | imports `rules`, `selectors` |
| `shapefunc` | 436 | `css` | readers |  | → `ui/internal`: interpolate; imports `computed` |
| `shapeoutside` | 102 | `css` | both |  | imports `computed` |
| `shapespecified` | 278 | `css` | readers |  |  |
| `sheet` | 102 | `ui/style` | token-free |  | → `css`: function, sheettext, token; → `ui/font`: fontpalette |
| `sheetchange` | 238 | `ui/internal` | token-free |  | → `ui/style`: sheet; → `ui/selector`: selector |
| `sheettext` | 291 | `css` | token-free |  | methods of `Sheet`; → `ui/internal`: scope; imports `conditions` |
| `shorthandtext` | 97 | `css` | token-free |  | methods of `Transitions`; → `ui/internal`: logical, properties, transitions; imports `dom` |
| `shorthandtext_grid` | 249 | `css` | token-free |  | → `ui/internal`: properties |
| `sizes` | 122 | `ui/media` | readers | 3 of 9 | → `css`: media, values |
| `sizetext` | 31 | `css` | token-free |  | imports `computed` |
| `snap` | 83 | `css` | engine, token leak |  | → `ui/internal`: compute, interpolate; imports `computed` |
| `spacingmoving` | 29 | `css` | token-free |  | imports `computed` |
| `specified_align` | 49 | `css` | readers |  | → `ui/internal`: properties |
| `specified_anchor` | 35 | `css` | readers |  |  |
| `specified_fonts` | 3 | `css` | token-free |  |  |
| `specified_gaprules` | 94 | `css` | readers |  | → `ui/internal`: properties |
| `specified_gridflex` | 262 | `css` | readers |  | → `ui/internal`: properties |
| `specified_gridtemplate` | 134 | `css` | readers |  |  |
| `specifiedcolours` | 123 | `css` | readers |  | imports `values` |
| `specifiedmath` | 642 | `css` | readers |  | imports `computed` |
| `specifiedmix` | 107 | `css` | readers |  |  |
| `stylecache` | 328 | `ui/internal` | token-free |  | → `css`: compute, overlay; → `ui/style`: declaration, sheet |
| `stylerange` | 216 | `css` | both |  | methods of `conditionReader`; → `ui/internal`: compute, conditionreader; imports `values` |
| `subcache` | 150 | `css` | both |  | → `ui/internal`: varscache; imports `computed`, `rules` |
| `substitute` | 439 | `css` | both |  | → `ui/internal`: compute, conditionreader, properties; imports `dom` |
| `symbols` | 82 | `css` | readers |  | imports `computed`, `counterstyles` |
| `systemfonts` | 68 | `css` | readers |  |  |
| `taint` | 135 | `css` | both |  | methods of `registry` |
| `textindent` | 141 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `textmoving` | 39 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `textshadow` | 23 | `css` | token-free |  | imports `computed` |
| `texttransform` | 85 | `css` | both |  | imports `computed` |
| `textwrap` | 183 | `css` | both |  | → `ui/internal`: compute, interpolate; imports `computed` |
| `token` | 514 | `css` | readers |  | imports `rules` |
| `tracksmoving` | 138 | `css` | token-free |  | imports `computed` |
| `transform3d` | 211 | `ui/internal` | both | 3 of 23 | → `css`: grammar |
| `transformlist` | 63 | `css` | token-free |  | → `ui/internal`: transform3d; imports `computed` |
| `transitionevents` | 81 | `ui/internal` | token-free |  |  |
| `transitions` | 1318 | `ui/internal` | both | 1 of 91 | → `css`: inspect, media, parse, taint, transitions; → `ui/style`: property, sheet |
| `unmatrix` | 241 | `ui/internal` | token-free |  |  |
| `urlparam` | 100 | `css` | readers |  |  |
| `values` | 371 | `css` | readers |  | imports `computed`, `values` |
| `variant` | 151 | `css` | both |  | imports `computed` |
| `varscache` | 150 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute, subcache; → `ui/style`: declaration, property |
| `vendors` | 395 | `css` | readers |  |  |
| `webkitmask` | 235 | `css` | both |  | imports `computed` |
| `whitespacetrim` | 181 | `css` | both |  | imports `computed` |
| `zindexmoving` | 18 | `css` | token-free |  | imports `computed` |

<!-- end -->

## The property table

Each entry of `props`, by what builds it, under the file of the function that reads its value; one that reads in place is under the file it is written in. An entry with readers in two files counts in both, one written in a loop counts once.

<!-- cssmap: rows -->

| File of the reader | Entries, by what builds them |
|---|---|
| `anchorprops` | `anchorProp` 7 |
| `aspectratio` | `field` 1 |
| `backgroundposition` | `layered` 2 |
| `baselines` | `field` 1 |
| `bordershape` | `field` 1 |
| `clip` | `field` 1 |
| `clipmargin` | `field` 1 |
| `clippath` | `field` 1 |
| `compute` | `alignField` 1, `autoColor` 2, `by hand` 20, `colorField` 1, `currentField` 7, `field` 40, `imageSourceField` 1, `justifyContentField` 1, `keyword` 40, `layered` 12, `lengthField` 12, `onElement` 14, `plain` 21, `ruleInsetField` 1, `selfAlignField` 4, `sizeProp` 6, `synthesisProp` 4, `templateTracks` 2 |
| `containintrinsic` | `field` 2 |
| `containment` | `field` 1 |
| `content` | `by hand` 2, `field` 2, `list` 3 |
| `contentvisibility` | `keyword` 1 |
| `cornershape` | `field` 1 |
| `decoration` | `plain` 2 |
| `emphasis` | `field` 2 |
| `families` | `plain` 1 |
| `features` | `field` 1 |
| `flexwrap` | `field` 2 |
| `fontface` | `field` 1 |
| `fontsizeadjust` | `field` 1 |
| `fontstyle` | `by hand` 1 |
| `gradient` | `by hand` 1, `layered` 2 |
| `grammar` | `by hand` 4 |
| `gridareas` | `plain` 1 |
| `gridlanes` | `plain` 1 |
| `hyphenation` | `field` 4 |
| `initialletter` | `field` 1 |
| `justification` | `field` 6 |
| `motion` | `field` 4 |
| `objectviewbox` | `field` 1 |
| `origins` | `field` 1 |
| `overlay` | `field` 1 |
| `palettemix` | `field` 1 |
| `readelement` | `onElement` 5 |
| `readshadow` | `onElement` 2 |
| `scheme` | `field` 1 |
| `shapeoutside` | `field` 1 |
| `snap` | `field` 2, `keyword` 2 |
| `textindent` | `by hand` 1 |
| `texttransform` | `field` 1 |
| `textwrap` | `by hand` 3, `field` 1, `keyword` 7 |
| `webkitmask` | `layered` 2 |
| `whitespacetrim` | `field` 1 |

<!-- end -->

These entries set a flag beside their value, so one typed value has to stand for both. Those a builder makes do too, inside it, and the count below leaves them out:

- `currentField`, for `currentcolor`: `column-rule-color`, `row-rule-color`, `-webkit-text-stroke-color`, `text-decoration-color`, `text-emphasis-color`, `outline-color` and the four `border-*-color`.
- `autoColor`, for `auto`: `accent-color`, `caret-color`.
- `templateTracks`, for `subgrid`: `grid-template-columns`, `grid-template-rows`.

`list-style-image` sets two values and no flag.

<!-- cssmap: flags -->

17 of 283 entries: `"border-" + side + "-style"`, `-webkit-font-smoothing`, `container-type`, `display`, `fontStyleProp`, `hyphenate-character`, `line-clamp`, `overflow-wrap`, `quotes`, `scroll-snap-type`, `scrollbar-width`, `scrollbarColor`, `scrollbarGutter`, `textFill`, `textIndentProp`, `visibility`, `z-index`.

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
| `Declaration` | `ui/style` | `light/internal/dom` |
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
| `LonghandsOf` | `css` | `light/internal/dom` |
| `Match` | `css` | `light/internal/devtools/inspector`, `ui` |
| `Media` | `css` | `light/internal/dom`, `ui`, `ui/internal/assets`, `ui/internal/chrome` |
| `MediaQueries` | `ui/media` | `light/internal/dom` |
| `NewTransitions` | `ui/internal` | `ui` |
| `Parse` | `css` | `light/internal/dom`, `ui` |
| `ParseFades` | `css` | `ui` |
| `ParseInline` | `css` | `light/internal/dom`, `ui/kit` |
| `ParseMediaQueries` | `css` | `light/internal/dom`, `ui` |
| `ParseOption` | `css` | `ui` |
| `ParseRules` | `css` | `ui` |
| `ParseSelectors` | `css` | `light/internal/app`, `light/internal/dom` |
| `ParseSizes` | `css` | `ui` |
| `Property` | `css` | `ui` |
| `PropertyDefinition` | `ui/style` | `light/internal/dom`, `ui` |
| `RunningTransition` | `ui/internal` | `ui` |
| `ScriptKeyframe` | `ui/internal` | `ui` |
| `ScriptTiming` | `ui/internal` | `ui` |
| `Scripted` | `ui/internal` | `ui` |
| `Selector` | `ui/selector` | `light/internal/dom` |
| `Sheet` | `ui/style` | `ui` |
| `ShorthandOf` | `css` | `light/internal/dom` |
| `SideShorthands` | `css` | `ui` |
| `TransformAt` | `css` | `ui` |
| `TransitionCancel` | `ui/internal` | `ui` |
| `TransitionEnd` | `ui/internal` | `ui` |
| `TransitionRun` | `ui/internal` | `ui` |
| `TransitionStart` | `ui/internal` | `ui` |
| `Transitions` | `ui/internal` | `ui` |
| `Warning` | `css` | `ui` |

Named by nobody outside `ui/css`, tests apart: `AnimationEvent`, `AnimationEventKind`, `AtKeyword`, `BadString`, `BadURL`, `CDC`, `CDO`, `Colon`, `Color`, `Comma`, `Component`, `Compute`, `CounterStyle`, `DeclaredLonghands`, `Delim`, `Dim`, `Dimension`, `EOF`, `FadeSource`, `FontPaletteValues`, `Function`, `Hash`, `Ident`, `Import`, `IsFadeSource`, `Keyframe`, `Keyframes`, `Kind`, `LBrace`, `LBracket`, `LParen`, `Longhand`, `MatchedDeclaration`, `Number`, `Origin`, `PaletteOverride`, `Percentage`, `Pos`, `PositionTry`, `RBrace`, `RBracket`, `RParen`, `Rule`, `SelectorError`, `Semicolon`, `Sizes`, `Specificity`, `Specified`, `SpecifiedOf`, `String`, `Token`, `Tokenize`, `TransitionEvent`, `TransitionEventKind`, `URL`, `Units`, `Whitespace`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`.

<!-- end -->

## The files that can go today

All they hold goes to one home that may take it, and so does all they name.

<!-- cssmap: ready -->

`colourexpr.go`, `decode.go`, `default.go`, `keywords.go`, `named.go`, `pathshape.go`

<!-- end -->

## The cycles to break first

A knot is a group of declarations that name each other in a circle, a type and its methods being one: none can leave without the rest. These cross homes, so the cut waits for them. The last column gives, in order, the types whose methods should become functions, or go to a second type, and the size of the largest knot after each.

<!-- cssmap: knots -->

| Declarations | Files | Homes | Types to part from their methods, and the largest knot then left |
|---|---|---|---|
| 522 | `align`, `anchorprops`, `animations`, `aspectratio`, `backgroundposition`, `baselines`, `borderimage`, `bordershape` and 91 more | `css` 387, `ui/internal` 119, `ui/style` 15, `ui/font` 1 | `ctx` 426, `parser` 314, `Sheet` 292, `measures` 271, `registration` 248, `override` 39, `index` 28, `shapeReader` 18 |
| 100 | `animations`, `containerstate`, `declared`, `inspect`, `moving`, `runningtransitions`, `scripted`, `shorthandtext` and 2 more | `css` 18, `ui/internal` 82 | `Transitions` 10 |
| 89 | `compute`, `controlparts`, `counters`, `firsts`, `generated`, `initialletter`, `positiontry`, `scrollbar` and 1 more | `css` 1, `ui/internal` 88 | `restyler` 13 |
| 2 | `counterstyle` | `css` 1, `ui/style` 1 | `CounterStyle` 1 |

<!-- end -->

The files that reach each other, whatever their homes:

<!-- cssmap: tangles -->

| Files | Which |
|---|---|
| 168 | `align`, `ancestors`, `anchor`, `anchorarea`, `anchormoving`, `anchorprops`, `animations`, `anplusb` and 160 more |

<!-- end -->

## The cut sets

Once the crossings above are gone, these are the files of each home that still need each other and so move in one step. A file that goes alone can move after what it names.

<!-- cssmap: sets -->

| Home | Files that go together | Files that go alone |
|---|---|---|
| `css` | **104**: align, anchor, anchorarea, anchorprops, anplusb, aspectratio, backgroundposition, baselines, bordershape, calcsize, clip, clipmargin, clippath, clipref, colorlayers, colors, colourread, computedmath, container, containintrinsic, containment, content, contrastcolor, cornershape, cornershorthands, counterlonghand, counterstyle, crossfade, cssom, cursor, declaration, declared, decoration, deferredcolour, emphasis, expand, fadesource, features, flexwrap, fontface, fontsizeadjust, fontstyle, fontsynthesis, function, gaprules, gradient, gradientmethod, grammar, gridareas, gridlanes, hyphenation, imagefunction, import, initialletter, inspect, interactivity, join, justification, late, legacygradient, math, media, motion, moving, movingcolours, movingimages, nesting, objectviewbox, palettemix, parse, pseudo, radius, random, relativespecified, ruleinsets, scheme, scrollstate, selector, shapefunc, shapeoutside, sheettext, shorthandtext, shorthandtext_grid, specified_anchor, specified_gridflex, specifiedcolours, specifiedmath, specifiedmix, stylerange, subcache, substitute, symbols, systemfonts, taint, textindent, texttransform, textwrap, tracksmoving, urlparam, values, variant, vendors, webkitmask, whitespacetrim | anchormoving, borderimage, boxshadow, calcsizemoving, clipmask, columnwrap, contentvisibility, decode, discretemoving, families, filtertext, flexmoving, fontmoving, fontshorthand, fontstretch, fontvariations, fontweight, gapmoving, individualtransforms, keywords, maskborder, movingborders, movingoutline, named, opticalsizing, origins, overlay, readelement, readlength, readshadow, rulelists, shapespecified, sizetext, snap, spacingmoving, specified_align, specified_fonts, specified_gaprules, specified_gridtemplate, textmoving, textshadow, token, transformlist, zindexmoving |
| `ui/internal` | **29**: animations, cascade, colourfamily, compute, conditionreader, containerstate, controlparts, counters, counterstyleset, firsts, generated, gradientdraw, interpolate, lengthfamily, measures, mediarules, pathdata, positiontry, resolvelength, rotate3d, runningtransitions, scripted, scrollbar, sheetchange, stylecache, transform3d, transitionevents, transitions, unmatrix | ancestors, colourexpr, cycles, described, elementfamily, fontfacerules, keywordfamily, linebreak, logical, pathshape, plainfamily, properties, resolveelement, resolveshadow, scope, varscache |
| `ui/style` | **2**: property, sheet |  |
| `ui/selector` |  |  |
| `ui/media` |  | sizes |
| `ui/font` |  | fontpalette |
| `html` |  | default, hints |

<!-- end -->
