package sound

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path"
	"strings"
)

// An event is something that can be played by name, see data/sound/events.json.
// It plays all of its sounds together.
type event struct {
	Volume float64
	Loop   bool
	Sounds []sample
}

// A sample is one part of an event.
type sample struct {
	// One of these gets picked at random. They are relative to data/sound.
	Files []string

	Volume span
	Pitch  span // in semitones
	Delay  span // in ms, from the start of the event

	// How often to play this, if it's more than once, and the time in ms from
	// the start of one to the start of the next.
	Count    int
	Interval span

	// If Param is set then the volume also depends on that parameter of the
	// music, Curve has the points to interpolate between.
	Param string
	Curve curve
}

// A span is a range to pick a random value from.
type span [2]float64

func (s span) pick() float64 {
	return s[0] + rand.Float64()*(s[1]-s[0])
}

// A curve is a list of x, y points ordered by x.
type curve [][2]float64

// at interpolates between the points, and is constant beyond the ends.
func (c curve) at(x float64) float64 {
	if len(c) == 0 {
		return 1
	}
	if x <= c[0][0] {
		return c[0][1]
	}
	for i := 1; i < len(c); i++ {
		a, b := c[i-1], c[i]
		if x < b[0] {
			return a[1] + (b[1]-a[1])*(x-a[0])/(b[0]-a[0])
		}
	}
	return c[len(c)-1][1]
}

type eventMap map[string]*event

func loadEvents(filename string) (eventMap, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var raw eventMap
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	events := make(eventMap, len(raw))
	for name, e := range raw {
		events[eventKey(name)] = e
	}
	return events, nil
}

func (m eventMap) find(name string) (*event, bool) {
	e, ok := m[eventKey(name)]
	return e, ok
}

// eventKey evens out the double slashes and the case, the game's data isn't
// consistent about those.
func eventKey(name string) string {
	return strings.ToLower(path.Clean(name))
}
