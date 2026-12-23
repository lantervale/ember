package fontfaces_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/fontfaces"
)

func TestTheSourcesUIReads(t *testing.T) {
	for _, tc := range []struct {
		src  fontfaces.Source
		want bool
	}{
		{fontfaces.Source{URL: "a.eot"}, false},
		{fontfaces.Source{URL: "a.eot?#iefix"}, false},
		{fontfaces.Source{URL: "a.svg#name"}, false},
		{fontfaces.Source{URL: "a.ttf"}, true},
		{fontfaces.Source{URL: "a.OTF"}, true},
		{fontfaces.Source{URL: "a.woff?v=2"}, true},
		{fontfaces.Source{URL: "a.woff2"}, true},
		{fontfaces.Source{URL: "https://use.typekit.net/af/1/l?primer=7c"}, true},
		{fontfaces.Source{URL: "a.bin", Format: "woff2"}, true},
		{fontfaces.Source{URL: "a.woff2", Format: "embedded-opentype"}, false},
		{fontfaces.Source{URL: "a", Format: "truetype"}, true},
		{fontfaces.Source{URL: "a", Format: "opentype"}, true},
		{fontfaces.Source{URL: "a", Format: "woff"}, true},
		{fontfaces.Source{URL: "a", Format: "woff2-variations"}, true},
		{fontfaces.Source{URL: "a", Format: "truetype-variations"}, true},
		{fontfaces.Source{URL: "a", Format: "collection"}, false},
		{fontfaces.Source{URL: "a", Format: "svg"}, false},
		{fontfaces.Source{URL: "a.woff2", Format: "woff2", Tech: []string{"variations"}}, true},
		{fontfaces.Source{URL: "a.woff2", Format: "woff2", Tech: []string{"color-colrv1"}}, true},
		{fontfaces.Source{URL: "a.woff2", Format: "woff2", Tech: []string{"color-svg"}}, false},
		{fontfaces.Source{Local: "Arial"}, true},
		{fontfaces.Source{URL: "data:font/woff2;base64,d09GMg=="}, true},
	} {
		if got := fontfaces.Reads(tc.src); got != tc.want {
			t.Errorf("%+v: Reads() = %v, want %v", tc.src, got, tc.want)
		}
	}
}

func TestTheReadableSourcesKeepTheirOrder(t *testing.T) {
	old := fontfaces.Source{URL: "a.eot"}
	packed := fontfaces.Source{URL: "a.woff2"}
	installed := fontfaces.Source{Local: "Arial"}

	readable := fontfaces.Readable([]fontfaces.Source{old, packed, installed})

	assert.Equal(t, []fontfaces.Source{packed, installed}, readable)
	assert.Empty(t, fontfaces.Readable([]fontfaces.Source{old}))
}
