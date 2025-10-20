package main

import (
	"html/template"
	"net/http"
	"strconv"
)

type Game struct {
	Board       [][]int
	Player1     string
	Player2     string
	CurrentTurn int
	Difficulty  string
	Winner      int
}

var game Game

func main() {
	http.HandleFunc("/", menuHandler)
	http.HandleFunc("/start", startHandler)
	http.HandleFunc("/drop", dropHandler)
	http.HandleFunc("/reset", resetHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.ListenAndServe(":8080", nil)
}

func menuHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/menu.html"))
	tmpl.Execute(w, nil)
}

func startHandler(w http.ResponseWriter, r *http.Request) {
	player1 := r.FormValue("player1")
	player2 := r.FormValue("player2")
	difficulty := r.FormValue("difficulty")

	var rows, cols int
	switch difficulty {
	case "easy":
		rows, cols = 6, 7
	case "normal":
		rows, cols = 6, 9
	case "hard":
		rows, cols = 7, 8
	default:
		rows, cols = 6, 7
	}

	board := make([][]int, rows)
	for i := range board {
		board[i] = make([]int, cols)
	}

	game = Game{
		Board:       board,
		Player1:     player1,
		Player2:     player2,
		CurrentTurn: 1,
		Difficulty:  difficulty,
		Winner:      0,
	}

	renderGame(w)
}

func dropHandler(w http.ResponseWriter, r *http.Request) {
	if game.Winner != 0 {
		renderGame(w)
		return
	}

	colStr := r.FormValue("col")
	col, _ := strconv.Atoi(colStr)

	for i := len(game.Board) - 1; i >= 0; i-- {
		if game.Board[i][col] == 0 {
			game.Board[i][col] = game.CurrentTurn
			break
		}
	}

	if winner := checkWinner(game.Board); winner != 0 {
		game.Winner = winner
	} else {
		if game.CurrentTurn == 1 {
			game.CurrentTurn = 2
		} else {
			game.CurrentTurn = 1
		}
	}

	renderGame(w)
}

func resetHandler(w http.ResponseWriter, r *http.Request) {
	for i := range game.Board {
		for j := range game.Board[i] {
			game.Board[i][j] = 0
		}
	}
	game.Winner = 0
	game.CurrentTurn = 1
	renderGame(w)
}

func renderGame(w http.ResponseWriter) {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	tmpl.Execute(w, game)
}

func checkWinner(board [][]int) int {
	rows := len(board)
	cols := len(board[0])

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			player := board[r][c]
			if player == 0 {
				continue
			}

			if c+3 < cols &&
				player == board[r][c+1] &&
				player == board[r][c+2] &&
				player == board[r][c+3] {
				return player
			}

			if r+3 < rows &&
				player == board[r+1][c] &&
				player == board[r+2][c] &&
				player == board[r+3][c] {
				return player
			}
			if r+3 < rows && c+3 < cols &&
				player == board[r+1][c+1] &&
				player == board[r+2][c+2] &&
				player == board[r+3][c+3] {
				return player
			}
			if r+3 < rows && c-3 >= 0 &&
				player == board[r+1][c-1] &&
				player == board[r+2][c-2] &&
				player == board[r+3][c-3] {
				return player
			}
		}
	}
	return 0
}
