package ember_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// pure are the packages that build without cgo, for the browser among
// others, as AGENT.md lists them.
var pure = []string{ //nolint:gochecknoglobals // the guarded list
	"./render", "./scene", "./world", "./ui", "./twod", "./twod/light", "./camera", "./automation",
	"./collide", "./nav", "./ease", "./audio", "./anim", "./gltf", "./svg", "./platform/menu", "./clock", "./css",
	"./kit", "./dom",
}

func TestThePurePackagesStayPureGo(t *testing.T) {
	cmd := exec.Command("go", append([]string{"list", "-deps"}, pure...)...)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list with CGO_ENABLED=0: %v\n%s", err, out)
	}
	for _, dep := range strings.Fields(string(out)) {
		for _, banned := range []string{
			"/gpu", "/internal/wgpu", "/platform/desktop", "/internal/audiodevice", "go-gl/", "ebitengine/oto",
		} {
			if strings.Contains(dep, banned) {
				t.Errorf("a pure package depends on %s", dep)
			}
		}
		if dep == "C" {
			t.Error("a pure package depends on cgo")
		}
	}
}
