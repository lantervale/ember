//go:build chrome

package uichrome_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
)

func TestHoversSaysWhetherChromeTookThePointer(t *testing.T) {
	const page = `<!DOCTYPE html>
<body style="margin: 0">
<div style="width: 100px; height: 100px"></div>
<div style="width: 100px; height: 100px"></div>`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	}))
	defer server.Close()

	first := geom.V2(50, 50)
	second := geom.V2(50, 150)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	assert.False(t, session.Hovers(first), "before any move")

	session.Point([]uichrome.Pointer{{At: first}})

	assert.True(t, session.Hovers(first), "moved to the first")
	assert.False(t, session.Hovers(second), "the second, the pointer on the first")
}
