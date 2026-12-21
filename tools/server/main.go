// Command server runs the server for online games.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/MobRulesGames/haunts/mrgnet"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on, use :8080 to let others connect")
	path := flag.String("data", "games.gob", "file to keep the games in")
	flag.Parse()
	handler, err := mrgnet.NewServer(*path)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Listening on %s", *addr)
	server := http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
