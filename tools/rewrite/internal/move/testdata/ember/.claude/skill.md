# A skill

```go
package main

import (
	"html"

	"github.com/lantervale/ember/ui"
)

func main() {
	ui.Div(ui.Text(html.EscapeString("a")))
}
```
