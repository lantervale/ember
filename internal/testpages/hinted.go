package testpages

import (
	"fmt"
	"strings"
)

// HintedPage is a page laid out as before CSS: a table of coloured rows whose
// cells carry their attributes.
func HintedPage(rows int) string {
	colours := []string{"#ffffff", "#eeeeee", "yellow", "#c0c0c0"}

	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><body bgcolor="#ffffff" text="black">`)
	b.WriteString(`<table width="100%" border="1" cellpadding="4" cellspacing="0">`)
	for row := range rows {
		colour := colours[row%len(colours)]
		fmt.Fprintf(&b, `<tr bgcolor="%s">`, colour)
		for column := range 5 {
			fmt.Fprintf(&b, `<td width="%d%%" align="center" bgcolor="%s">`, 10+column, colour)
			b.WriteString(`<font color="navy" size="2">text</font></td>`)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</table></body></html>`)

	return b.String()
}
