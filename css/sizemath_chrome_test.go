//go:build chrome

package css_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
)

func TestChromeSimplifiesTheMathFunctionOfASize(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	const read = `(() => {
		const element = document.createElement("p");
		document.body.append(element);
		element.style.setProperty(%q, %q);
		const computed = getComputedStyle(element).getPropertyValue(%q);
		element.remove();
		return computed;
	})()`

	for _, name := range simplifiedSizes() {
		for written, computed := range simplifiedMaths() {
			var got string
			session.Eval(fmt.Sprintf(read, name, written, name), &got)

			assert.Equal(t, computed, got, "%s: %s", name, written)
		}
	}
}
