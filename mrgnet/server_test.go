package mrgnet

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	denizens  NetId = 11
	intruders NetId = 22
	stranger  NetId = 33
)

func startServer(t *testing.T) (path string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "games.gob")
	restartServer(t, path)
	return path
}

func restartServer(t *testing.T, path string) {
	t.Helper()
	s, err := NewServer(path)
	if err != nil {
		t.Fatal(err)
	}
	useServer(t, s)
}

// do is for actions that have to work.
func do[Resp any](t *testing.T, name string, req any) Resp {
	t.Helper()
	var resp Resp
	if err := DoAction(name, req, &resp); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return resp
}

func fails(t *testing.T, name string, req any, want string) {
	t.Helper()
	var resp struct{}
	if err := DoAction(name, req, &resp); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%s %+v: got error %v, want one with %q", name, req, err, want)
	}
}

func newGame(t *testing.T) GameKey {
	t.Helper()
	key := do[NewGameResponse](t, "new", NewGameRequest{Id: denizens}).Game_key
	do[UpdateGameResponse](t, "update", UpdateGameRequest{Id: denizens, Game_key: key, Script: "Lvl01.lua"})
	return key
}

// takeTurn sends everything that the game does for one turn, starting at 0.
func takeTurn(t *testing.T, key GameKey, turn int) {
	t.Helper()
	req := UpdateGameRequest{Id: denizens, Game_key: key, Round: turn / 2}
	if turn%2 == 1 {
		req.Id = intruders
		req.Intruders = true
	}
	begin, end := req, req
	begin.Before = []byte{'b', byte(turn)}
	end.Execs = []byte{'e', byte(turn)}
	end.After = []byte{'a', byte(turn)}
	do[UpdateGameResponse](t, "update", begin)
	do[UpdateGameResponse](t, "update", end)
}

func TestUser(t *testing.T) {
	path := startServer(t)
	if got := do[UpdateUserResponse](t, "user", UpdateUserRequest{Id: denizens}); got.Name != "Anonymous" {
		t.Errorf("new user is called %q", got.Name)
	}
	do[UpdateUserResponse](t, "user", UpdateUserRequest{Id: denizens, Name: " Bosch "})
	restartServer(t, path)
	if got := do[UpdateUserResponse](t, "user", UpdateUserRequest{Id: denizens}); got.Name != "Bosch" {
		t.Errorf("name is %q after a restart", got.Name)
	}
	fails(t, "user", UpdateUserRequest{Name: "nobody"}, "missing user id")
	fails(t, "user", UpdateUserRequest{Id: denizens, Name: strings.Repeat("x", 51)}, "too long")
}

func TestPlayAGame(t *testing.T) {
	path := startServer(t)
	do[UpdateUserResponse](t, "user", UpdateUserRequest{Id: denizens, Name: "Bosch"})
	key := newGame(t)

	list := func(id NetId, unstarted bool) int {
		return len(do[ListGamesResponse](t, "list", ListGamesRequest{Id: id, Unstarted: unstarted}).Games)
	}
	if got := list(intruders, true); got != 0 {
		t.Errorf("%d games can be joined before the first turn is done", got)
	}
	takeTurn(t, key, 0)
	if got := list(denizens, true); got != 0 {
		t.Errorf("%d games can be joined by the one who made it", got)
	}
	if got := list(intruders, true); got != 1 {
		t.Errorf("%d games can be joined, want 1", got)
	}

	do[JoinGameResponse](t, "join", JoinGameRequest{Id: intruders, Game_key: key})
	for _, id := range []NetId{denizens, intruders} {
		if got := list(id, false); got != 1 {
			t.Errorf("%d is in %d games, want 1", id, got)
		}
	}
	if got := list(stranger, true) + list(stranger, false); got != 0 {
		t.Errorf("a stranger sees %d games that are full", got)
	}

	takeTurn(t, key, 1)
	restartServer(t, path)
	takeTurn(t, key, 2)

	game := do[StatusResponse](t, "status", StatusRequest{Id: intruders, Game_key: key}).Game
	if len(game.Before) != 3 || len(game.Execs) != 3 || len(game.After) != 3 {
		t.Fatalf("got %d, %d, %d turns, want 3", len(game.Before), len(game.Execs), len(game.After))
	}
	if game.Script != "Lvl01.lua" || string(game.Before[2]) != "b\x02" ||
		string(game.Execs[1]) != "e\x01" || string(game.After[0]) != "a\x00" {
		t.Errorf("the wrong things were stored: %+v", game)
	}
	if game.Name != "Bosch's game" || game.Denizens_name != "Bosch" || game.Intruders_name != "Anonymous" {
		t.Errorf("wrong names: %+v", game)
	}
	if game.Denizens_id != 0 || game.Intruders_id != intruders {
		t.Errorf("ids are %d and %d, want only the user's own", game.Denizens_id, game.Intruders_id)
	}

	game = do[StatusResponse](t, "status", StatusRequest{Id: denizens, Game_key: key, Sizes_only: true}).Game
	if len(game.Before) != 3 || len(game.Execs) != 3 || len(game.Before[0]) != 0 || game.Script != "Lvl01.lua" {
		t.Errorf("wrong sizes: %+v", game)
	}

	do[KillResponse](t, "kill", KillRequest{Id: denizens, Game_key: key})
	fails(t, "status", StatusRequest{Id: denizens, Game_key: key}, "aren't in")
	game = do[StatusResponse](t, "status", StatusRequest{Id: intruders, Game_key: key}).Game
	if game.Winner != intruders {
		t.Errorf("the winner is %d after the Denizens gave up, want %d", game.Winner, intruders)
	}
	do[KillResponse](t, "kill", KillRequest{Id: intruders, Game_key: key})
	fails(t, "status", StatusRequest{Id: intruders, Game_key: key}, "doesn't exist")
}

