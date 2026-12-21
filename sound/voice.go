package sound

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"unsafe"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/jfreymuth/oggvorbis"
)

// bufferSeconds is how much audio is decoded ahead of what is playing.
const bufferSeconds = 0.5

// A voice is a single file that is playing.
type voice struct {
	file   *os.File
	dec    *oggvorbis.Reader
	stream *sdl.AudioStream
	loop   bool
	ended  bool // everything has been handed to the stream

	sample *sample
	volume float64 // what the sample's volume came out as
}

func newVoice(filename string, s *sample, loop bool) (*voice, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	dec, err := oggvorbis.NewReader(file)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	spec := sdl.AudioSpec{
		Format:   sdl.AUDIO_F32,
		Channels: int32(dec.Channels()),
		Freq:     int32(dec.SampleRate()),
	}
	// The output format changes to what the device needs once this is bound to it,
	// but a stream doesn't take any data without having one.
	stream, err := sdl.CreateAudioStream(&spec, &spec)
	if err != nil {
		file.Close()
		return nil, err
	}
	v := &voice{file: file, dec: dec, stream: stream, loop: loop, sample: s, volume: s.Volume.pick()}
	if semitones := s.Pitch.pick(); semitones != 0 {
		if err := stream.SetFrequencyRatio(float32(math.Pow(2, semitones/12))); err != nil {
			v.close()
			return nil, err
		}
	}
	return v, nil
}

func (v *voice) close() {
	v.stream.Destroy()
	v.file.Close()
}

func (v *voice) setGain(gain float64) {
	_ = v.stream.SetGain(float32(gain * v.volume))
}

// fill tops up the stream.
func (v *voice) fill() error {
	want := int32(bufferSeconds * float64(v.dec.SampleRate()*v.dec.Channels()*4))
	buf := make([]float32, 4096)
	for !v.ended {
		queued, err := v.stream.Queued()
		if err != nil {
			return err
		}
		if queued >= want {
			return nil
		}
		n, err := readLooped(v.dec, buf, v.loop)
		if n > 0 {
			if err := v.stream.PutData(unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), n*4)); err != nil {
				return err
			}
		}
		if errors.Is(err, io.EOF) {
			v.ended = true
			return v.stream.Flush()
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// done reports whether everything has been played.
func (v *voice) done() bool {
	if !v.ended {
		return false
	}
	left, err := v.stream.Available()
	return err != nil || left == 0
}

type decoder interface {
	Read([]float32) (int, error)
	SetPosition(int64) error
}

// readLooped fills buf from dec. If loop is set it starts over at the end,
// otherwise it returns io.EOF there.
func readLooped(dec decoder, buf []float32, loop bool) (int, error) {
	total := 0
	rewound := false
	for total < len(buf) {
		n, err := dec.Read(buf[total:])
		total += n
		if n > 0 {
			rewound = false
		}
		if errors.Is(err, io.EOF) {
			// Reading nothing twice in a row means that there is nothing to loop.
			if !loop || rewound {
				return total, io.EOF
			}
			if err := dec.SetPosition(0); err != nil {
				return total, err
			}
			rewound = true
			continue
		}
		if err != nil {
			return total, err
		}
	}
	return total, nil
}
