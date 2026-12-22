# A skill

```go
package main

import (
	"html"

	emberhtml "github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func main() {
	emberhtml.Div(ui.Text(html.EscapeString("a")))
}
```