func TestKill(t *testing.T) {
	startServer(t)
	status := func(key GameKey, id NetId) *Game {
		t.Helper()
		return do[StatusResponse](t, "status", StatusRequest{Id: id, Game_key: key}).Game
	}
	started := func() GameKey {
		key := newGame(t)
		takeTurn(t, key, 0)
		do[JoinGameResponse](t, "join", JoinGameRequest{Id: intruders, Game_key: key})
		return key
	}
	// The Intruders' first turn ends the game, as far as they're concerned.
	ended := func(key GameKey) {
		t.Helper()
		req := UpdateGameRequest{Id: intruders, Game_key: key, Intruders: true}
		begin, end := req, req
		begin.Before = []byte("b")
		end.Execs, end.After, end.Over = []byte("e"), []byte("a"), true
		do[UpdateGameResponse](t, "update", begin)
		do[UpdateGameResponse](t, "update", end)
	}

	t.Run("nobody joined", func(t *testing.T) {
		key := newGame(t)
		do[KillResponse](t, "kill", KillRequest{Id: denizens, Game_key: key})
		fails(t, "status", StatusRequest{Id: denizens, Game_key: key}, "doesn't exist")
	})

	t.Run("giving up", func(t *testing.T) {
		key := started()
		do[KillResponse](t, "kill", KillRequest{Id: intruders, Game_key: key})
		if got := status(key, denizens).Winner; got != denizens {
			t.Errorf("the Denizens see %d as the winner, want their own id", got)
		}
		if got := len(do[ListGamesResponse](t, "list", ListGamesRequest{Id: intruders}).Games); got != 0 {
			t.Errorf("the player who gave up still sees %d games", got)
		}
	})

	t.Run("the other player's id stays hidden", func(t *testing.T) {
		key := started()
		do[KillResponse](t, "kill", KillRequest{Id: intruders, Game_key: key})
		if got := status(key, denizens); got.Intruders_id != 0 || got.Left != 0 {
			t.Errorf("the Denizens can see the Intruders' id: %+v", got)
		}
	})

	t.Run("after it was won", func(t *testing.T) {
		key := started()
		ended(key)
		if !status(key, intruders).Over {
			t.Errorf("the Intruders' turn ended the game, but it isn't over for them")
		}
		if status(key, denizens).Over {
			t.Errorf("the game is over for the Denizens before they saw it end")
		}
		do[KillResponse](t, "kill", KillRequest{Id: intruders, Game_key: key})
		if got := status(key, denizens); got.Winner != 0 {
			t.Errorf("the Intruders left after their turn ended the game, and gave up: %+v", got)
		}
		do[UpdateGameResponse](t, "update", UpdateGameRequest{Id: denizens, Game_key: key, Over: true})
		if got := status(key, denizens); got.Winner != 0 || !got.Over {
			t.Errorf("the game isn't over once both players say so: %+v", got)
		}
		do[KillResponse](t, "kill", KillRequest{Id: denizens, Game_key: key})
		fails(t, "status", StatusRequest{Id: denizens, Game_key: key}, "doesn't exist")
	})

	t.Run("saying it's over doesn't get out of giving up", func(t *testing.T) {
		key := started()
		fails(t, "update", UpdateGameRequest{Id: intruders, Game_key: key, Over: true}, "hasn't ended")
		do[KillResponse](t, "kill", KillRequest{Id: intruders, Game_key: key})
		if got := status(key, denizens).Winner; got != denizens {
			t.Errorf("the Denizens see %d as the winner, want their own id", got)
		}
	})

	t.Run("an end that the other player doesn't see", func(t *testing.T) {
		key := started()
		ended(key)
		do[KillResponse](t, "kill", KillRequest{Id: intruders, Game_key: key})
		takeTurn(t, key, 2)
		if got := status(key, denizens).Winner; got != denizens {
			t.Errorf("the Denizens played on and see %d as the winner, want their own id", got)
		}
	})

	t.Run("the loser sees who won", func(t *testing.T) {
		key := started()
		do[KillResponse](t, "kill", KillRequest{Id: denizens, Game_key: key})
		list := do[ListGamesResponse](t, "list", ListGamesRequest{Id: intruders}).Games
		if len(list) != 1 || list[0].Winner != intruders {
			t.Errorf("the winner's list is %+v", list)
		}
	})
}

