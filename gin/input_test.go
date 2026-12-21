package gin_test

import (
	"testing"
	"unicode"

	"github.com/MobRulesGames/haunts/gin"
)

func event(id gin.KeyId, amt float64, timestamp int64) gin.OsEvent {
	return gin.OsEvent{KeyId: id, Press_amt: amt, Timestamp: timestamp}
}

func expect[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestNaturalKey(t *testing.T) {
	setup := func() (input *gin.Input, keya, keyb gin.Key) {
		input = gin.Make()
		return input, input.GetKey('a'), input.GetKey('b')
	}

	t.Run("Single key press or release per frame sets basic keyState values properly.", func(t *testing.T) {
		input, keya, keyb := setup()

		input.Think(10, false, []gin.OsEvent{event('a', 1, 5)})
		expect(t, "frame 1: a.FramePressCount()", keya.FramePressCount(), 1)
		expect(t, "frame 1: a.FrameReleaseCount()", keya.FrameReleaseCount(), 0)
		expect(t, "frame 1: b.FramePressCount()", keyb.FramePressCount(), 0)
		expect(t, "frame 1: b.FrameReleaseCount()", keyb.FrameReleaseCount(), 0)

		input.Think(20, false, []gin.OsEvent{event('b', 1, 15)})
		expect(t, "frame 2: a.FramePressCount()", keya.FramePressCount(), 0)
		expect(t, "frame 2: a.FrameReleaseCount()", keya.FrameReleaseCount(), 0)
		expect(t, "frame 2: b.FramePressCount()", keyb.FramePressCount(), 1)
		expect(t, "frame 2: b.FrameReleaseCount()", keyb.FrameReleaseCount(), 0)

		input.Think(30, false, []gin.OsEvent{event('a', 0, 25)})
		expect(t, "frame 3: a.FramePressCount()", keya.FramePressCount(), 0)
		expect(t, "frame 3: a.FrameReleaseCount()", keya.FrameReleaseCount(), 1)
		expect(t, "frame 3: b.FramePressCount()", keyb.FramePressCount(), 0)
		expect(t, "frame 3: b.FrameReleaseCount()", keyb.FrameReleaseCount(), 0)
	})

	t.Run("Multiple key presses in a single frame work.", func(t *testing.T) {
		input, keya, keyb := setup()
		input.Think(10, false, []gin.OsEvent{
			event('a', 1, 4),
			event('a', 0, 5),
			event('a', 1, 6),
			event('b', 1, 7),
			event('a', 0, 8),
			event('a', 1, 9),
		})
		expect(t, "a.FramePressCount()", keya.FramePressCount(), 3)
		expect(t, "a.FrameReleaseCount()", keya.FrameReleaseCount(), 2)
		expect(t, "b.FramePressCount()", keyb.FramePressCount(), 1)
		expect(t, "b.FrameReleaseCount()", keyb.FrameReleaseCount(), 0)
	})

	t.Run("Redundant events don't generate redundant events.", func(t *testing.T) {
		input, keya, _ := setup()
		input.Think(10, false, []gin.OsEvent{
			event('a', 1, 4),
			event('a', 1, 5),
			event('a', 1, 6),
			event('b', 1, 7),
			event('a', 0, 8),
			event('a', 0, 9),
		})
		expect(t, "a.FramePressCount()", keya.FramePressCount(), 1)
		expect(t, "a.FrameReleaseCount()", keya.FrameReleaseCount(), 1)
	})

	t.Run("Key.FramePressSum() works.", func(t *testing.T) {
		input, keya, keyb := setup()

		// The first frame's event is deliberately sent again in the second frame.
		events := []gin.OsEvent{event('a', 1, 3)}
		input.Think(10, false, events)
		events = append(events, event('a', 0, 14), event('a', 1, 16))
		input.Think(20, false, events)
		expect(t, "a.FramePressSum()", keya.FramePressSum(), 8.0)

		input.Think(30, false, []gin.OsEvent{event('b', 1, 22), event('b', 0, 24)})
		expect(t, "b.FramePressSum() after release", keyb.FramePressSum(), 2.0)

		input.Think(40, false, []gin.OsEvent{event('b', 1, 35)})
		expect(t, "b.FramePressSum() while held", keyb.FramePressSum(), 5.0)
	})

	t.Run("Key.FramePressAvg() works.", func(t *testing.T) {
		input, keya, keyb := setup()

		input.Think(10, false, nil)
		input.Think(20, false, []gin.OsEvent{
			event('a', 1, 10),
			event('a', 0, 12),
			event('a', 1, 14),
			event('a', 0, 16),
			event('a', 1, 18),
			event('a', 0, 20),
		})
		expect(t, "a.FramePressAvg()", keya.FramePressAvg(), 0.6)

		// The first frame's event is deliberately sent again in the second frame.
		events := []gin.OsEvent{event('b', 1, 25)}
		input.Think(30, false, events)
		events = append(events, event('b', 0, 35))
		input.Think(40, false, events)
		expect(t, "b.FramePressAvg()", keyb.FramePressAvg(), 0.5)
	})
}

// pressedDerivedKey returns a fresh input with a derived key, ABc_Ef, that has
// been pressed through its first binding.
//
// ABc_Ef should be down if either ab and not c, or e and not f (or both)
// That is to say the following (and no others) should all trigger it:
// A B c e f
// A B c e F
// A B c E f
// A B c E F
// a b c E f
// a b C E f
// a B c E f
// a B C E f
// A b c E f
// A b C E f
// A B C E f
func pressedDerivedKey(t *testing.T) (*gin.Input, gin.Key) {
	t.Helper()
	input := gin.Make()
	abcBinding := input.MakeBinding('a', []gin.KeyId{'b', 'c'}, []bool{true, false})
	efBinding := input.MakeBinding('e', []gin.KeyId{'f'}, []bool{false})
	key := input.BindDerivedKey("ABc_Ef", abcBinding, efBinding)

	input.Think(10, false, []gin.OsEvent{event('b', 1, 1), event('a', 1, 1)})
	expect(t, "first binding: FramePressAmt()", key.FramePressAmt(), 1.0)
	expect(t, "first binding: IsDown()", key.IsDown(), true)
	expect(t, "first binding: FramePressCount()", key.FramePressCount(), 1)
	return input, key
}

func TestDerivedKey(t *testing.T) {
	tests := []struct {
		name         string
		events       []gin.OsEvent
		wantDown     bool
		wantReleases int
	}{
		{
			name:         "Release happens once primary key is released",
			events:       []gin.OsEvent{event('a', 0, 11)},
			wantDown:     false,
			wantReleases: 1,
		},
		{
			name:         "Key remains down when a down modifier is released",
			events:       []gin.OsEvent{event('b', 0, 11)},
			wantDown:     true,
			wantReleases: 0,
		},
		{
			name:         "Key remains down when an up modifier is pressed",
			events:       []gin.OsEvent{event('c', 1, 11)},
			wantDown:     true,
			wantReleases: 0,
		},
		{
			name:         "Release isn't affected by releasing b first",
			events:       []gin.OsEvent{event('b', 0, 11), event('a', 0, 11)},
			wantDown:     false,
			wantReleases: 1,
		},
		{
			name:         "Release isn't affected by pressing c first",
			events:       []gin.OsEvent{event('c', 1, 11), event('a', 0, 11)},
			wantDown:     false,
			wantReleases: 1,
		},
		{
			name:         "Pressing a second binding should not generate another press on the derived key",
			events:       []gin.OsEvent{event('e', 1, 11)},
			wantDown:     true,
			wantReleases: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, key := pressedDerivedKey(t)

			input.Think(20, false, tt.events)
			expect(t, "IsDown()", key.IsDown(), tt.wantDown)
			expect(t, "FramePressCount()", key.FramePressCount(), 0)
			expect(t, "FrameReleaseCount()", key.FrameReleaseCount(), tt.wantReleases)

			// Reset keys
			input.Think(30, false, []gin.OsEvent{
				event('a', 0, 21),
				event('b', 0, 21),
				event('c', 0, 21),
				event('e', 0, 21),
			})
			expect(t, "after reset: FramePressAmt()", key.FramePressAmt(), 0.0)
			expect(t, "after reset: IsDown()", key.IsDown(), false)

			// Test that second binding can trigger a press
			input.Think(40, false, []gin.OsEvent{event('e', 1, 31)})
			expect(t, "second binding: FramePressAmt()", key.FramePressAmt(), 1.0)
			expect(t, "second binding: IsDown()", key.IsDown(), true)
			expect(t, "second binding: FramePressCount()", key.FramePressCount(), 1)

			// Reset keys
			input.Think(50, false, []gin.OsEvent{event('e', 0, 41)})

			// Test that first binding doesn't trigger a press if modifiers aren't set first
			input.Think(60, false, []gin.OsEvent{event('a', 1, 51), event('b', 1, 51)})
			expect(t, "primary before modifier: IsDown()", key.IsDown(), false)
			expect(t, "primary before modifier: FramePressCount()", key.FramePressCount(), 0)
		})
	}
}

