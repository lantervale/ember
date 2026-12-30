// Thai in the Mac's own font against Chrome's: a vowel or a tone mark stands over its letter, and
// shows no dotted circle.
package main

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html {
	background-color: #fff;
}

body {
	padding: 8px;
	color: #000;
	font-family: sans-serif;
	font-size: 26px;
}

div {
	margin-bottom: 4px;
	white-space: nowrap;
}
`

func main() {
	families := ui.GenericFamilies(ui.Families{
		Serif:     []string{"Times"},
		SansSerif: []string{"Helvetica"},
		Monospace: []string{"Courier"},
		Initial:   []string{"Times"},
	})
	d := usual.Document(ui.SystemFonts(), families, css.CSS(sheet))
	// None names Thonburi: Chrome would have it as a web font, whose morx it does not read.
	for _, line := range [][2]string{
		{"", "เขาบอกว่า ตั๋วไปกลับ ชั้นประหยัด"},
		{"font-family: serif", "น้ำ ผู้ใหญ่ ที่นี่ ป่า ฟ้า ปี่ ฝั่ง"},
		{"", "กุ กู ฐุ ญู ฎุ ศิลป์ ก็ ค่ำ ฤๅษี"},
		{"font-weight: bold", "เขาบอกว่า ตั๋วไปกลับ ชั้นประหยัด"},
		{"font-size: 15px", "ราคาตั๋วเครื่องบินชั้นประหยัดไปกลับ รวมน้ำหนักกระเป๋าแล้ว"},
	} {
		d.Body().Append(html.Div(css.Style(line[0]), ui.Text(line[1])))
	}
	fonts.Of(d).Await()
	pages.Run(d, 440, 230)
}
