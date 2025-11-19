package game

import (
	"testing"
)

func TestPawnMoves(t *testing.T) {
	b := NewBoard()

	// Test White Pawn opening move (e2 -> e4)
	from := Position{Row: 6, Col: 4} // e2
	to := Position{Row: 4, Col: 4}   // e4
	if err := b.Move(from, to, White); err != nil {
		t.Errorf("Expected valid move e2->e4, got error: %v", err)
	}

	// Test Black Pawn response (e7 -> e5)
	from = Position{Row: 1, Col: 4} // e7
	to = Position{Row: 3, Col: 4}   // e5
	if err := b.Move(from, to, Black); err != nil {
		t.Errorf("Expected valid move e7->e5, got error: %v", err)
	}
}

func TestKnightMoves(t *testing.T) {
	b := NewBoard()

	// White Knight b1 -> c3
	from := Position{Row: 7, Col: 1} // b1
	to := Position{Row: 5, Col: 2}   // c3
	if err := b.Move(from, to, White); err != nil {
		t.Errorf("Expected valid move b1->c3, got error: %v", err)
	}
}

func TestInvalidMoves(t *testing.T) {
	b := NewBoard()

	// Try moving empty square
	from := Position{Row: 4, Col: 4}
	to := Position{Row: 3, Col: 4}
	if err := b.Move(from, to, White); err == nil {
		t.Error("Expected error moving empty square, got nil")
	}

	// Try moving opponent's piece
	from = Position{Row: 1, Col: 0} // Black pawn at a7
	to = Position{Row: 2, Col: 0}
	if err := b.Move(from, to, White); err == nil {
		t.Error("Expected error moving opponent's piece, got nil")
	}
}
