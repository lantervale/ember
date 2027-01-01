//go:build chrome

package uichrome

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
)

// Chrome now and then shows a page at rest though the pointer was given to it (ember#2205). Here the pointer is
// taken away to have it do so.
func TestAPictureWithoutItsPointerIsTakenAgainWithIt(t *testing.T) {
	const page = `<!DOCTYPE html>
<style>div:hover { background: red }</style>
<body style="margin: 0"><div style="width: 100px; height: 100px"></div>`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	}))
	defer server.Close()

	onIt := geom.V2(50, 50)
	path := []Pointer{{At: onIt}}
	session := Open(t, server.URL, geom.V2(200, 200), 1)
	session.pointUntilTaken(path)
	pointed := session.Shot()

	session.Mouse("mouseMoved", offPage, 0)
	require.False(t, session.Hovers(onIt))
	require.NotZero(t, Compare(pointed, session.Shot()).Pixels)

	d, took, err := settled(pointed, pointedShots, 0, session.pointedShot(path))

	require.NoError(t, err)
	assert.Equal(t, 2, took)
	assert.Zero(t, d.Pixels)
}
