package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
)

type game struct {
	ID    int
	State string
}

type symbol int

const (
	Cross symbol = iota
	Circle
	Triangle
	Square
	Hexagon
	Pentagram
)

// Where all current games are stored (there's a limit of 255, can increase if u want)
var games []game = make([]game, 0, 255)

// var log *slog.Logger = slog.New(slog.NewTextHandler(os.Stdout, nil)) don't think it will be needed for now

const port int = 6969

// TODO: Implement Logging system and use that instead of panics (cuz its terrible rn)

func getState(w http.ResponseWriter, req *http.Request) {
	gameExists := false
	reqID, err := strconv.Atoi(req.Header.Get("X-Game-ID"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // will throw a bad request every time the id can't be converted into an integer
		LogError("Game ID is not an integer!")
	}
	for _, game := range games {
		if game.ID == reqID {
			gameExists = true

			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, game.State)

			LogInfo("State of game " + strconv.Itoa(game.ID) + " sent to " + req.RemoteAddr)

			break
		}
	}

	if !gameExists {
		w.WriteHeader(http.StatusNotFound)
		LogAlert("Client tried to get an unexistent game!")
	}
}

func sendState(w http.ResponseWriter, req *http.Request) {
	gameExists := false
	reqID, err := strconv.Atoi(req.Header.Get("X-Game-ID"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // will throw a bad request every time the id can't be converted into an integer
		LogError("Game ID is not an integer!")
	}

	for _, game := range games {
		if game.ID == reqID {
			gameExists = true

			w.WriteHeader(http.StatusOK)
			game.State = req.Body.Close().Error()

			LogInfo("Received state of game " + strconv.Itoa(game.ID) + " by " + req.RemoteAddr)
		}
	}

	if !gameExists {
		w.WriteHeader(http.StatusNotFound)
		LogAlert("Tried to send state to an unexistest game")
	}
}

// TODO: have the client send the state when creating the game
func newGame(w http.ResponseWriter, req *http.Request) {
	gameExists := false
	IDHeader := req.Header.Get("X-Game-ID")
	reqID, err := strconv.Atoi(IDHeader)
	if err != nil && IDHeader != "" {
		w.WriteHeader(http.StatusBadRequest)
		panic("Tried to create an invalid game")
	}
	for _, game := range games {
		if game.ID == reqID {
			gameExists = true
			w.WriteHeader(http.StatusConflict)
			break
		}
	}

	if !gameExists && IDHeader == "" {
		var newGame game
		newGame.ID = rand.Int()
		newGame.State = ""

		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "%d", newGame.ID)
		LogInfo("New game " + strconv.Itoa(newGame.ID) + " created by " + req.RemoteAddr)
		games = append(games, newGame)
	} else if !gameExists { // this condition should only be reached if the header is a valid integer, otherwise it would have panicked earlier
		var newGame game
		newGame.ID = reqID
		newGame.State = ""
	}
}

func main() {
	var test game
	test.ID = 1
	test.State = "Test state 1"
	games = append(games, test)
	test.ID = 2
	_ = append(games, test)
	http.HandleFunc("/getstate", getState)
	http.HandleFunc("/sendstate", sendState)
	http.HandleFunc("/newgame", newGame)

	fmt.Printf("Starting server on port %d\n", port)
	http.ListenAndServe(":6969", nil)
}