func TestNestedDerivedKey(t *testing.T) {
	tests := []struct {
		order         string
		wantABDown    bool
		wantABPresses int
		wantCDown     bool
		wantCPresses  int
	}{
		{order: "bac", wantABDown: true, wantABPresses: 1, wantCDown: true, wantCPresses: 1},
		{order: "abc", wantABDown: false, wantABPresses: 0, wantCDown: false, wantCPresses: 0},
		{order: "acb", wantABDown: false, wantABPresses: 0, wantCDown: false, wantCPresses: 0},
		{order: "bca", wantABDown: true, wantABPresses: 1, wantCDown: false, wantCPresses: 0},
		{order: "cab", wantABDown: false, wantABPresses: 0, wantCDown: false, wantCPresses: 0},
		{order: "cba", wantABDown: true, wantABPresses: 1, wantCDown: false, wantCPresses: 0},
	}
	for _, tt := range tests {
		t.Run(tt.order, func(t *testing.T) {
			input := gin.Make()
			ab := input.BindDerivedKey("AB", input.MakeBinding('a', []gin.KeyId{'b'}, []bool{true}))
			abC := input.BindDerivedKey("AB_C", input.MakeBinding('c', []gin.KeyId{ab.Id()}, []bool{true}))

			var events []gin.OsEvent
			for _, c := range tt.order {
				events = append(events, event(gin.KeyId(c), 1, 1))
			}
			input.Think(10, false, events)

			expect(t, "AB.IsDown()", ab.IsDown(), tt.wantABDown)
			expect(t, "AB.FramePressCount()", ab.FramePressCount(), tt.wantABPresses)
			expect(t, "AB_C.IsDown()", abC.IsDown(), tt.wantCDown)
			expect(t, "AB_C.FramePressCount()", abC.FramePressCount(), tt.wantCPresses)
		})
	}
}

