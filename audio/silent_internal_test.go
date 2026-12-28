package audio

import (
	"bytes"
	"errors"
	"log"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/lantervale/ember/world"
)

func logged(t *testing.T, act func()) string {
	t.Helper()
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)

	act()

	return out.String()
}

func beep(t *testing.T) *Clip {
	t.Helper()
	clip, err := NewClip(48000, 1, make([]float32, 480))
	if err != nil {
		t.Fatal(err)
	}

	return clip
}

func aWhileAgo(m *Mixer) { m.unheardSince = m.unheardSince.Add(-2 * unheardFor) }

func TestAFileWithNoDecoderNamesTheImportItWants(t *testing.T) {
	for _, c := range []struct {
		name  string
		data  string
		wants string
	}{
		{"coin.wav", "RIFF\x00\x00\x00\x00WAVEfmt ", `_ "github.com/lantervale/ember/audio/wav"`},
		{"song.ogg", "OggS\x00\x02", `_ "github.com/lantervale/ember/audio/vorbis"`},
		{"song.mp3", "ID3\x04", "WAV and Ogg Vorbis"},
		{"empty.wav", "", "WAV and Ogg Vorbis"},
	} {
		files := fstest.MapFS{c.name: {Data: []byte(c.data)}}

		_, err := Load(files, c.name)

		if !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %v is not ErrFormat", c.name, err)
			continue
		}
		if !strings.Contains(err.Error(), c.wants) || !strings.Contains(err.Error(), c.name) {
			t.Errorf("%s: %q does not say %q", c.name, err, c.wants)
		}
	}
}

func TestAMixerInNoWorldSaysOnceWhatToAdd(t *testing.T) {
	mixer := NewMixer()
	clip := beep(t)

	early := logged(t, func() {
		mixer.Play(clip)
		mixer.Play(clip)
	})
	aWhileAgo(mixer)
	late := logged(t, func() {
		mixer.Play(clip)
		mixer.PlayMusic(clip)
	})

	if early != "" {
		t.Fatalf("a sound played before the World is made says %q", early)
	}
	if strings.Count(late, "AddEntities(mixer)") != 1 {
		t.Fatalf("said %q", late)
	}
}

func TestAMixerThatIsHeardSaysNothing(t *testing.T) {
	clip := beep(t)
	for name, hear := range map[string]func(*Mixer){
		"in a World": func(m *Mixer) {
			w := world.New()
			w.AddPlugins(Plugin{})
			w.AddEntities(m)
			w.RunFrames(1)
		},
		"in a paused World": func(m *Mixer) {
			w := world.New()
			w.AddPlugins(Plugin{})
			w.AddEntities(m)
			w.Time().Scale = 0
			w.RunFrames(1)
		},
		"by a device":   func(m *Mixer) { _, _ = m.Read(make([]float32, 8)) },
		"by a recorder": func(m *Mixer) { NewRecorder(m).Mix(8) },
	} {
		mixer := NewMixer()

		said := logged(t, func() {
			mixer.Play(clip)
			hear(mixer)
			mixer.unheardSince = time.Now().Add(-2 * unheardFor)
			mixer.Play(clip)
		})

		if said != "" {
			t.Errorf("%s: said %q", name, said)
		}
	}
}
