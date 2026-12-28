# Themes

The same dialog in four looks, switched with T: the kit's own, a warm one written in Go, a cool one read from a CSS file, and a skin of game art. The first two need no CSS text; the file and the skin are CSS, which a program that wants a look from a file or a `border-image` imports `ember/css` for. The dialog is built once, in Go; how it looks is CSS, turned on by a class on the dialog and reaching everything in it.

![The dialog in its four looks, one after the other](themes.gif "ember · themes")

## The dialog

`content` is what the dialog says and asks, in a `kit.Panel`. Nothing in it says how it looks.

[main.go](../../../examples/19-themes/main.go)

## A look written in Go

A look is a rule for a class. The kit draws from custom properties, `--panel-color`, `--border-color`, `--button-color`, `--hover-color`, `--accent-color` and the rest of its palette ([Kit](../07-kit/README.md)), so setting them on `.ember` recolours every kit control inside, as CSS variables inherit. The sheet is Go: `style.Set(kit.PanelColor, style.Hex("#2a1a12"))` sets one of the kit's variables, `style.Color` and the other properties are functions of `ui/style`, and `ui.Styles(emberLook())` gives it to the Document. The CSS names are the same variables, for a look written as text.

[themes.go](../../../examples/19-themes/themes.go)

## A look from a file

`css.Stylesheet(files, "frost.css")` reads the same from a file, so the look changes without a rebuild. One rule reaches further in: `.frost .kit-button` rounds the kit's buttons ([CSS](../03-css.md) has the selectors).

[frost.css](../../../examples/19-themes/frost.css)

## A skin

`border-image` draws the box as a nine-patch of game art, the wooden frame of [Nine-patch](../../06-2d/04-nine-patch.md), its 8-pixel borders unstretched, and `image-rendering: pixelated` keeps its pixels sharp. `@font-face` names a font file next to the sheet, and `font-family` gives it to everything in the dialog.

[wood.css](../../../examples/19-themes/wood.css)

## Switching looks

`Switch` takes the last look's class off the dialog and puts the next one's on, each time T is pressed. The next frame restyles only what changed.

[switch.go](../../../examples/19-themes/switch.go)

## Try it

[19-themes](../../../examples/19-themes)
