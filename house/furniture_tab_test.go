package house

import "testing"

func TestRoomSizes(t *testing.T) {
	saved := tags.RoomSizes
	defer func() { tags.RoomSizes = saved }()
	tags.RoomSizes = []RoomSize{{"Tiny", 4, 4}, {"Medium_A", 20, 15}, {"Medium_B", 15, 20}}

	tests := []struct {
		name   string
		size   RoomSize
		index  int
		picked int
		want   RoomSize
	}{
		{"listed", RoomSize{"Medium_B", 15, 20}, 2, 2, RoomSize{"Medium_B", 15, 20}},
		{"old name", RoomSize{"Medium", 20, 15}, 1, 1, RoomSize{"Medium", 20, 15}},
		{"not listed is kept", RoomSize{"Hall", 5, 19}, -1, 0, RoomSize{"Hall", 5, 19}},
		{"picking another", RoomSize{"Hall", 5, 19}, -1, 1, RoomSize{"Medium_A", 20, 15}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sizeIndex(tt.size); got != tt.index {
				t.Errorf("sizeIndex(%v) = %d, want %d", tt.size, got, tt.index)
			}
			// The dropdown shows the room's size, or stays on the first one.
			w := FurniturePanel{Room: &roomDef{Size: tt.size}, size_index: max(tt.index, 0)}
			w.takeSize(tt.picked)
			if w.Room.Size != tt.want {
				t.Errorf("after picking %d the room is %v, want %v", tt.picked, w.Room.Size, tt.want)
			}
		})
	}
}
