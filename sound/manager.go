// Package sound plays the sound effects and the music.
package sound

import (
	"math"
	"math/rand/v2"
	"path/filepath"
	"time"

	"github.com/MobRulesGames/haunts/base"
	"github.com/Zyko0/go-sdl3/sdl"
)

const (
	tick = 15 * time.Millisecond

	// fadeTime is the time constant for changes to the music. After this long
	// about two thirds of a change have happened.
	fadeTime = 300 * time.Millisecond

	// Music that is fading out stops once it's quieter than this.
	silence = 0.001
)

// All of the sound is handled by one goroutine that runs what is sent here.
// This is nil if there is no sound, in which case everything here does nothing.
var requests chan func(*player)

// Init starts the sound system. SDL has to be initialized already, and Quit has
// to be called before SDL quits. The game works without sound, so problems are
// only logged.
func Init() {
	dir := filepath.Join(base.GetDataDir(), "sound")
	events, err := loadEvents(filepath.Join(dir, "events.json"))
	if err != nil {
		base.Error().Printf("Unable to load the sound events: %v", err)
		return
	}
	if err := sdl.InitSubSystem(sdl.INIT_AUDIO); err != nil {
		base.Error().Printf("Unable to initialize the sound system: %v", err)
		return
	}
	device, err := sdl.AUDIO_DEVICE_DEFAULT_PLAYBACK.OpenAudioDevice(nil)
	if err != nil {
		base.Error().Printf("Unable to open an audio device: %v", err)
		return
	}
	p := &player{device: device, dir: dir, events: events, broken: make(map[string]bool)}
	requests = make(chan func(*player), 100)
	go p.run(requests)
}

// Quit stops all sound. Nothing else in this package can be used after this.
func Quit() {
	if requests == nil {
		return
	}
	done := make(chan struct{})
	requests <- func(p *player) {
		p.close()
		close(done)
	}
	<-done
}

// PlayMusic fades out the current music and starts the event called name,
// unless that is what is playing already.
func PlayMusic(name string) {
	request(func(p *player) { p.playMusic(name) })
}

// StopMusic fades out the current music.
func StopMusic() {
	request(func(p *player) { p.stopMusic() })
}

// SetMusicParam changes how the current music sounds, like its tension_level.
func SetMusicParam(name string, val float64) {
	request(func(p *player) { p.setMusicParam(name, val) })
}

// PlaySound plays the event called name once.
func PlaySound(name string, volume float64) {
	request(func(p *player) { p.playSound(name, volume) })
}

func request(f func(*player)) {
	if requests != nil {
		requests <- f
	}
}

type player struct {
	device sdl.AudioDeviceID
	dir    string
	events eventMap
	broken map[string]bool // names that have been complained about already

	voices  []*voice // sound effects that are playing
	pending []pendingSound
	music   []*music // the current one is last, the others are fading out
	closed  bool
}

// A pendingSound is a sample that starts later than the event that it's in.
type pendingSound struct {
	at     time.Time
	sample *sample
	volume float64
}

type music struct {
	name     string
	event    *event
	voices   []*voice
	volume   fade
	params   map[string]*fade
	stopping bool
}

// A fade is a value that gradually moves to its target.
type fade struct {
	cur, target float64
}

func (f *fade) step(dt time.Duration) {
	f.cur += (f.target - f.cur) * (1 - math.Exp(-dt.Seconds()/fadeTime.Seconds()))
}

func (p *player) run(requests <-chan func(*player)) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	last := time.Now()
	for !p.closed {
		select {
		case f := <-requests:
			f(p)
		case now := <-ticker.C:
			p.think(now, now.Sub(last))
			last = now
		}
	}
}

func (p *player) close() {
	for _, v := range p.voices {
		v.close()
	}
	for _, m := range p.music {
		m.close()
	}
	p.device.Close()
	p.closed = true
}

func (p *player) think(now time.Time, dt time.Duration) {
	var later []pendingSound
	for _, s := range p.pending {
		if s.at.After(now) {
			later = append(later, s)
		} else {
			p.start(s.sample, s.volume)
		}
	}
	p.pending = later

	var playing []*voice
	for _, v := range p.voices {
		if err := v.fill(); err != nil || v.done() {
			v.close()
			continue
		}
		playing = append(playing, v)
	}
	p.voices = playing

	var kept []*music
	for _, m := range p.music {
		m.step(dt)
		if m.stopping && m.volume.cur < silence {
			m.close()
			continue
		}
		kept = append(kept, m)
	}
	p.music = kept
}

