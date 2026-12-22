# A page

A `html.Div(css.Style(props…), ui.Text("a"))` is a block; `x.ui.Div` and ui.Div in prose are not code.

```go
card := html.Div(
	css.Style("width: 1px"), // ui.Style
	ui.Text("ui.Div"),       // a string
)
```

```sh
go doc ui.Text
```

- In a list:

  ```go
  package main

  import "github.com/lantervale/ember/html"

  func main() { html.Div() }
  ```
