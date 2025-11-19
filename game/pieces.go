package game

import "fmt"

// Color represents the color of a chess piece
type Color int

const (
	White Color = iota
	Black
)

func (c Color) String() string {
	if c == White {
		return "White"
	}
	return "Black"
}

// PieceType represents the type of a chess piece
type PieceType int

const (
	Pawn PieceType = iota
	Rook
	Knight
	Bishop
	Queen
	King
)

func (p PieceType) String() string {
	switch p {
	case Pawn:
		return "Pawn"
	case Rook:
		return "Rook"
	case Knight:
		return "Knight"
	case Bishop:
		return "Bishop"
	case Queen:
		return "Queen"
	case King:
		return "King"
	default:
		return "Unknown"
	}
}

// Piece represents a chess piece on the board
type Piece struct {
	Type  PieceType
	Color Color
}

func (p Piece) String() string {
	return fmt.Sprintf("%s %s", p.Color, p.Type)
}

// Symbol returns a single character representation of the piece
// Uppercase for White, Lowercase for Black
func (p Piece) Symbol() string {
	switch p.Type {
	case Pawn:
		if p.Color == White {
			return "P"
		}
		return "p"
	case Rook:
		if p.Color == White {
			return "R"
		}
		return "r"
	case Knight:
		if p.Color == White {
			return "N"
		}
		return "n"
	case Bishop:
		if p.Color == White {
			return "B"
		}
		return "b"
	case Queen:
		if p.Color == White {
			return "Q"
		}
		return "q"
	case King:
		if p.Color == White {
			return "K"
		}
		return "k"
	}
	return "?"
}
