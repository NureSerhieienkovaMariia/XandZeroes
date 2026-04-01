package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

func main() {
	game := NewGame()

	http.HandleFunc("/move", game.moveHandler)
	http.HandleFunc("/status", game.statusHandler)

	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

const BoardSize = 100
const WinLength = 5

type Move struct {
	Player string `json:"player"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
}

type Game struct {
	mu          sync.RWMutex
	board       [BoardSize][BoardSize]string
	currentTurn string
	winner      string
	pendingX    []Move
	pendingO    []Move
	moveQueue   chan Move
}

func NewGame() *Game {
	g := &Game{
		currentTurn: "X",
		pendingX:    make([]Move, 0),
		pendingO:    make([]Move, 0),
		moveQueue:   make(chan Move, 50),
	}
	go g.gameLoop()
	return g
}

func (g *Game) checkWin(player string, x, y int) bool {
	directions := [][]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}}

	for _, d := range directions {
		count := 1
		nx, ny := x+d[0], y+d[1]
		for nx >= 0 && nx < BoardSize && ny >= 0 && ny < BoardSize && g.board[nx][ny] == player {
			count++
			nx += d[0]
			ny += d[1]
		}
		nx, ny = x-d[0], y-d[1]
		for nx >= 0 && nx < BoardSize && ny >= 0 && ny < BoardSize && g.board[nx][ny] == player {
			count++
			nx -= d[0]
			ny -= d[1]
		}

		if count >= WinLength {
			return true
		}
	}
	return false
}

func (g *Game) processMoveApply(m Move) {
	if g.winner != "" || g.board[m.X][m.Y] != "" {
		return
	}

	g.board[m.X][m.Y] = m.Player
	if g.checkWin(m.Player, m.X, m.Y) {
		g.winner = m.Player
	}

	if g.currentTurn == "X" {
		g.currentTurn = "O"
	} else {
		g.currentTurn = "X"
	}
}

func (g *Game) gameLoop() {
	for m := range g.moveQueue {
		g.mu.Lock()

		if g.winner != "" {
			g.mu.Unlock()
			continue
		}

		if m.Player != g.currentTurn {
			if m.Player == "X" {
				g.pendingX = append(g.pendingX, m)
			} else {
				g.pendingO = append(g.pendingO, m)
			}
		} else {
			g.processMoveApply(m)

			for g.winner == "" {
				appliedPending := false
				if g.currentTurn == "X" && len(g.pendingX) > 0 {
					pm := g.pendingX[0]
					g.pendingX = g.pendingX[1:]
					g.processMoveApply(pm)
					appliedPending = true
				} else if g.currentTurn == "O" && len(g.pendingO) > 0 {
					pm := g.pendingO[0]
					g.pendingO = g.pendingO[1:]
					g.processMoveApply(pm)
					appliedPending = true
				}

				if !appliedPending {
					break
				}
			}
		}
		g.mu.Unlock()
	}
}

func (g *Game) moveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var m Move
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if m.Player != "X" && m.Player != "O" {
		http.Error(w, "Player must be X or O", http.StatusBadRequest)
		return
	}
	if m.X < 0 || m.X >= BoardSize || m.Y < 0 || m.Y >= BoardSize {
		http.Error(w, "Coordinates out of bounds", http.StatusBadRequest)
		return
	}

	select {
	case g.moveQueue <- m:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Move added to queue"})
	default:
		http.Error(w, "Queue is full (max 50 requests)", http.StatusServiceUnavailable)
	}
}

func (g *Game) statusHandler(w http.ResponseWriter, r *http.Request) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	winner := ""
	if g.winner != "" {
		winner = g.winner
	} else {
		winner = "no winner yet"
	}

	status := map[string]interface{}{
		"turn":       g.currentTurn,
		"winner":     winner,
		"queue_size": len(g.moveQueue),
		"pending_X":  len(g.pendingX),
		"pending_O":  len(g.pendingO),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
