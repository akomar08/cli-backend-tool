package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

type Board [9]string

var reader = bufio.NewReader(os.Stdin)

func (b *Board) Print() {
	fmt.Println()
	for row := 0; row < 3; row++ {
		fmt.Printf(" %s | %s | %s \n", b[row*3], b[row*3+1], b[row*3+2])
		if row < 2 {
			fmt.Println("---+---+---")
		}
	}
	fmt.Println()
}

func (b *Board) Winner() string {
	lines := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // rows
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // columns
		{0, 4, 8}, {2, 4, 6}, // diagonals
	}
	for _, l := range lines {
		if b[l[0]] != " " && b[l[0]] == b[l[1]] && b[l[1]] == b[l[2]] {
			return b[l[0]]
		}
	}
	return ""
}

func (b *Board) Full() bool {
	for _, c := range b {
		if c == " " {
			return false
		}
	}
	return true
}

func (b *Board) EmptySquares() []int {
	var out []int
	for i, c := range b {
		if c == " " {
			out = append(out, i)
		}
	}
	return out
}

func newBoard() Board {
	var b Board
	for i := range b {
		b[i] = " "
	}
	return b
}

func other(p string) string {
	if p == "X" {
		return "O"
	}
	return "X"
}

// minimax scores a position from the computer's point of view:
// +10 (minus depth) for a computer win, -10 (plus depth) for a loss, 0 for a draw.
func minimax(b *Board, turn, cpu string, depth int) int {
	if w := b.Winner(); w == cpu {
		return 10 - depth
	} else if w != "" {
		return depth - 10
	}
	if b.Full() {
		return 0
	}
	best := -100
	if turn != cpu {
		best = 100
	}
	for _, i := range b.EmptySquares() {
		b[i] = turn
		score := minimax(b, other(turn), cpu, depth+1)
		b[i] = " "
		if turn == cpu && score > best {
			best = score
		}
		if turn != cpu && score < best {
			best = score
		}
	}
	return best
}

func bestMove(b *Board, cpu string) int {
	bestScore, move := -100, -1
	for _, i := range b.EmptySquares() {
		b[i] = cpu
		score := minimax(b, other(cpu), cpu, 1)
		b[i] = " "
		if score > bestScore {
			bestScore, move = score, i
		}
	}
	return move
}

func randomMove(b *Board) int {
	empty := b.EmptySquares()
	return empty[rand.Intn(len(empty))]
}

func prompt(msg string) (string, bool) {
	fmt.Print(msg)
	s, err := reader.ReadString('\n')
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(s), true
}

func askMenu(msg string, valid ...string) (string, bool) {
	for {
		s, ok := prompt(msg)
		if !ok {
			return "", false
		}
		for _, v := range valid {
			if strings.EqualFold(s, v) {
				return strings.ToLower(s), true
			}
		}
		fmt.Println("Please choose one of:", strings.Join(valid, ", "))
	}
}

func humanMove(b *Board, player string) (int, bool) {
	for {
		s, ok := prompt(fmt.Sprintf("Player %s, your move (1-9): ", player))
		if !ok {
			return 0, false
		}
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 9 {
			fmt.Println("Invalid input. Enter a number from 1 to 9.")
			continue
		}
		if b[n-1] != " " {
			fmt.Println("That square is taken. Try again.")
			continue
		}
		return n - 1, true
	}
}

func main() {
	fmt.Println("Tic-Tac-Toe!")
	for {
		mode, ok := askMenu("Mode: (1) Two players, (2) Play the computer: ", "1", "2")
		if !ok {
			break
		}

		singlePlayer := mode == "2"
		human, cpu := "X", ""
		hard := true
		if singlePlayer {
			cpu = "O"
			side, ok := askMenu("Play as X (goes first) or O? ", "x", "o")
			if !ok {
				break
			}
			human = strings.ToUpper(side)
			cpu = other(human)

			diff, ok := askMenu("Difficulty: (e)asy or (h)ard? ", "e", "h")
			if !ok {
				break
			}
			hard = diff == "h"
		}

		fmt.Println("\nEnter a number 1-9 to place your mark:")
		fmt.Println(" 1 | 2 | 3 \n---+---+---\n 4 | 5 | 6 \n---+---+---\n 7 | 8 | 9 ")

		board := newBoard()
		player := "X"
		for {
			board.Print()

			var move int
			if singlePlayer && player == cpu {
				if hard {
					move = bestMove(&board, cpu)
				} else {
					move = randomMove(&board)
				}
				fmt.Printf("Computer (%s) plays %d.\n", cpu, move+1)
			} else {
				m, ok := humanMove(&board, player)
				if !ok {
					fmt.Println("\nGoodbye!")
					return
				}
				move = m
			}
			board[move] = player

			if w := board.Winner(); w != "" {
				board.Print()
				if singlePlayer && w == cpu {
					fmt.Println("The computer wins!")
				} else if singlePlayer {
					fmt.Println("You win!")
				} else {
					fmt.Printf("Player %s wins!\n", w)
				}
				break
			}
			if board.Full() {
				board.Print()
				fmt.Println("It's a draw!")
				break
			}
			player = other(player)
		}

		ans, ok := prompt("Play again? (y/n): ")
		if !ok || strings.ToLower(ans) != "y" {
			break
		}
		fmt.Println()
	}
	fmt.Println("Thanks for playing!")
}