func TestEventGroups(t *testing.T) {
	tests := []struct {
		order string // lower case presses a key, upper case releases it
		want  []int  // number of events in each group
	}{
		{order: "abcd", want: []int{1, 1, 1, 1}},
		{order: "dbca", want: []int{1, 1, 2, 3}},
		{order: "dcba", want: []int{1, 2, 1, 3}},
		{order: "bcda", want: []int{1, 1, 1, 2}},
		// This test also checks that a derived key stays down until the primary key is released
		// CD is used here after D is released to trigger AB_CD
		{order: "dcbDad", want: []int{1, 2, 1, 1, 3, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.order, func(t *testing.T) {
			input := gin.Make()
			ab := input.BindDerivedKey("AB", input.MakeBinding('a', []gin.KeyId{'b'}, []bool{true}))
			cd := input.BindDerivedKey("CD", input.MakeBinding('c', []gin.KeyId{'d'}, []bool{true}))
			input.BindDerivedKey("AB CD", input.MakeBinding(ab.Id(), []gin.KeyId{cd.Id()}, []bool{true}))

			var events []gin.OsEvent
			for i, c := range tt.order {
				amt := 1.0
				if unicode.IsUpper(c) {
					amt = 0
				}
				events = append(events, event(gin.KeyId(unicode.ToLower(c)), amt, int64(i+1)))
			}

			groups := input.Think(10, false, events)
			if len(groups) != len(tt.want) {
				t.Fatalf("len(groups) = %d, want %d", len(groups), len(tt.want))
			}
			for i, want := range tt.want {
				if got := len(groups[i].Events); got != want {
					t.Fatalf("len(groups[%d].Events) = %d, want %d", i, got, want)
				}
			}
		})
	}
}

func TestAxis(t *testing.T) {
	t.Run("Axes aggregate press amts and report IsDown() properly.", func(t *testing.T) {
		input := gin.Make()
		x := input.GetKey(gin.MouseXAxis)
		input.Think(10, false, []gin.OsEvent{
			event(x.Id(), 1, 5),
			event(x.Id(), 10, 6),
			event(x.Id(), -3, 7),
		})
		expect(t, "FramePressAmt()", x.FramePressAmt(), -3.0)
		expect(t, "FramePressSum()", x.FramePressSum(), 8.0)
	})

	t.Run("Axes can sum to zero and still be down.", func(t *testing.T) {
		input := gin.Make()
		x := input.GetKey(gin.MouseXAxis)

		input.Think(0, false, nil)
		expect(t, "before events: FramePressSum()", x.FramePressSum(), 0.0)
		expect(t, "before events: IsDown()", x.IsDown(), false)

		input.Think(10, false, []gin.OsEvent{event(x.Id(), 5, 5), event(x.Id(), -5, 6)})
		expect(t, "after events: FramePressSum()", x.FramePressSum(), 0.0)
		expect(t, "after events: IsDown()", x.IsDown(), true)

		input.Think(20, false, nil)
		expect(t, "idle frame: FramePressSum()", x.FramePressSum(), 0.0)
		expect(t, "idle frame: IsDown()", x.IsDown(), false)
	})
}

// listener checks the state of key as each event group is handled.
type listener struct {
	t   *testing.T
	key gin.Key

	pressCounts   []int
	releaseCounts []int
	pressAmts     []float64
}

func (l *listener) HandleEventGroup(eg gin.EventGroup) {
	l.t.Helper()
	if len(l.pressCounts) == 0 || len(l.releaseCounts) == 0 || len(l.pressAmts) == 0 {
		l.t.Fatalf("unexpected event group at timestamp %d: %v", eg.Timestamp, eg.Events)
	}
	expect(l.t, "CurPressCount()", l.key.CurPressCount(), l.pressCounts[0])
	expect(l.t, "CurReleaseCount()", l.key.CurReleaseCount(), l.releaseCounts[0])
	expect(l.t, "CurPressAmt()", l.key.CurPressAmt(), l.pressAmts[0])
	l.pressCounts = l.pressCounts[1:]
	l.releaseCounts = l.releaseCounts[1:]
	l.pressAmts = l.pressAmts[1:]
}

func (l *listener) Think(int64) {
	l.t.Helper()
	expect(l.t, "remaining press counts", len(l.pressCounts), 0)
	expect(l.t, "remaining release counts", len(l.releaseCounts), 0)
	expect(l.t, "remaining press amts", len(l.pressAmts), 0)
}

func TestEventListener(t *testing.T) {
	tests := []struct {
		key           string
		pressCounts   []int
		releaseCounts []int
		pressAmts     []float64
	}{
		{
			key:           "a",
			pressCounts:   []int{1, 1, 1, 2, 2, 2},
			releaseCounts: []int{0, 1, 1, 1, 1, 2},
			pressAmts:     []float64{1, 0, 0, 1, 1, 0},
		},
		{
			key:           "b",
			pressCounts:   []int{0, 0, 1, 1, 1, 1},
			releaseCounts: []int{0, 0, 0, 0, 1, 1},
			pressAmts:     []float64{0, 0, 1, 1, 0, 0},
		},
		{
			key:           "AB",
			pressCounts:   []int{0, 0, 0, 1, 1, 1},
			releaseCounts: []int{0, 0, 0, 0, 0, 1},
			pressAmts:     []float64{0, 0, 0, 1, 1, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			input := gin.Make()
			input.BindDerivedKey("AB", input.MakeBinding('a', []gin.KeyId{'b'}, []bool{true}))
			input.RegisterEventListener(&listener{
				t:             t,
				key:           input.GetKeyByName(tt.key),
				pressCounts:   tt.pressCounts,
				releaseCounts: tt.releaseCounts,
				pressAmts:     tt.pressAmts,
			})
			input.Think(0, false, []gin.OsEvent{
				event('a', 1, 1),
				event('a', 0, 2),
				event('b', 1, 3),
				event('a', 1, 4),
				event('b', 0, 5),
				event('a', 0, 6),
			})
		})
	}
}
