package sound

import (
	"errors"
	"io"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Zyko0/go-sdl3/sdl"
)

// fakeDecoder reads at most two values at a time.
type fakeDecoder struct {
	data []float32
	pos  int
}

func (d *fakeDecoder) Read(buf []float32) (int, error) {
	if d.pos == len(d.data) {
		return 0, io.EOF
	}
	n := copy(buf[:min(2, len(buf))], d.data[d.pos:])
	d.pos += n
	return n, nil
}

func (d *fakeDecoder) SetPosition(pos int64) error {
	d.pos = int(pos)
	return nil
}

func TestReadLooped(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []float32
		loop bool
		want []float32
		err  error
	}{
		{"stops at the end", []float32{1, 2, 3}, false, []float32{1, 2, 3}, io.EOF},
		{"starts over", []float32{1, 2, 3}, true, []float32{1, 2, 3, 1, 2, 3, 1, 2}, nil},
		{"longer than the buffer", []float32{1, 2, 3, 4, 5, 6, 7, 8, 9}, false, []float32{1, 2, 3, 4, 5, 6, 7, 8}, nil},
		{"looping nothing", nil, true, nil, io.EOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := make([]float32, 8)
			n, err := readLooped(&fakeDecoder{data: tc.data}, buf, tc.loop)
			if !errors.Is(err, tc.err) || !slices.Equal(buf[:n], tc.want) {
				t.Errorf("got %v, %v, want %v, %v", buf[:n], err, tc.want, tc.err)
			}
		})
	}
}

// Streams get filled before they are bound to a device.
func TestVoiceFillsWithoutADevice(t *testing.T) {
	if err := sdl.LoadLibrary(sdl.Path()); err != nil {
		t.Skipf("SDL3 isn't installed: %v", err)
	}
	v, err := newVoice(filepath.Join("..", "data", "sound", "footsteps", "footstep_left_001.ogg"), &sample{}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer v.close()
	if err := v.fill(); err != nil {
		t.Fatal(err)
	}
	if left, err := v.stream.Available(); err != nil || left == 0 {
		t.Errorf("Available() = %v, %v, want some audio", left, err)
	}
	if v.done() {
		t.Error("done before anything was played")
	}
}