func TestSeeds(t *testing.T) {
	startServer(t)
	key := newGame(t)
	seeds := func() []uint64 {
		return do[StatusResponse](t, "status", StatusRequest{Id: denizens, Game_key: key}).Game.Seeds
	}
	// Each turn's dice are known before it starts, the level rolls some then.
	if s := seeds(); len(s) != 1 {
		t.Fatalf("a new game has seeds %v, want one", s)
	}
	first := seeds()[0]
	begin := UpdateGameRequest{Id: denizens, Game_key: key, Before: []byte("b")}
	for range 2 { // starting the turn again gets the same seed
		if got := do[UpdateGameResponse](t, "update", begin).Seed; got != first {
			t.Errorf("starting the turn got seed %d, want %d", got, first)
		}
	}
	takeTurn(t, key, 0)
	s := seeds()
	if len(s) != 2 || s[0] != first || s[1] == first {
		t.Fatalf("after the first turn the seeds are %v, want [%d and another]", s, first)
	}
	do[JoinGameResponse](t, "join", JoinGameRequest{Id: intruders, Game_key: key})
	next := do[UpdateGameResponse](t, "update", UpdateGameRequest{Id: intruders, Game_key: key, Intruders: true, Before: []byte("b")}).Seed
	if next != s[1] {
		t.Errorf("the second turn got seed %d, want %d", next, s[1])
	}
}

func TestJoinFailures(t *testing.T) {
	startServer(t)
	key := newGame(t)
	fails(t, "join", JoinGameRequest{Id: denizens, Game_key: key}, "your own")
	fails(t, "join", JoinGameRequest{Id: intruders, Game_key: "nope"}, "doesn't exist")
	fails(t, "join", JoinGameRequest{Game_key: key}, "missing user id")
	do[JoinGameResponse](t, "join", JoinGameRequest{Id: intruders, Game_key: key})
	do[JoinGameResponse](t, "join", JoinGameRequest{Id: intruders, Game_key: key}) // again is fine
	fails(t, "join", JoinGameRequest{Id: stranger, Game_key: key}, "already joined")
	fails(t, "status", StatusRequest{Id: stranger, Game_key: key}, "aren't in")
	fails(t, "kill", KillRequest{Id: stranger, Game_key: key}, "aren't in")
}

func TestUpdateOutOfTurn(t *testing.T) {
	startServer(t)
	key := newGame(t)
	takeTurn(t, key, 0)
	do[JoinGameResponse](t, "join", JoinGameRequest{Id: intruders, Game_key: key})

	x := []byte("x")
	for _, tc := range []struct {
		name string
		req  UpdateGameRequest
		want string
	}{
		{"stranger", UpdateGameRequest{Id: stranger, Before: x}, "aren't in"},
		{"as the other side", UpdateGameRequest{Id: denizens, Intruders: true, Before: x}, "other player's"},
		{"too early", UpdateGameRequest{Id: denizens, Round: 1, Before: x}, "not time"},
		{"negative", UpdateGameRequest{Id: denizens, Round: -1, Before: x}, "not time"},
		{"ending before starting", UpdateGameRequest{Id: intruders, Intruders: true, Execs: x, After: x}, "hasn't started"},
		{"second script", UpdateGameRequest{Id: denizens, Script: "Lvl02.lua"}, "already has"},
		{"nothing", UpdateGameRequest{Id: denizens}, "nothing to update"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.req.Game_key = key
			fails(t, "update", tc.req, tc.want)
		})
	}

	// Starting over is fine until the other player has started.
	takeTurn(t, key, 0)
	do[UpdateGameResponse](t, "update", UpdateGameRequest{Id: intruders, Game_key: key, Intruders: true, Before: x})
	fails(t, "update", UpdateGameRequest{Id: denizens, Game_key: key, Before: x}, "not time")
}
