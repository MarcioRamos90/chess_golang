package game

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// GameState represents the state of the game
type GameState int

const (
	Playing GameState = iota
	Checkmate
	Stalemate
)

func (s GameState) String() string {
	switch s {
	case Playing:
		return "Playing"
	case Checkmate:
		return "Checkmate"
	case Stalemate:
		return "Stalemate"
	default:
		return "Unknown"
	}
}

// Game represents the state of the chess game
type Game struct {
	Board  *Board
	Turn   Color
	State  GameState
	Winner *Color // nil if no winner yet
}

// NewGame creates a new game instance
func NewGame() *Game {
	return &Game{
		Board: NewBoard(),
		Turn:  White,
		State: Playing,
	}
}

// Start begins the game loop
func (g *Game) Start() {
	reader := bufio.NewReader(os.Stdin)

	for {
		g.Board.Print()
		if g.State == Checkmate {
			fmt.Printf("Checkmate! %s wins.\n", g.Winner)
			break
		} else if g.State == Stalemate {
			fmt.Println("Stalemate!")
			break
		}

		fmt.Printf("%s's turn. Enter move (e.g., e2 e4) or 'quit': ", g.Turn)

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "quit" {
			fmt.Println("Game over.")
			break
		}

		// Parse move
		from, to, err := parseMove(input)
		if err != nil {
			fmt.Printf("Invalid move format: %v\n", err)
			continue
		}

		// Attempt move
		if err := g.Board.Move(from, to, g.Turn); err != nil {
			fmt.Printf("Invalid move: %v\n", err)
			continue
		}

		g.SwitchTurn()
	}
}

// parseMove converts "e2 e4" into coordinates
func parseMove(input string) (from, to Position, err error) {
	parts := strings.Split(input, " ")
	if len(parts) != 2 {
		return Position{}, Position{}, fmt.Errorf("expected 2 positions (e.g. 'e2 e4')")
	}

	from, err = parsePosition(parts[0])
	if err != nil {
		return Position{}, Position{}, err
	}

	to, err = parsePosition(parts[1])
	if err != nil {
		return Position{}, Position{}, err
	}

	return from, to, nil
}

func parsePosition(s string) (Position, error) {
	if len(s) != 2 {
		return Position{}, fmt.Errorf("invalid position length")
	}
	col := int(s[0] - 'a')
	row := 8 - int(s[1]-'0')

	if col < 0 || col > 7 || row < 0 || row > 7 {
		return Position{}, fmt.Errorf("position out of bounds")
	}

	return Position{Row: row, Col: col}, nil
}

func (g *Game) SwitchTurn() {
	if g.Turn == White {
		g.Turn = Black
	} else {
		g.Turn = White
	}

	// Check for Checkmate / Stalemate
	if !g.Board.HasLegalMoves(g.Turn) {
		if g.Board.IsKingInCheck(g.Turn) {
			g.State = Checkmate
			// Winner is the previous player (who just moved)
			winner := White
			if g.Turn == White {
				winner = Black
			}
			g.Winner = &winner
		} else {
			g.State = Stalemate
		}
	}
}
