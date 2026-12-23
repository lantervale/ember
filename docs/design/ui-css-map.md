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
- **The engine names what 0299 puts above it.** `ui/internal` imports nothing above it, yet the cascade and the animations work on `Declaration`, `Sheet` and `Rule`. The record settles it: those types are defined under `ui/internal`, and `ui/style`, `ui/selector` and `ui/media` give them their public names.
- **The selectors have left.** Their types and their matching are in `ui/internal/selectors`, and the two circles they were in are gone. `ui/css` keeps their parser, their CSSOM text and two aliases, `Selector` and `Specificity`: the engine's files still name the first, and can name `selectors.Selector` instead. The lists of what a pseudo-element takes stand in `pseudo.go` beside the parser's table, and the cascade asks them: they go with the property table.
- **The conditions have left.** What `@media` and `@container` ask, and how it is answered, is in `ui/internal/conditions`, with the facts `ui/media` names. `ui/css` keeps the readers. A length or a compared style value stays behind a field the engine cannot open, which `conditionreader.go` answers until `Dim` moves and late values come (ember#900).
- **The language names what it cannot import.** `css` is outside `ui`, so it cannot see `ui/internal`, and most of its files import today's `ui/internal/computed` for the computed style. `Dim` is the engine name it uses most: the maths of a value needs a public home in `ui/style`.
- **Six files can go today** without a change: they are listed below. The others wait for a knot.

## The files by home

Token-free is the guard's list (`withoutcss_test.go`). Of the others, *readers* never name the engine (`Computed`, `Node`, `ctx`, `measures`, `restyler`, `Transitions`), *engine, token leak* name it in every declaration that holds a token, and *both* are phase 3's splits.

<!-- cssmap: homes -->

| Home | Files | Lines | Token-free | Readers | Engine, token leak | Both |
|---|---|---|---|---|---|---|
| `css` | 141 | 29234 | 34 | 46 | 11 | 50 |
| `ui/internal` | 39 | 15400 | 28 | 1 | 2 | 8 |
| `ui/style` | 3 | 1011 | 1 | 1 | 0 | 1 |
| `ui/selector` | 0 | 0 | 0 | 0 | 0 | 0 |
| `ui/media` | 1 | 120 | 0 | 1 | 0 | 0 |
| `ui/font` | 2 | 791 | 0 | 2 | 0 | 0 |
| `html` | 3 | 1554 | 2 | 1 | 0 | 0 |

<!-- end -->

The token-free files of `css` write values back as text: they hold no token, and 0299 gives them to the language all the same.

## What crosses, home by home

Each time a declaration names one of another home. A constant is left out here and below: each home can have its own.

<!-- cssmap: edges -->

| From | To | 0299 allows it | Times | What is named, the most first |
|---|---|---|---|---|
| `css` | `ui/internal` | no | 640 | `Dim`, `shorthands`, `interp`, `anim`, `typePercent`, `Transitions`, `typeNumber`, `Dim.Absolute` and 197 more |
| `ui/internal` | `css` | no | 223 | `ctx`, `colour`, `Sheet.indexed`, `Media`, `prop`, `Warning`, `calcParser`, `easing` and 82 more |
| `ui/internal` | `ui/style` | no | 96 | `Declaration`, `Sheet`, `Keyframes`, `Rule`, `newRegistry`, `registry.get`, `Keyframe`, `registration` and 8 more |
| `ui/style` | `css` | no | 22 | `Pos`, `customFunction`, `Component`, `ctx`, `join`, `Tokenize`, `componentsOf`, `ctx.typed` and 5 more |
| `css` | `html` | no | 19 | `styleName`, `cssString`, `counterStyles`, `counterStylesWithin`, `enoughSymbols`, `CounterStyle.String`, `counterStyles.lookup`, `fixedStyles` and 3 more |
| `ui/internal` | `html` | no | 11 | `counterStyles`, `authorStyles`, `counterStylesOn`, `counterStyles.marker`, `counterStyles.represent`, `hintSource`, `hintedBelow` |
| `html` | `css` | no | 10 | `Media`, `Component.String`, `Parse`, `ParseInline`, `counterStyles.descriptors`, `counterStyles.system`, `isHex`, `named` and 1 more |
| `ui/internal` | `ui/selector` | no | 10 | `Selector`, `Specificity` |
| `ui/font` | `ui/style` | no | 3 | `Sheet` |
| `ui/media` | `css` | no | 3 | `Media` |
| `ui/style` | `ui/font` | no | 2 | `FontFace`, `FontPaletteValues` |
| `html` | `ui/internal` | no | 2 | `matches` |
| `ui/internal` | `ui/media` | no | 1 | `initialUnits` |
| `css` | `ui/style` | yes | 119 | `Declaration`, `Sheet`, `cssWide`, `syntax`, `Rule`, `origin`, `CounterStyle`, `Declaration.String` and 20 more |
| `ui/style` | `ui/internal` | yes | 20 | `Color`, `Color.String`, `Dim`, `Dim.Absolute`, `Dim.constant`, `clamp01`, `ctx.units`, `index` and 8 more |
| `css` | `ui/font` | yes | 19 | `FontFace`, `FontPaletteValues`, `facesIn`, `stretches`, `FontFace.Readable`, `FontFeature`, `FontSource`, `PaletteOverride` and 6 more |
| `css` | `ui/selector` | yes | 14 | `Selector` |
| `html` | `ui/style` | yes | 9 | `CounterStyle`, `Sheet`, `Declaration` |
| `ui/media` | `ui/internal` | yes | 7 | `Dim`, `Dim.Absolute`, `Dim.Resolve`, `Units`, `matches`, `relUnit`, `viewportSubject` |
| `css` | `ui/media` | yes | 3 | `MediaQueries`, `Sizes`, `sourceSize` |
| `ui/font` | `ui/internal` | yes | 3 | `Color`, `Color.String`, `layerRanks` |
| `ui/style` | `ui/selector` | yes | 1 | `Selector` |

<!-- end -->

## Each file

*Leaves it* counts the declarations that go to another home than the file's: those that hold a token in a file of the engine, and the few 0299 names. *What stops the rest* tells, for those that stay, the types whose methods would part from them, the files they name in a home theirs may not import, and the internal packages a home outside `ui` cannot.

<!-- cssmap: files -->

| File | Lines | Goes to | Holds | Leaves it | What stops the rest |
|---|---|---|---|---|---|
| `align` | 219 | `css` | both |  | → `ui/internal`: compute, interpolate, properties; imports `computed` |
| `ancestors` | 142 | `ui/internal` | token-free |  | → `ui/selector`: selector |
| `anchor` | 104 | `css` | readers |  | → `ui/internal`: values; imports `computed` |
| `anchorarea` | 223 | `css` | readers |  |  |
| `anchormoving` | 170 | `css` | both |  | imports `computed` |
| `anchorprops` | 406 | `css` | both |  | → `ui/internal`: interpolate, logical; imports `computed` |
| `animations` | 660 | `ui/internal` | token-free |  | methods of `prop`; → `css`: compute, parse, transitions; → `ui/style`: declaration, property, sheet |
| `anplusb` | 98 | `css` | readers |  |  |
| `aspectratio` | 88 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `backgroundposition` | 146 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `baselines` | 76 | `css` | engine, token leak |  | → `ui/internal`: interpolate; imports `computed` |
| `borderimage` | 50 | `css` | engine, token leak |  | → `ui/internal`: interpolate; imports `computed` |
| `bordershape` | 176 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `boxshadow` | 31 | `css` | token-free |  | imports `computed` |
| `calcsize` | 288 | `css` | both |  | → `ui/internal`: compute, interpolate, values; imports `computed` |
| `calcsizemoving` | 35 | `css` | token-free |  | imports `computed` |
| `cascade` | 967 | `ui/internal` | both | 2 of 51 | → `css`: cascade, compute, grammar; → `ui/style`: declaration, sheet; → `ui/selector`: selector |
| `clip` | 101 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `clipmargin` | 114 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `clipmask` | 84 | `css` | token-free |  | imports `computed` |
| `clippath` | 699 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `outline` |
| `clipref` | 212 | `css` | both |  | imports `computed`, `dom`, `outline` |
| `colorlayers` | 52 | `css` | readers |  | → `ui/internal`: values; imports `blend` |
| `colors` | 994 | `css` | readers |  | → `ui/internal`: colourexpr, values |
| `colourexpr` | 325 | `ui/internal` | token-free |  | → `css`: colorlayers, colors, contrastcolor, deferredcolour |
| `colourread` | 467 | `css` | readers |  | → `ui/internal`: colourexpr, values |
| `columnwrap` | 20 | `css` | token-free |  | imports `computed` |
| `compute` | 4607 | `ui/internal` | both | 75 of 217 | methods of `ctx`, `prop`; → `css`: cascade, compute, decoration, described, features, grammar, keywordfamily, media, overlay, parse, scheme, taint, token; → `ui/style`: declaration, property, sheet; → `html`: counterstyle, hints |
| `computedmath` | 295 | `css` | engine, token leak |  | → `ui/internal`: compute, values; imports `computed` |
| `conditionreader` | 116 | `ui/internal` | token-free |  | → `css`: media, stylerange; → `ui/media`: sizes |
| `container` | 124 | `css` | readers |  | → `ui/internal`: conditionreader, values; imports `conditions` |
| `containerstate` | 234 | `ui/internal` | token-free |  | → `ui/style`: sheet |
| `containintrinsic` | 145 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `containment` | 132 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `content` | 306 | `css` | both |  | → `ui/internal`: interpolate; imports `computed`, `dom` |
| `contentvisibility` | 58 | `css` | token-free |  | → `ui/internal`: compute, interpolate; imports `computed` |
| `contrastcolor` | 35 | `css` | readers |  | → `ui/internal`: values |
| `controlparts` | 150 | `ui/internal` | token-free |  |  |
| `cornershape` | 201 | `css` | both |  | → `ui/internal`: interpolate, values; imports `computed` |
| `cornershorthands` | 231 | `css` | readers |  | → `ui/internal`: properties |
| `counterlonghand` | 61 | `css` | readers |  | imports `computed` |
| `counters` | 393 | `ui/internal` | token-free |  | → `html`: counterstyle |
| `counterstyle` | 530 | `html` | readers | 17 of 36 | methods of `CounterStyle`; → `css`: counterstyle, media, parse, symbols; → `ui/internal`: conditionreader; imports `computed` |
| `crossfade` | 194 | `css` | both |  | → `ui/internal`: transitions, values; imports `computed` |
| `cssom` | 180 | `css` | readers |  | methods of `Declaration`; → `ui/internal`: logical, properties |
| `cursor` | 99 | `css` | readers |  |  |
| `cycles` | 84 | `ui/internal` | both | 3 of 5 | methods of `ctx`; → `css`: compute, grammar |
| `declaration` | 78 | `ui/style` | readers |  | → `css`: parse, token |
| `declared` | 437 | `css` | both |  | methods of `Transitions`; → `ui/internal`: properties, transitions, values; → `html`: counterstyle; imports `computed`, `dom`, `selectors` |
| `decode` | 80 | `css` | token-free |  |  |
| `decoration` | 213 | `css` | both |  | imports `computed`, `selectors` |
| `default` | 408 | `html` | token-free |  |  |
| `deferredcolour` | 287 | `css` | readers |  | → `ui/internal`: values; imports `computed` |
| `described` | 71 | `ui/internal` | both | 3 of 4 | → `css`: calcsize, compute, described |
| `discretemoving` | 187 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `emphasis` | 178 | `css` | both |  | → `html`: hints; imports `computed` |
| `expand` | 902 | `css` | readers |  | → `ui/internal`: properties |
| `fadesource` | 60 | `css` | token-free |  | → `ui/internal`: gradientdraw; imports `computed` |
| `families` | 33 | `css` | both |  | imports `computed` |
| `features` | 151 | `css` | both |  | imports `computed` |
| `filtertext` | 75 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `firsts` | 382 | `ui/internal` | token-free |  | → `css`: compute, content, initialletter |
| `flexmoving` | 31 | `css` | token-free |  | imports `computed` |
| `flexwrap` | 122 | `css` | both |  | imports `computed` |
| `fontface` | 600 | `ui/font` | readers | 12 of 27 | methods of `Sheet`; → `ui/style`: sheet |
| `fontmoving` | 47 | `css` | token-free |  | imports `computed` |
| `fontpalette` | 191 | `ui/font` | readers | 2 of 9 | methods of `Sheet`; → `ui/style`: sheet |
| `fontshorthand` | 114 | `css` | readers |  |  |
| `fontsizeadjust` | 148 | `css` | both |  | → `ui/internal`: interpolate, measures; imports `computed`, `conditions` |
| `fontstretch` | 24 | `css` | engine, token leak |  | → `ui/internal`: compute, values; imports `computed` |
| `fontstyle` | 161 | `css` | both |  | → `ui/internal`: interpolate, values; imports `computed` |
| `fontsynthesis` | 159 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `fontvariations` | 64 | `css` | token-free |  | → `ui/internal`: interpolate; → `html`: hints; imports `computed` |
| `fontweight` | 11 | `css` | token-free |  | imports `computed` |
| `function` | 346 | `css` | both |  | methods of `registry`; → `ui/internal`: conditionreader; imports `conditions` |
| `gapmoving` | 27 | `css` | token-free |  | imports `computed` |
| `gaprules` | 241 | `css` | readers |  | imports `computed` |
| `generated` | 378 | `ui/internal` | token-free |  | → `css`: compute, content, overlay |
| `gradient` | 407 | `css` | both |  | → `ui/internal`: compute, gradientdraw, values; imports `computed` |
| `gradientdraw` | 228 | `ui/internal` | token-free |  | → `css`: colors, gradientmethod |
| `gradientmethod` | 268 | `css` | both |  | imports `computed` |
| `grammar` | 1653 | `css` | readers |  | → `ui/internal`: logical, properties, values |
| `gridareas` | 273 | `css` | both |  | imports `computed` |
| `gridlanes` | 125 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `hints` | 616 | `html` | token-free |  | → `css`: named, parse, token; imports `dom`, `selectors` |
| `hyphenation` | 182 | `css` | both |  | → `ui/internal`: interpolate; → `html`: hints; imports `computed` |
| `imagefunction` | 178 | `css` | both |  | imports `computed` |
| `import` | 245 | `css` | readers |  | methods of `Sheet`; → `html`: counterstyle |
| `individualtransforms` | 79 | `css` | token-free |  | imports `computed` |
| `initialletter` | 114 | `css` | both |  | methods of `restyler`; → `ui/internal`: compute, measures; imports `computed`, `conditions` |
| `inspect` | 1016 | `css` | both |  | methods of `Transitions`, `measures`; → `ui/internal`: animations, cascade, compute, generated, logical, measures, properties, scope, transitions, values; → `html`: hints; imports `computed`, `conditions`, `dom`, `selectors` |
| `interactivity` | 19 | `css` | token-free |  | imports `computed` |
| `interpolate` | 1089 | `ui/internal` | token-free |  | methods of `prop`; → `css`: clippath, compute, moving, shapefunc |
| `join` | 194 | `css` | readers |  | methods of `Rule`; → `html`: counterstyle; imports `conditions` |
| `justification` | 39 | `css` | engine, token leak |  | imports `computed` |
| `keywordfamily` | 22 | `ui/internal` | engine, token leak | 1 of 1 |  |
| `keywords` | 171 | `css` | token-free |  |  |
| `legacygradient` | 128 | `css` | readers |  |  |
| `lengthfamily` | 19 | `ui/internal` | token-free |  | → `css`: compute, described, readlength |
| `linebreak` | 41 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: compute |
| `logical` | 204 | `ui/internal` | token-free |  | → `ui/style`: declaration |
| `maskborder` | 128 | `css` | token-free |  | imports `computed` |
| `math` | 384 | `css` | readers |  | → `ui/internal`: values; imports `computed` |
| `measures` | 214 | `ui/internal` | engine, token leak | 1 of 12 | → `css`: media; → `ui/style`: property |
| `media` | 494 | `css` | readers |  | → `ui/internal`: conditionreader, values; imports `conditions` |
| `mediarules` | 48 | `ui/internal` | token-free |  | → `css`: media; → `ui/style`: sheet |
| `motion` | 364 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `moving` | 179 | `css` | engine, token leak |  | methods of `Transitions`; → `ui/internal`: animations, compute, transitions; imports `computed`, `dom` |
| `movingborders` | 48 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `movingcolours` | 90 | `css` | token-free |  | → `ui/internal`: values; imports `computed` |
| `movingimages` | 41 | `css` | engine, token leak |  | imports `computed` |
| `movingoutline` | 14 | `css` | token-free |  | imports `computed` |
| `named` | 155 | `css` | token-free |  |  |
| `nesting` | 153 | `css` | readers |  | imports `selectors` |
| `objectviewbox` | 204 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `opticalsizing` | 15 | `css` | token-free |  | imports `computed` |
| `origins` | 69 | `css` | engine, token leak |  | → `ui/internal`: interpolate; imports `computed` |
| `overlay` | 66 | `css` | engine, token leak |  | → `ui/internal`: compute; imports `computed`, `dom` |
| `palettemix` | 301 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `parse` | 1188 | `css` | readers |  | methods of `Declaration`; → `ui/internal`: animations, compute, logical, properties, pseudo, scope; imports `conditions`, `selectors` |
| `pathdata` | 76 | `ui/internal` | token-free |  | → `css`: moving |
| `pathshape` | 136 | `ui/internal` | token-free |  |  |
| `positiontry` | 224 | `ui/internal` | both | 4 of 13 | methods of `ctx`; → `css`: compute, grammar, positiontry; → `ui/style`: declaration, positiontry |
| `properties` | 499 | `ui/internal` | token-free |  | → `css`: variant |
| `property` | 832 | `ui/style` | both | 11 of 40 | methods of `Dim`, `ctx`; → `css`: compute, expand, function, grammar, parse, property, token |
| `pseudo` | 373 | `css` | readers | 3 of 28 | imports `selectors` |
| `radius` | 130 | `css` | readers |  | → `ui/internal`: logical, properties |
| `random` | 546 | `css` | both |  | → `ui/internal`: compute, values; imports `selectors` |
| `readlength` | 102 | `css` | readers |  | → `ui/internal`: values; imports `computed` |
| `relativespecified` | 68 | `css` | readers |  |  |
| `resolvelength` | 64 | `ui/internal` | token-free |  | methods of `ctx`; → `css`: calcsize, compute, readlength |
| `rotate3d` | 142 | `ui/internal` | token-free |  |  |
| `ruleinsets` | 204 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `rulelists` | 294 | `css` | engine, token leak |  | → `ui/internal`: interpolate, measures; imports `computed` |
| `runningtransitions` | 67 | `ui/internal` | token-free |  |  |
| `scheme` | 204 | `css` | readers |  | → `ui/internal`: values; imports `computed` |
| `scope` | 191 | `ui/internal` | both | 2 of 10 | → `ui/selector`: selector |
| `scripted` | 153 | `ui/internal` | token-free |  | → `css`: parse, transitions; → `ui/style`: sheet |
| `scrollbar` | 203 | `ui/internal` | token-free |  | → `css`: compute; → `ui/style`: declaration |
| `scrollstate` | 75 | `css` | readers |  | imports `conditions` |
| `selector` | 852 | `css` | readers | 2 of 46 | imports `selectors` |
| `shapefunc` | 436 | `css` | readers |  | → `ui/internal`: interpolate; imports `computed` |
| `shapeoutside` | 106 | `css` | both |  | → `ui/internal`: values; imports `computed` |
| `shapespecified` | 278 | `css` | readers |  |  |
| `sheet` | 101 | `ui/style` | token-free |  | → `css`: function, sheettext, token; → `ui/font`: fontface, fontpalette |
| `sheetchange` | 238 | `ui/internal` | token-free |  | → `css`: cascade; → `ui/style`: sheet; → `ui/selector`: selector |
| `sheettext` | 291 | `css` | token-free |  | methods of `Sheet`; → `ui/internal`: scope; → `html`: counterstyle; imports `conditions` |
| `shorthandtext` | 97 | `css` | token-free |  | methods of `Transitions`; → `ui/internal`: logical, properties, transitions; imports `dom` |
| `shorthandtext_grid` | 249 | `css` | token-free |  | → `ui/internal`: properties |
| `sizes` | 120 | `ui/media` | readers | 3 of 9 | → `css`: media |
| `sizetext` | 31 | `css` | token-free |  | imports `computed` |
| `snap` | 83 | `css` | engine, token leak |  | → `ui/internal`: compute, interpolate; imports `computed` |
| `spacingmoving` | 29 | `css` | token-free |  | imports `computed` |
| `specified_align` | 49 | `css` | readers |  | → `ui/internal`: properties |
| `specified_anchor` | 35 | `css` | readers |  |  |
| `specified_fonts` | 3 | `css` | token-free |  |  |
| `specified_gaprules` | 94 | `css` | readers |  | → `ui/internal`: properties |
| `specified_gridflex` | 262 | `css` | readers |  | → `ui/internal`: properties |
| `specified_gridtemplate` | 134 | `css` | readers |  |  |
| `specifiedcolours` | 123 | `css` | readers |  | → `ui/internal`: values |
| `specifiedmath` | 642 | `css` | readers |  | → `ui/internal`: values; imports `computed` |
| `specifiedmix` | 107 | `css` | readers |  |  |
| `stylecache` | 328 | `ui/internal` | token-free |  | → `css`: compute, overlay; → `ui/style`: declaration, sheet |
| `stylerange` | 216 | `css` | both |  | methods of `conditionReader`; → `ui/internal`: compute, conditionreader, values |
| `subcache` | 120 | `css` | both |  | → `ui/internal`: varscache; imports `computed` |
| `substitute` | 439 | `css` | both |  | → `ui/internal`: compute, conditionreader, properties; imports `dom` |
| `symbols` | 99 | `css` | readers |  | → `html`: counterstyle; imports `computed` |
| `systemfonts` | 66 | `css` | readers |  |  |
| `taint` | 135 | `css` | both |  | methods of `registry` |
| `textindent` | 141 | `css` | both |  | → `ui/internal`: interpolate; imports `computed` |
| `textmoving` | 39 | `css` | token-free |  | → `ui/internal`: compute; imports `computed` |
| `textshadow` | 23 | `css` | token-free |  | imports `computed` |
| `texttransform` | 85 | `css` | both |  | imports `computed` |
| `textwrap` | 183 | `css` | both |  | → `ui/internal`: compute, interpolate; imports `computed` |
| `token` | 514 | `css` | readers |  |  |
| `tracksmoving` | 138 | `css` | token-free |  | imports `computed` |
| `transform3d` | 211 | `ui/internal` | both | 3 of 23 | → `css`: grammar |
| `transformlist` | 63 | `css` | token-free |  | → `ui/internal`: transform3d; imports `computed` |
| `transitionevents` | 81 | `ui/internal` | token-free |  |  |
| `transitions` | 1317 | `ui/internal` | both | 1 of 91 | → `css`: inspect, media, parse, taint, transitions; → `ui/style`: property, sheet; → `html`: counterstyle |
| `unmatrix` | 241 | `ui/internal` | token-free |  |  |
| `urlparam` | 100 | `css` | readers |  |  |
| `values` | 705 | `ui/internal` | readers | 8 of 57 | methods of `calcParser`; → `css`: math, token, values |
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
| `compute` | `alignField` 1, `autoColor` 2, `by hand` 20, `colorField` 1, `currentField` 7, `field` 80, `imageSourceField` 1, `justifyContentField` 1, `keyword` 40, `layered` 12, `lengthField` 12, `ruleInsetField` 1, `selfAlignField` 4, `sizeProp` 6, `synthesisProp` 4, `templateTracks` 2 |
| `containintrinsic` | `field` 2 |
| `containment` | `field` 1 |
| `content` | `by hand` 2, `field` 2, `list` 3 |
| `contentvisibility` | `keyword` 1 |
| `cornershape` | `field` 1 |
| `decoration` | `field` 3 |
| `emphasis` | `field` 2 |
| `families` | `field` 1 |
| `features` | `field` 1 |
| `flexwrap` | `field` 2 |
| `fontface` | `field` 1 |
| `fontsizeadjust` | `field` 1 |
| `fontstyle` | `by hand` 1 |
| `gradient` | `by hand` 1, `layered` 2 |
| `grammar` | `by hand` 4 |
| `gridareas` | `field` 1 |
| `gridlanes` | `field` 2 |
| `hyphenation` | `field` 4 |
| `initialletter` | `field` 1 |
| `justification` | `field` 6 |
| `motion` | `field` 4 |
| `objectviewbox` | `field` 1 |
| `origins` | `field` 1 |
| `overlay` | `field` 1 |
| `palettemix` | `field` 1 |
| `scheme` | `field` 1 |
| `shapeoutside` | `field` 2 |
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

17 of 284 entries: `"border-" + side + "-style"`, `-webkit-font-smoothing`, `container-type`, `display`, `fontStyleProp`, `hyphenate-character`, `line-clamp`, `overflow-wrap`, `quotes`, `scroll-snap-type`, `scrollbar-width`, `scrollbarColor`, `scrollbarGutter`, `textFill`, `textIndentProp`, `visibility`, `z-index`.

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
| `FontFace` | `ui/font` | `ui` |
| `FontFaceRanks` | `ui/font` | `ui` |
| `FontFamily` | `css` | `ui` |
| `FontSource` | `ui/font` | `ui` |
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
| `UnicodeRange` | `ui/font` | `ui` |
| `Warning` | `css` | `ui` |

Named by nobody outside `ui/css`, tests apart: `AnimationEvent`, `AnimationEventKind`, `AtKeyword`, `BadString`, `BadURL`, `CDC`, `CDO`, `Colon`, `Color`, `Comma`, `Component`, `Compute`, `CounterStyle`, `Delim`, `Dim`, `Dimension`, `EOF`, `FadeSource`, `FontFeature`, `FontPaletteValues`, `Function`, `Hash`, `Ident`, `Import`, `IsFadeSource`, `Keyframe`, `Keyframes`, `Kind`, `LBrace`, `LBracket`, `LParen`, `Longhand`, `MatchedDeclaration`, `Number`, `Origin`, `PaletteOverride`, `Percentage`, `Pos`, `PositionTry`, `RBrace`, `RBracket`, `RParen`, `Rule`, `SelectorError`, `Semicolon`, `Sizes`, `Specificity`, `Specified`, `String`, `Token`, `Tokenize`, `TransitionEvent`, `TransitionEventKind`, `URL`, `Units`, `Whitespace`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`.

<!-- end -->

## The files that can go today

All they hold goes to one home that may take it, and so does all they name.

<!-- cssmap: ready -->

`decode.go`, `default.go`, `keywords.go`, `named.go`, `pathshape.go`, `token.go`

<!-- end -->

## The cycles to break first

A knot is a group of declarations that name each other in a circle, a type and its methods being one: none can leave without the rest. These cross homes, so the cut waits for them. The last column gives, in order, the types whose methods should become functions, or go to a second type, and the size of the largest knot after each.

<!-- cssmap: knots -->

| Declarations | Files | Homes | Types to part from their methods, and the largest knot then left |
|---|---|---|---|
| 566 | `align`, `anchorarea`, `anchorprops`, `animations`, `aspectratio`, `backgroundposition`, `baselines`, `borderimage` and 94 more | `css` 427, `ui/internal` 117, `ui/style` 20, `ui/font` 2 | `ctx` 464, `parser` 387, `Declaration` 285, `measures` 264, `registration` 206, `override` 30, `Sheet` 28, `shapeReader` 18 |
| 100 | `animations`, `containerstate`, `declared`, `inspect`, `moving`, `runningtransitions`, `scripted`, `shorthandtext` and 2 more | `css` 18, `ui/internal` 82 | `Transitions` 10 |
| 89 | `compute`, `controlparts`, `counters`, `firsts`, `generated`, `initialletter`, `positiontry`, `scrollbar` and 1 more | `css` 1, `ui/internal` 88 | `restyler` 13 |
| 20 | `property`, `values` | `ui/internal` 19, `ui/style` 1 | `Dim` 2 |
| 14 | `anchor`, `math`, `values` | `css` 10, `ui/internal` 4 | `calcParser` 12 |
| 11 | `counterstyle` | `css` 2, `html` 9 | `counterStyles` 3 |
| 2 | `counterstyle` | `ui/style` 1, `html` 1 | `CounterStyle` 1 |

<!-- end -->

The files that reach each other, whatever their homes:

<!-- cssmap: tangles -->

| Files | Which |
|---|---|
| 160 | `align`, `ancestors`, `anchor`, `anchorarea`, `anchormoving`, `anchorprops`, `animations`, `anplusb` and 152 more |

<!-- end -->

## The cut sets

Once the crossings above are gone, these are the files of each home that still need each other and so move in one step. A file that goes alone can move after what it names.

<!-- cssmap: sets -->

| Home | Files that go together | Files that go alone |
|---|---|---|
| `css` | **97**: align, anchor, anchorarea, anchorprops, anplusb, aspectratio, backgroundposition, baselines, bordershape, calcsize, clip, clipmargin, clippath, clipref, colorlayers, colors, colourread, computedmath, container, containintrinsic, containment, content, contrastcolor, cornershape, cornershorthands, crossfade, cssom, cursor, declared, decoration, deferredcolour, emphasis, expand, fadesource, features, flexwrap, fontsizeadjust, fontstyle, fontsynthesis, function, gaprules, gradient, gradientmethod, grammar, gridareas, gridlanes, hyphenation, imagefunction, import, initialletter, inspect, interactivity, join, justification, legacygradient, math, media, motion, moving, movingcolours, movingimages, nesting, objectviewbox, palettemix, parse, pseudo, radius, random, relativespecified, ruleinsets, scheme, scrollstate, selector, shapefunc, shapeoutside, sheettext, shorthandtext, shorthandtext_grid, specified_anchor, specified_gridflex, specifiedcolours, specifiedmath, specifiedmix, stylerange, substitute, symbols, systemfonts, taint, textindent, texttransform, textwrap, tracksmoving, urlparam, variant, vendors, webkitmask, whitespacetrim | anchormoving, borderimage, boxshadow, calcsizemoving, clipmask, columnwrap, contentvisibility, counterlonghand, decode, discretemoving, families, filtertext, flexmoving, fontmoving, fontshorthand, fontstretch, fontvariations, fontweight, gapmoving, individualtransforms, keywords, maskborder, movingborders, movingoutline, named, opticalsizing, origins, overlay, readlength, rulelists, shapespecified, sizetext, snap, spacingmoving, specified_align, specified_fonts, specified_gaprules, specified_gridtemplate, subcache, textmoving, textshadow, token, transformlist, zindexmoving |
| `ui/internal` | **26**: animations, cascade, compute, conditionreader, containerstate, controlparts, counters, firsts, generated, interpolate, lengthfamily, measures, mediarules, pathdata, positiontry, resolvelength, rotate3d, runningtransitions, scripted, scrollbar, sheetchange, stylecache, transform3d, transitionevents, transitions, unmatrix | ancestors, colourexpr, cycles, described, gradientdraw, keywordfamily, linebreak, logical, pathshape, properties, scope, values, varscache |
| `ui/style` | **2**: property, sheet | declaration |
| `ui/selector` |  |  |
| `ui/media` |  | sizes |
| `ui/font` |  | fontface, fontpalette |
| `html` |  | counterstyle, default, hints |

<!-- end -->
