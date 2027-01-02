package reftest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/reftest"
)

func TestTheGateHoldsTheFoldersItDraws(t *testing.T) {
	t.Parallel()
	ref := reftest.Expectation{Ref: true}
	held := reftest.Held{
		Listed: map[string]reftest.Expectation{
			"css/css-fonts/a.html":   ref,
			"css/css-fonts/b.html":   ref,
			"css/css-fonts/c.html":   {Chrome: true},
			"css/css-fonts-x/d.html": ref,
		},
		Failing: map[string]reftest.Expectation{"css/css-fonts/b.html": ref},
		Dirs:    []string{"css/css-fonts"},
	}
	result := func(name string, status reftest.Status) reftest.Result {
		return reftest.Result{Path: "css/css-fonts/" + name, Status: status, Reason: "why"}
	}
	tests := map[string]struct {
		results []reftest.Result
		want    []string
	}{
		"as it is held": {
			results: []reftest.Result{result("a.html", reftest.Pass), result("b.html", reftest.Fail)},
		},
		"one fails": {
			results: []reftest.Result{result("a.html", reftest.Fail), result("b.html", reftest.Fail)},
			want:    []string{"css/css-fonts/a.html: fail: why"},
		},
		"one known to fail passes": {
			results: []reftest.Result{result("a.html", reftest.Pass), result("b.html", reftest.Pass)},
			want:    []string{"css/css-fonts/b.html: passes now, and is listed as failing in these faces"},
		},
		"one known to fail panics": {
			results: []reftest.Result{result("a.html", reftest.Pass), result("b.html", reftest.Error)},
			want:    []string{"css/css-fonts/b.html: error: why"},
		},
		"one is not drawn": {
			results: []reftest.Result{result("b.html", reftest.Fail)},
			want:    []string{"css/css-fonts/a.html: not in the checkout's manifest"},
		},
		"one not held to its reference fails": {
			results: []reftest.Result{
				result("a.html", reftest.Pass), result("b.html", reftest.Fail), result("c.html", reftest.Fail),
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, held.Broken(tt.results))
		})
	}
}
