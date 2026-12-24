// Package mrgnet is the client and the server for online games.
package mrgnet

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

type (
	NetId   int64
	GameKey string
)

// Host is the url of the server that DoAction talks to.
var Host = "http://localhost:8080"

// maxMessage limits how much is read of a request or a response, it's well above
// what a long game needs.
const maxMessage = 256 << 20

// ErrNoConnection is in the errors from DoAction that aren't the server's answer.
var ErrNoConnection = errors.New("couldn't connect to the server")

// The user is waiting for most of these, so don't wait forever.
var client = http.Client{Timeout: 10 * time.Second}

// DoAction sends input to the server and stores what it returns in output,
// which has to be a pointer.
func DoAction(name string, input, output any) error {
	var buf bytes.Buffer
	if err := encode(&buf, input); err != nil {
		return err
	}
	resp, err := client.Post(strings.TrimSuffix(Host, "/")+"/"+name, "application/octet-stream", &buf)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoConnection, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		if resp.StatusCode == http.StatusForbidden { // this is from our server
			return errors.New(string(bytes.TrimSpace(msg)))
		}
		return fmt.Errorf("%w: %s: %s", ErrNoConnection, resp.Status, bytes.TrimSpace(msg))
	}
	if err := decode(resp.Body, output); err != nil {
		return fmt.Errorf("%w: %w", ErrNoConnection, err)
	}
	return nil
}

// Messages are gzipped gobs.
func encode(w io.Writer, val any) error {
	gz := gzip.NewWriter(w)
	if err := gob.NewEncoder(gz).Encode(val); err != nil {
		return err
	}
	return gz.Close()
}

func decode(r io.Reader, val any) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	return gob.NewDecoder(io.LimitReader(gz, maxMessage)).Decode(val)
}

// Creates a random id that will be unique among all other engines with high
// probability.
func RandomId() NetId {
	b := big.NewInt(1 << 62)
	v, err := rand.Int(rand.Reader, b)
	if err != nil {
		// uh-oh
		panic(err)
	}
	return NetId(v.Int64())
}

type User struct {
	Id   NetId
	Name string
}

type (
	UpdateUserRequest  User
	UpdateUserResponse User
)

type NewGameRequest struct {
	Id NetId
}

type NewGameResponse struct {
	Name     string
	Game_key GameKey
}

type ListGamesRequest struct {
	Id        NetId
	Unstarted bool
}

type ListGamesResponse struct {
	Games     []Game
	Game_keys []GameKey
}

// Updates an active game by appending a Playback, or updating the last
// playback, with either new State or new Execs. Turns are numbered by Round and
// Intruders, the Denizens always go first.
type UpdateGameRequest struct {
	Id        NetId
	Game_key  GameKey
	Round     int
	Intruders bool

	// Set either Before at the start of a turn, Execs and After at the end of one,
	// or Script when creating the game. Script is only the name of the level's
	// script in data/scripts, each player runs their own copy of it.
	//
	// Over with Execs says that this turn ended the game. Over on its own says that
	// the other player's last turn ended it here too, once that was replayed. The
	// game is only over when both players say so.
	Before []byte
	Execs  []byte
	After  []byte
	Script string
	Over   bool
}

type UpdateGameResponse struct {
	// The seed for the dice of the turn that Before started.
	Seed uint64
}

type JoinGameRequest struct {
	Id       NetId
	Game_key GameKey
}

type JoinGameResponse struct{}

type StatusRequest struct {
	Id         NetId
	Game_key   GameKey
	Sizes_only bool
}

type StatusResponse struct {
	Game *Game
}

// Kills a game. If both players are in it and it isn't over then whoever kills it
// gives up, and the other player wins.
type KillRequest struct {
	Id       NetId
	Game_key GameKey
}

type KillResponse struct{}

type Game struct {
	Name string

	Created time.Time

	// Users only get to see their own id, the other one is 0. Knowing an id is all
	// it takes to play as that user.
	Denizens_name  string
	Denizens_id    NetId
	Intruders_name string
	Intruders_id   NetId

	// One for each turn. These are empty, but still the right number of them, if
	// only the sizes were asked for.
	Before [][]byte
	Execs  [][]byte
	After  [][]byte
	Script string

	// The seed for the dice of each turn. The server picks it when the turn
	// before it ends, so that the player can't choose their own luck, not even
	// how the level's rules roll when their turn starts.
	Seeds []uint64

	// Over is set when the game was won by playing it. Who won is in the last turn.
	Over bool

	// The player whose last turn ended the game, until the other one agrees. Users
	// never see it, the player it is sees Over instead.
	Ended_by NetId

	// If a player gave up then this is the other one, who won. Users only see their
	// own id here, it's -1 if the other player won.
	Winner NetId

	// The player who killed the game after it was over, or after their turn ended
	// it, and doesn't see it anymore. It's gone once both have.
	Left NetId
}

// Done says whether the game can't be played anymore.
func (g *Game) Done() bool {
	return g.Over || g.Winner != 0
}
