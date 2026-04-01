package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	moves := []Move{
		{"X", 0, 0},
		{"X", 1, 1},
		{"X", 2, 0},
		{"X", 2, 2},
		{"O", 2, 1},
		{"X", 3, 3},
		{"X", 4, 4},
		{"O", 1, 0},
		{"O", 0, 2},
		{"O", 2, 3},
		{"O", 3, 2},
	}

	fmt.Println("Відправка невпорядкованих ходів на сервер")
	for _, m := range moves {
		sendMove(m)
	}

	fmt.Println("Запит стану гри:")
	resp, err := http.Get("http://localhost:8080/status")
	if err == nil {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))
	}
}

type Move struct {
	Player string `json:"player"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
}

func sendMove(m Move) {
	jsonData, _ := json.Marshal(m)
	resp, err := http.Post("http://localhost:8080/move",
		"application/json",
		bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error sending %s: %v\n", m.Player, err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Sent %s (%d,%d) -> Status: %d, Response: %s", m.Player, m.X, m.Y, resp.StatusCode, string(body))
}
