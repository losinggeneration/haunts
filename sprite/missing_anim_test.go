package sprite

import "testing"

// Some sprites accept a command in their state graph that their animation
// graph knows nothing about.
func TestCommandWithoutAnimation(t *testing.T) {
	load := func(t *testing.T) *Sprite {
		s, err := MakeManager().LoadSprite("test_sprite")
		if err != nil {
			t.Fatalf("LoadSprite() error = %v, want nil", err)
		}
		for i := range s.shared.anim.NumEdges() {
			edge := s.shared.anim.Edge(i)
			if data := s.shared.edge_data[edge]; data.cmd == "melee" {
				data.cmd = "gone"
				s.shared.edge_data[edge] = data
			}
		}
		return s
	}

	tests := map[string]func(attacker, target *Sprite){
		"alone": func(attacker, _ *Sprite) {
			attacker.Command("melee")
		},
		"synced": func(attacker, target *Sprite) {
			CommandSync([]*Sprite{attacker, target}, [][]string{{"melee"}, {"defend", "damaged"}}, "hit")
		},
	}
	for name, command := range tests {
		t.Run(name, func(t *testing.T) {
			attacker, target := load(t), load(t)
			command(attacker, target)
			for range 200 {
				attacker.Think(50)
				target.Think(50)
			}
			if !attacker.Idle() || !target.Idle() {
				t.Errorf("Idle() = %t, %t, want true, true", attacker.Idle(), target.Idle())
			}
		})
	}
}
