# A page

A `ui.Div(ui.Style(props…), ui.Text("a"))` is a block; `x.ui.Div` and ui.Div in prose are not code.

```go
card := ui.Div(
	ui.Style("width: 1px"), // ui.Style
	ui.Text("ui.Div"),      // a string
)
```

```sh
go doc ui.Text
```

- In a list:

  ```go
  package main

  import "github.com/lantervale/ember/ui"

  func main() { ui.Div() }
  ```
