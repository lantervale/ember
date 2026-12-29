//go:build chrome

package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
)

func TestOnlyThePageHasARootInChrome(t *testing.T) {
	srv, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	s := uichrome.Open(t, srv.URL, geom.V2(300, 200), 1)

	for _, c := range rootCases() {
		t.Run(c.name, func(t *testing.T) {
			var got bool

			s.Eval(`(`+c.script+`).matches(":root")`, &got)

			assert.Equal(t, c.want, got)
		})
	}
}