// complain logs something about name, but only once since the same sounds tend
// to be played a lot.
func (p *player) complain(name string, problem any) {
	if !p.broken[name] {
		p.broken[name] = true
		base.Warn().Printf("Unable to play '%s': %v", name, problem)
	}
}

func (p *player) playSound(name string, volume float64) {
	e, ok := p.events.find(name)
	if !ok {
		p.complain(name, "no such event")
		return
	}
	volume *= e.Volume
	now := time.Now()
	for i := range e.Sounds {
		s := &e.Sounds[i]
		at := now.Add(ms(s.Delay))
		for range max(s.Count, 1) {
			if at.After(now) {
				p.pending = append(p.pending, pendingSound{at: at, sample: s, volume: volume})
			} else {
				p.start(s, volume)
			}
			at = at.Add(ms(s.Interval))
		}
	}
}

func ms(s span) time.Duration {
	return time.Duration(s.pick() * float64(time.Millisecond))
}

// load gets one of the sample's files ready to play. It returns nil if that
// doesn't work.
func (p *player) load(s *sample, loop bool, gain float64) *voice {
	if len(s.Files) == 0 {
		return nil
	}
	name := s.Files[rand.IntN(len(s.Files))]
	v, err := newVoice(filepath.Join(p.dir, filepath.FromSlash(name)), s, loop)
	if err != nil {
		p.complain(name, err)
		return nil
	}
	v.setGain(gain)
	if err := v.fill(); err != nil {
		p.complain(name, err)
		v.close()
		return nil
	}
	return v
}

func (p *player) start(s *sample, volume float64) {
	v := p.load(s, false, volume)
	if v == nil {
		return
	}
	if err := p.device.BindAudioStream(v.stream); err != nil {
		p.complain(s.Files[0], err)
		v.close()
		return
	}
	p.voices = append(p.voices, v)
}

// current returns the music that is playing, not counting any that is fading
// out.
func (p *player) current() *music {
	if len(p.music) == 0 || p.music[len(p.music)-1].stopping {
		return nil
	}
	return p.music[len(p.music)-1]
}

func (p *player) playMusic(name string) {
	e, ok := p.events.find(name)
	if !ok {
		p.complain(name, "no such event")
		return
	}
	if cur := p.current(); cur != nil && cur.event == e {
		return
	}
	p.stopMusic()
	m := &music{name: name, event: e, volume: fade{cur: 1, target: 1}, params: make(map[string]*fade)}
	var streams []*sdl.AudioStream
	for i := range e.Sounds {
		s := &e.Sounds[i]
		if s.Param != "" && m.params[s.Param] == nil {
			m.params[s.Param] = &fade{}
		}
		if v := p.load(s, e.Loop, m.gain(s)); v != nil {
			m.voices = append(m.voices, v)
			streams = append(streams, v.stream)
		}
	}
	if len(streams) == 0 {
		return
	}
	// Binding them all at once keeps the layers in sync.
	if err := p.device.BindAudioStreams(streams); err != nil {
		p.complain(name, err)
		m.close()
		return
	}
	p.music = append(p.music, m)
}

func (p *player) stopMusic() {
	if cur := p.current(); cur != nil {
		cur.volume.target = 0
		cur.stopping = true
	}
}

func (p *player) setMusicParam(name string, val float64) {
	cur := p.current()
	if cur == nil {
		return
	}
	param, ok := cur.params[name]
	if !ok {
		p.complain(cur.name, "it has no parameter "+name)
		return
	}
	param.target = val
}

// gain returns how loud s should be right now.
func (m *music) gain(s *sample) float64 {
	gain := m.event.Volume * m.volume.cur
	if param := m.params[s.Param]; param != nil {
		gain *= s.Curve.at(param.cur)
	}
	return gain
}

func (m *music) step(dt time.Duration) {
	m.volume.step(dt)
	for _, param := range m.params {
		param.step(dt)
	}
	for _, v := range m.voices {
		v.setGain(m.gain(v.sample))
		_ = v.fill()
	}
}

func (m *music) close() {
	for _, v := range m.voices {
		v.close()
	}
}
