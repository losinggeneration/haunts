package sprite_test

import (
	"sync"
	"testing"
	"time"

	"github.com/MobRulesGames/haunts/sprite"
)

func think(s *sprite.Sprite, times int) {
	for range times {
		s.Think(50)
	}
}

func TestLoadSprite(t *testing.T) {
	s, err := sprite.LoadSprite("test_sprite")
	if err != nil {
		t.Errorf("LoadSprite() error = %v, want nil", err)
		return
	}
	think(s, 2000)
	s.Command("defend")
	s.Command("undamaged")
	s.Command("defend")
	s.Command("undamaged")
	think(s, 3000)
	s.Command("turn_right")
	s.Command("turn_right")
	s.Command("turn_right")
	s.Command("turn_right")
	s.Command("turn_right")
	s.Command("turn_right")
	s.Command("turn_left")
	s.Command("turn_left")
	s.Command("turn_right")
	s.Command("turn_right")
	s.Command("turn_right")
	s.Command("turn_left")
	s.Command("turn_left")
	think(s, 300)
	if got, want := s.Facing(), 1; got != want {
		t.Errorf("Facing() = %d, want %d", got, want)
	}
}

func TestCommandN(t *testing.T) {
	s, err := sprite.LoadSprite("test_sprite")
	if err != nil {
		t.Errorf("LoadSprite() error = %v, want nil", err)
		return
	}
	think(s, 2000)
	s.CommandN([]string{
		"turn_right",
		"turn_right",
		"turn_right",
		"turn_right",
		"turn_right",
		"turn_right",
		"turn_left",
		"turn_left",
		"turn_right",
		"turn_right",
		"turn_right",
		"turn_left",
		"turn_left",
	})
	s.Think(5000)
	if got, want := s.Facing(), 1; got != want {
		t.Errorf("Facing() = %d, want %d", got, want)
	}
	think(s, 3000)
}

func TestCommandSync(t *testing.T) {
	s1, err := sprite.LoadSprite("test_sprite")
	if err != nil {
		t.Errorf("first LoadSprite() error = %v, want nil", err)
	}
	s2, err := sprite.LoadSprite("test_sprite")
	if err != nil {
		t.Errorf("second LoadSprite() error = %v, want nil", err)
	}
	if t.Failed() {
		return
	}
	sprite.CommandSync([]*sprite.Sprite{s1, s2}, [][]string{{"melee"}, {"defend", "damaged"}}, "hit")
	hit := false
	for range 20 {
		s1.Think(50)
		s2.Think(50)
		if s1.Anim() == "melee_01" && s2.Anim() == "damaged_01" {
			hit = true
		}
	}
	if !hit {
		t.Errorf("sprites hit in sync = %t, want true", hit)
	}
}

// Several waiters released by the same Think used to walk off the end of the
// list, since it was filtered while being iterated.
func TestWaitReleasesEveryWaiter(t *testing.T) {
	s, err := sprite.LoadSprite("test_sprite")
	if err != nil {
		t.Fatalf("LoadSprite() error = %v, want nil", err)
	}
	think(s, 10)
	state := s.AnimState()
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() { s.Wait([]string{state}) })
	}
	time.Sleep(100 * time.Millisecond) // let them all start waiting
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	for range 100 {
		s.Think(50)
		select {
		case <-done:
			return
		default:
		}
		time.Sleep(time.Millisecond)
	}
	t.Errorf("waiters on %q still waiting after 100 Thinks", state)
}
