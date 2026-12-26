package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const picture = `"http://h/1x1.png"`

// urlModifierTexts are url()s with request modifiers and the text
// getComputedStyle writes for them, as css-values-5 orders the modifiers
// (WPT css/css-values/urls/url-request-modifiers-computed): cross-origin()
// first, integrity() second, referrer-policy() third, whatever order they
// were written in.
//
//nolint:gochecknoglobals // a test corpus
var urlModifierTexts = []struct{ value, text string }{
	{`url(` + picture + `)`, `url(` + picture + `)`},
	{`url(` + picture + ` cross-origin(anonymous))`, `url(` + picture + ` cross-origin(anonymous))`},
	{`url(` + picture + ` cross-origin(use-credentials))`, `url(` + picture + ` cross-origin(use-credentials))`},
	{`url(` + picture + ` integrity("sha384-foobar"))`, `url(` + picture + ` integrity("sha384-foobar"))`},
	{`url(` + picture + ` integrity(""))`, `url(` + picture + ` integrity(""))`},
	{`url(` + picture + ` referrer-policy(no-referrer))`, `url(` + picture + ` referrer-policy(no-referrer))`},
	{
		`url(` + picture + ` referrer-policy(strict-origin-when-cross-origin))`,
		`url(` + picture + ` referrer-policy(strict-origin-when-cross-origin))`,
	},
	{
		`url(` + picture + ` cross-origin(anonymous) integrity("sha384-foobar"))`,
		`url(` + picture + ` cross-origin(anonymous) integrity("sha384-foobar"))`,
	},
	{
		`url(` + picture + ` integrity("sha384-foobar") cross-origin(anonymous))`,
		`url(` + picture + ` cross-origin(anonymous) integrity("sha384-foobar"))`,
	},
	{
		`url(` + picture + ` referrer-policy(no-referrer) integrity("sha384-foobar"))`,
		`url(` + picture + ` integrity("sha384-foobar") referrer-policy(no-referrer))`,
	},
	{
		`url(` + picture + ` referrer-policy(no-referrer) cross-origin(anonymous))`,
		`url(` + picture + ` cross-origin(anonymous) referrer-policy(no-referrer))`,
	},
	{
		`url(` + picture + ` cross-origin(anonymous) integrity("sha384-foobar") referrer-policy(no-referrer))`,
		`url(` + picture + ` cross-origin(anonymous) integrity("sha384-foobar") referrer-policy(no-referrer))`,
	},
	{
		`url(` + picture + ` referrer-policy(no-referrer) integrity("sha384-foobar") cross-origin(anonymous))`,
		`url(` + picture + ` cross-origin(anonymous) integrity("sha384-foobar") referrer-policy(no-referrer))`,
	},
	{
		`url(` + picture + ` integrity("sha384-foobar") referrer-policy(no-referrer) cross-origin(anonymous))`,
		`url(` + picture + ` cross-origin(anonymous) integrity("sha384-foobar") referrer-policy(no-referrer))`,
	},
}

// The computed text of an image keeps a url()'s request modifiers after
// its address, in the specification's order.
func TestAURLsRequestModifiersAreWrittenInOrder(t *testing.T) {
	t.Parallel()

	for _, row := range urlModifierTexts {
		assert.Equal(t, row.text, imageTextUnder(t, "background-image", row.value, "light"), row.value)
	}
}

// A modifier written as a plain word, which css-values allows, is kept
// as written after the named ones, as the token path kept it.
func TestAURLsPlainWordModifierIsKept(t *testing.T) {
	t.Parallel()

	assert.Equal(t, `url("a.png" foo)`, imageTextUnder(t, "background-image", `url("a.png" foo)`, "light"))
	assert.Equal(t,
		`url("a.png" cross-origin(anonymous) foo)`,
		imageTextUnder(t, "background-image", `url("a.png" foo cross-origin(anonymous))`, "light"),
	)
}

// A url() inside cross-fade() or image() keeps its modifiers too, and the
// image longhands write the one text.
func TestAURLsModifiersAreKeptInsideAnotherImage(t *testing.T) {
	t.Parallel()

	modified := `url("a.png" integrity("sha384-foobar") cross-origin(anonymous))`
	written := `url("a.png" cross-origin(anonymous) integrity("sha384-foobar"))`
	for _, row := range []struct{ value, text string }{
		{"cross-fade(" + modified + " 30%, red)", "cross-fade(" + written + " 30%, #ff0000)"},
		{"image(" + modified + ")", "image(" + written + ")"},
		{"image(ltr " + modified + ", red)", "image(ltr " + written + ", #ff0000)"},
	} {
		for _, name := range []string{"background-image", "mask-image", "border-image-source", "mask-border-source"} {
			assert.Equal(t, row.text, imageTextUnder(t, name, row.value, "light"), "%s: %s", name, row.value)
		}
	}
}

// The modifiers change nothing of the address the picture is fetched at.
func TestAURLsModifiersLeaveItsAddressAlone(t *testing.T) {
	t.Parallel()

	plain, _ := imageUnder(t, "background-image", `url("a.png")`, "light")
	modified, _ := imageUnder(t, "background-image", `url("a.png" cross-origin(anonymous))`, "light")
	source := styleOf(plain).BackgroundImages[0].Source
	assert.NotEmpty(t, source)
	assert.Equal(t, source, styleOf(modified).BackgroundImages[0].Source)
}
