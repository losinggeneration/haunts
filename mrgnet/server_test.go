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
	do[UpdateGameResponse](t, "update", UpdateGameRequest{Id: denizens, Game_key: key, Script: []byte("script")})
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
	if string(game.Script) != "script" || string(game.Before[2]) != "b\x02" ||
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
	if len(game.Before) != 3 || len(game.Execs) != 3 || len(game.Before[0]) != 0 || game.Script != nil {
		t.Errorf("wrong sizes: %+v", game)
	}

	do[KillResponse](t, "kill", KillRequest{Id: intruders, Game_key: key})
	fails(t, "status", StatusRequest{Id: denizens, Game_key: key}, "doesn't exist")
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
		{"second script", UpdateGameRequest{Id: denizens, Script: x}, "already has"},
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
