package mrgnet

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/gob"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// A Server keeps track of the users and the games that they are playing. It's an
// http.Handler for the requests that DoAction makes.
type Server struct {
	mux  http.ServeMux
	path string

	mu   sync.Mutex
	data serverData
}

type serverData struct {
	Users map[NetId]string
	Games map[GameKey]*Game
}

// NewServer returns a server that keeps its data in the file at path, which gets
// created when there is something to save.
func NewServer(path string) (*Server, error) {
	s := &Server{path: path}
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		err = gob.NewDecoder(f).Decode(&s.data)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if s.data.Users == nil {
		s.data.Users = make(map[NetId]string)
	}
	if s.data.Games == nil {
		s.data.Games = make(map[GameKey]*Game)
	}
	handle(s, "user", s.user)
	handle(s, "new", s.newGame)
	handle(s, "list", s.list)
	handle(s, "join", s.join)
	handle(s, "status", s.status)
	handle(s, "update", s.update)
	handle(s, "kill", s.kill)
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// handle makes f respond to the action called name. Only one f runs at a time,
// and any error that it returns is shown to the user.
func handle[Req, Resp any](s *Server, name string, f func(Req) (Resp, error)) {
	s.mux.HandleFunc("POST /"+name, func(w http.ResponseWriter, r *http.Request) {
		var req Req
		if err := decode(http.MaxBytesReader(w, r.Body, maxMessage), &req); err != nil {
			http.Error(w, "malformed request", http.StatusBadRequest)
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		resp, err := f(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		if err := encode(w, resp); err != nil {
			log.Printf("Unable to respond to %s: %v", name, err)
		}
	})
}

// save writes everything to disk. It replaces the file in one go so that a crash
// can't leave half of one behind.
//
// ponytail: this rewrites all of the games for every change, use a file per game
// if there are ever enough of them for that to be slow.
func (s *Server) save() error {
	err := func() error {
		f, err := os.Create(s.path + ".tmp")
		if err != nil {
			return err
		}
		defer f.Close()
		if err := gob.NewEncoder(f).Encode(s.data); err != nil {
			return err
		}
		return f.Close()
	}()
	if err == nil {
		err = os.Rename(s.path+".tmp", s.path)
	}
	if err != nil {
		log.Printf("Unable to save: %v", err)
		return errors.New("the server was unable to save")
	}
	return nil
}

func (s *Server) name(id NetId) string {
	if name := s.data.Users[id]; name != "" {
		return name
	}
	return "Anonymous"
}

// user changes the user's name, unless the new one is empty, and returns it.
func (s *Server) user(req UpdateUserRequest) (UpdateUserResponse, error) {
	if req.Id == 0 {
		return UpdateUserResponse{}, errors.New("missing user id")
	}
	if name := strings.TrimSpace(req.Name); name != "" {
		if len(name) > 50 {
			return UpdateUserResponse{}, errors.New("that name is too long")
		}
		s.data.Users[req.Id] = name
		if err := s.save(); err != nil {
			return UpdateUserResponse{}, err
		}
	}
	return UpdateUserResponse{Id: req.Id, Name: s.name(req.Id)}, nil
}

func (s *Server) newGame(req NewGameRequest) (NewGameResponse, error) {
	if req.Id == 0 {
		return NewGameResponse{}, errors.New("missing user id")
	}
	key := GameKey(rand.Text())
	game := &Game{
		Name:        s.name(req.Id) + "'s game",
		Created:     time.Now(),
		Denizens_id: req.Id,
	}
	addSeeds(game, 1)
	s.data.Games[key] = game
	return NewGameResponse{Name: game.Name, Game_key: key}, s.save()
}

// list returns the games that a user is in, or the ones they could join.
func (s *Server) list(req ListGamesRequest) (ListGamesResponse, error) {
	var resp ListGamesResponse
	for key, game := range s.data.Games {
		if req.Unstarted {
			// There is nothing to play until the first turn is done.
			if game.Intruders_id == 0 && game.Denizens_id != req.Id && len(game.Execs) > 0 {
				resp.Game_keys = append(resp.Game_keys, key)
			}
		} else if game.has(req.Id) {
			resp.Game_keys = append(resp.Game_keys, key)
		}
	}
	// Newest first.
	slices.SortFunc(resp.Game_keys, func(a, b GameKey) int {
		return s.data.Games[b].Created.Compare(s.data.Games[a].Created)
	})
	for _, key := range resp.Game_keys {
		resp.Games = append(resp.Games, *s.view(s.data.Games[key], req.Id, true))
	}
	return resp, nil
}

func (s *Server) join(req JoinGameRequest) (JoinGameResponse, error) {
	game := s.data.Games[req.Game_key]
	switch {
	case req.Id == 0:
		return JoinGameResponse{}, errors.New("missing user id")
	case game == nil:
		return JoinGameResponse{}, errNoGame
	case game.Denizens_id == req.Id:
		return JoinGameResponse{}, errors.New("this is your own game")
	case game.Intruders_id != 0 && game.Intruders_id != req.Id:
		return JoinGameResponse{}, errors.New("somebody else already joined this game")
	}
	game.Intruders_id = req.Id
	return JoinGameResponse{}, s.save()
}

func (s *Server) status(req StatusRequest) (StatusResponse, error) {
	game, err := s.game(req.Game_key, req.Id)
	if err != nil {
		return StatusResponse{}, err
	}
	return StatusResponse{Game: s.view(game, req.Id, req.Sizes_only)}, nil
}

func (s *Server) update(req UpdateGameRequest) (UpdateGameResponse, error) {
	game, err := s.game(req.Game_key, req.Id)
	if err != nil {
		return UpdateGameResponse{}, err
	}

	if req.Script != "" {
		if game.Script != "" || game.Denizens_id != req.Id {
			return UpdateGameResponse{}, errors.New("this game already has a script")
		}
		game.Script = req.Script
		return UpdateGameResponse{}, s.save()
	}

	if req.Over && req.Execs == nil {
		switch {
		case game.Winner != 0 || game.Ended_by == req.Id:
			// There's nothing to agree to.
		case game.Ended_by == 0:
			return UpdateGameResponse{}, errors.New("the other player's game hasn't ended")
		default:
			game.Over = true
		}
		return UpdateGameResponse{}, s.save()
	}

	if req.Intruders != (game.Intruders_id == req.Id) {
		return UpdateGameResponse{}, errors.New("that's the other player's turn")
	}
	turn := 2 * req.Round
	if req.Intruders {
		turn++
	}
	// A turn can be sent again, since a player might leave and come back in the
	// middle of it, but only until the other one has started theirs.
	if turn < 0 || turn < len(game.Before)-1 || turn > len(game.Execs) {
		return UpdateGameResponse{}, errors.New("it's not time for that turn")
	}
	switch {
	case req.Before != nil:
		game.Before = append(game.Before[:turn], req.Before)
		if game.Ended_by != 0 && game.Ended_by != req.Id && !game.Over {
			// The other player said that their turn ended the game, and it didn't.
			if game.Left == game.Ended_by {
				game.Winner = req.Id
			}
			game.Ended_by = 0
		}
		// Starting a turn again gets the same dice. Games from before the seeds
		// were picked ahead get theirs now.
		addSeeds(game, turn+1)
		return UpdateGameResponse{Seed: game.Seeds[turn]}, s.save()
	case req.Execs != nil && req.After != nil:
		if turn >= len(game.Before) {
			return UpdateGameResponse{}, errors.New("that turn hasn't started")
		}
		game.Execs = append(game.Execs[:turn], req.Execs)
		game.After = append(game.After[:turn], req.After)
		addSeeds(game, turn+2) // the next turn's dice are known before it starts
		if req.Over {
			game.Ended_by = req.Id
		}
	default:
		return UpdateGameResponse{}, errors.New("there is nothing to update")
	}
	return UpdateGameResponse{}, s.save()
}

// addSeeds picks the seeds of the game's turns until it has n.
func addSeeds(game *Game, n int) {
	for len(game.Seeds) < n {
		var b [8]byte
		rand.Read(b[:])
		game.Seeds = append(game.Seeds, binary.LittleEndian.Uint64(b[:]))
	}
}

func (s *Server) kill(req KillRequest) (KillResponse, error) {
	game, err := s.game(req.Game_key, req.Id)
	if err != nil {
		return KillResponse{}, err
	}
	switch {
	case game.Intruders_id == 0 || game.Left != 0:
		delete(s.data.Games, req.Game_key)
	case game.Done() || game.Ended_by == req.Id:
		// If the other player doesn't agree that it's over then starting their next
		// turn makes this giving up after all.
		game.Left = req.Id
	default:
		// Giving up. The other player has to find out, so it isn't gone yet.
		game.Left = req.Id
		game.Winner = game.Denizens_id
		if req.Id == game.Denizens_id {
			game.Winner = game.Intruders_id
		}
	}
	return KillResponse{}, s.save()
}

var errNoGame = errors.New("this game doesn't exist anymore")

// game returns a game that the user is in.
func (s *Server) game(key GameKey, id NetId) (*Game, error) {
	game := s.data.Games[key]
	if game == nil {
		return nil, errNoGame
	}
	if !game.has(id) {
		return nil, errors.New("you aren't in this game")
	}
	return game, nil
}

func (g *Game) has(id NetId) bool {
	return id != 0 && id != g.Left && (g.Denizens_id == id || g.Intruders_id == id)
}

// view returns a copy of game that is fit to be sent to the user.
func (s *Server) view(game *Game, id NetId, sizes_only bool) *Game {
	v := *game
	v.Denizens_name = s.name(game.Denizens_id)
	if game.Intruders_id != 0 {
		v.Intruders_name = s.name(game.Intruders_id)
	}
	if game.Denizens_id != id {
		v.Denizens_id = 0
	}
	if game.Intruders_id != id {
		v.Intruders_id = 0
	}
	if game.Winner != 0 && game.Winner != id {
		v.Winner = -1
	}
	v.Left = 0
	v.Over = game.Over || game.Ended_by == id
	v.Ended_by = 0
	if sizes_only {
		v.Before = make([][]byte, len(game.Before))
		v.Execs = make([][]byte, len(game.Execs))
		v.After = make([][]byte, len(game.After))
	}
	return &v
}
