package reftest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/reftest"
)

func TestAListIsNotRewrittenWithLessThanItHeld(t *testing.T) {
	const held = "# header\na.html ref chrome\nb.html ref\n"
	pass := func(path string) reftest.Result {
		return reftest.Result{Path: path, Status: reftest.Pass}
	}
	likeChrome := func(path string) reftest.Result {
		r := pass(path)
		r.Chrome = &reftest.ChromeResult{OK: true}

		return r
	}
	tests := map[string]struct {
		results []reftest.Result
		shrink  bool
		want    string
		refused string
	}{
		"all it held": {
			results: []reftest.Result{likeChrome("a.html"), pass("b.html")},
			want:    "# new\na.html ref chrome\nb.html ref\n",
		},
		"more": {
			results: []reftest.Result{likeChrome("a.html"), pass("b.html"), pass("c.html")},
			want:    "# new\na.html ref chrome\nb.html ref\nc.html ref\n",
		},
		"one less": {
			results: []reftest.Result{likeChrome("a.html")},
			want:    held,
			refused: "1 of the 2 tests",
		},
		"as many, others": {
			results: []reftest.Result{pass("c.html"), pass("d.top()")},
			want:    held,
			refused: "2 of the 2 tests",
		},
		"a run without Chrome": {
			results: []reftest.Result{pass("a.html"), pass("b.html")},
			want:    held,
			refused: "1 of the 2 tests",
		},
		"one less, as meant": {
			results: []reftest.Result{pass("b.html")},
			shrink:  true,
			want:    "# new\nb.html ref\n",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			list := filepath.Join(t.TempDir(), "expected.txt")
			require.NoError(t, os.WriteFile(list, []byte(held), 0o600))

			err := reftest.RewriteExpectations(list, "new", tt.results, tt.shrink)

			if tt.refused == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.refused)
			}
			got, readErr := os.ReadFile(list)
			require.NoError(t, readErr)
			assert.Equal(t, tt.want, string(got))
		})
	}
}

func TestANewListIsWritten(t *testing.T) {
	list := filepath.Join(t.TempDir(), "expected.txt")
	results := []reftest.Result{{Path: "a.html", Status: reftest.Pass}}

	require.NoError(t, reftest.RewriteExpectations(list, "new", results, false))

	got, err := os.ReadFile(list)
	require.NoError(t, err)
	assert.Equal(t, "# new\na.html ref\n", string(got))
}

func TestAFileThatIsNoListIsNotRewritten(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.txt")
	require.NoError(t, os.WriteFile(file, []byte("some notes\n"), 0o600))

	require.Error(t, reftest.RewriteExpectations(file, "new", nil, false))

	got, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "some notes\n", string(got))
}
