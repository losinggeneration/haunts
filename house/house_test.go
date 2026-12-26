package house

import "testing"

// threeRooms makes a floor with room a, b below it and c beside it, with a
// door from a into each.
func threeRooms() (f *Floor, a, b, c *Room) {
	room := func(x, y int, doors ...*Door) *Room {
		return &Room{roomDef: &roomDef{Size: RoomSize{Dx: 10, Dy: 10}}, X: x, Y: y, Doors: doors}
	}
	door := func(facing WallFacing) *Door {
		return &Door{doorDef: &doorDef{Width: 2}, Facing: facing, Pos: 4}
	}
	a = room(0, 0, door(FarLeft), door(FarRight))
	b = room(0, 10, door(NearRight))
	c = room(10, 0, door(NearLeft))
	return &Floor{Rooms: []*Room{a, b, c}}, a, b, c
}

// unmatched counts the doors on f that don't lead anywhere.
func unmatched(f *Floor) int {
	n := 0
	for _, r := range f.Rooms {
		for _, d := range r.Doors {
			if _, other := f.FindMatchingDoor(r, d); other == nil {
				n++
			}
		}
	}
	return n
}

func TestRemoveRoom(t *testing.T) {
	tests := []struct {
		name   string
		remove func(a, b, c *Room) *Room
		doors  int
	}{
		{"the one below", func(a, b, c *Room) *Room { return b }, 2},
		{"the one beside", func(a, b, c *Room) *Room { return c }, 2},
		{"the one in the middle", func(a, b, c *Room) *Room { return a }, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, a, b, c := threeRooms()
			f.removeRoom(tt.remove(a, b, c))
			doors := 0
			for _, r := range f.Rooms {
				doors += len(r.Doors)
			}
			if len(f.Rooms) != 2 || doors != tt.doors || unmatched(f) != 0 {
				t.Errorf("got %d rooms, %d doors and %d that lead nowhere, want 2, %d and 0", len(f.Rooms), doors, unmatched(f), tt.doors)
			}
		})
	}
}

// Picking up a door takes the one on the other side away too, and escape
// has to put both back.
func TestPickUpThenEscape(t *testing.T) {
	tests := []struct {
		name string
		door int
	}{
		{"door down", 0},
		{"door across", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, a, _, _ := threeRooms()
			hdt := &houseDoorTab{house: &HouseDef{Floors: []*Floor{f}}}
			hdt.pickUp(a, a.Doors[tt.door])
			hdt.onEscape()
			doors := 0
			for _, r := range f.Rooms {
				doors += len(r.Doors)
			}
			if doors != 4 || unmatched(f) != 0 {
				t.Errorf("got %d doors and %d that lead nowhere, want 4 and 0", doors, unmatched(f))
			}
		})
	}
}

func TestFadeWalls(t *testing.T) {
	const solid, faded = 255, fadedWall
	// want is each wall of a, b and c, by WallFacing: NearLeft, NearRight,
	// FarLeft, FarRight.
	tests := []struct {
		name   string
		turn   int
		open   bool
		hidden string // the room that can't be seen
		want   [3][4]byte
	}{
		{"closed", 0, false, "", [3][4]byte{{solid, solid, solid, solid}, {solid, solid, solid, solid}, {solid, solid, solid, solid}}},
		{"open", 0, true, "", [3][4]byte{{solid, solid, faded, faded}, {solid, solid, solid, solid}, {solid, solid, solid, solid}}},
		{"open into one that can't be seen", 0, true, "b", [3][4]byte{{solid, solid, solid, faded}, {solid, solid, solid, solid}, {solid, solid, solid, solid}}},
		{"quarter turn", 1, true, "", [3][4]byte{{solid, solid, solid, faded}, {solid, faded, solid, solid}, {solid, solid, solid, solid}}},
		{"half turn", 2, true, "", [3][4]byte{{solid, solid, solid, solid}, {solid, faded, solid, solid}, {faded, solid, solid, solid}}},
		{"three quarters", 3, true, "", [3][4]byte{{solid, solid, faded, solid}, {solid, solid, solid, solid}, {faded, solid, solid, solid}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, a, b, c := threeRooms()
			names := map[*Room]string{a: "a", b: "b", c: "c"}
			for _, r := range f.Rooms {
				for _, d := range r.Doors {
					d.SetOpened(tt.open)
				}
			}
			f.fadeWalls(tt.turn, func(r *Room) bool { return names[r] != tt.hidden })
			for i, r := range []*Room{a, b, c} {
				if r.wall_alpha != tt.want[i] {
					t.Errorf("%s's walls = %v, want %v", names[r], r.wall_alpha, tt.want[i])
				}
			}
		})
	}
}
