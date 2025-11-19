package game

import "fmt"

// Board represents the 8x8 chess board
type Board struct {
	Squares [8][8]*Piece
}

// NewBoard initializes a new chess board with pieces in starting positions
func NewBoard() *Board {
	b := &Board{}
	b.reset()
	return b
}

func (b *Board) reset() {
	// Initialize pawns
	for i := 0; i < 8; i++ {
		b.Squares[1][i] = &Piece{Type: Pawn, Color: Black}
		b.Squares[6][i] = &Piece{Type: Pawn, Color: White}
	}

	// Initialize other pieces
	pieces := []PieceType{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook}
	for i, pType := range pieces {
		b.Squares[0][i] = &Piece{Type: pType, Color: Black}
		b.Squares[7][i] = &Piece{Type: pType, Color: White}
	}
}

// Print displays the board in the console
func (b *Board) Print() {
	fmt.Println("  a b c d e f g h")
	for r := 0; r < 8; r++ {
		fmt.Printf("%d ", 8-r)
		for c := 0; c < 8; c++ {
			p := b.Squares[r][c]
			if p == nil {
				if (r+c)%2 == 0 {
					fmt.Print(". ") // Light square
				} else {
					fmt.Print("# ") // Dark square
				}
			} else {
				fmt.Printf("%s ", p.Symbol())
			}
		}
		fmt.Printf("%d\n", 8-r)
	}
	fmt.Println("  a b c d e f g h")
}

// Move attempts to move a piece from one position to another
func (b *Board) Move(from, to Position, turn Color) error {
	piece := b.Squares[from.Row][from.Col]
	if piece == nil {
		return fmt.Errorf("no piece at %s", from)
	}

	if piece.Color != turn {
		return fmt.Errorf("it's %s's turn", turn)
	}

	// Basic validation: cannot capture own piece
	target := b.Squares[to.Row][to.Col]
	if target != nil && target.Color == piece.Color {
		return fmt.Errorf("cannot capture own piece")
	}

	// Check if the move is valid for the piece type
	if !b.isValidPieceMove(piece, from, to, target != nil) {
		return fmt.Errorf("invalid move for %s", piece.Type)
	}

	// Simulate move to check for self-check
	// Save state
	originalTarget := b.Squares[to.Row][to.Col]
	b.Squares[to.Row][to.Col] = piece
	b.Squares[from.Row][from.Col] = nil

	// Check if King is in check
	if b.IsKingInCheck(turn) {
		// Undo move
		b.Squares[from.Row][from.Col] = piece
		b.Squares[to.Row][to.Col] = originalTarget
		return fmt.Errorf("move leaves king in check")
	}

	// Move is valid, keep it (no undo)
	return nil
}

// IsKingInCheck checks if the king of the given color is under attack
func (b *Board) IsKingInCheck(color Color) bool {
	// Find King
	var kingPos Position
	found := false
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			p := b.Squares[r][c]
			if p != nil && p.Type == King && p.Color == color {
				kingPos = Position{Row: r, Col: c}
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	if !found {
		return false // Should not happen in valid game
	}

	opponent := White
	if color == White {
		opponent = Black
	}

	return b.IsSquareAttacked(kingPos, opponent)
}

// IsSquareAttacked checks if a square is attacked by any piece of the given color
func (b *Board) IsSquareAttacked(pos Position, byColor Color) bool {
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			p := b.Squares[r][c]
			if p != nil && p.Color == byColor {
				from := Position{Row: r, Col: c}
				// Check if this piece can move to 'pos' (capture logic)
				if b.isValidPieceMove(p, from, pos, true) {
					return true
				}
			}
		}
	}
	return false
}

// HasLegalMoves checks if the player has any valid moves
func (b *Board) HasLegalMoves(color Color) bool {
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			p := b.Squares[r][c]
			if p != nil && p.Color == color {
				from := Position{Row: r, Col: c}
				// Try all possible moves for this piece
				// Optimization: Just find ONE valid move
				for tr := 0; tr < 8; tr++ {
					for tc := 0; tc < 8; tc++ {
						to := Position{Row: tr, Col: tc}
						// Check basic validity first to avoid expensive simulation
						target := b.Squares[tr][tc]
						if target != nil && target.Color == color {
							continue
						}
						if b.isValidPieceMove(p, from, to, target != nil) {
							// Simulate
							originalTarget := b.Squares[tr][tc]
							b.Squares[tr][tc] = p
							b.Squares[r][c] = nil
							
							inCheck := b.IsKingInCheck(color)
							
							// Undo
							b.Squares[r][c] = p
							b.Squares[tr][tc] = originalTarget

							if !inCheck {
								return true
							}
						}
					}
				}
			}
		}
	}
	return false
}

// GetValidMoves returns all valid moves for a piece at the given position
func (b *Board) GetValidMoves(from Position) []Position {
	var moves []Position
	piece := b.Squares[from.Row][from.Col]
	if piece == nil {
		return moves
	}

	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			to := Position{Row: r, Col: c}
			// Basic validity check
			target := b.Squares[r][c]
			if target != nil && target.Color == piece.Color {
				continue
			}

			if b.isValidPieceMove(piece, from, to, target != nil) {
				// Simulate to check for check
				originalTarget := b.Squares[r][c]
				b.Squares[r][c] = piece
				b.Squares[from.Row][from.Col] = nil

				if !b.IsKingInCheck(piece.Color) {
					moves = append(moves, to)
				}

				// Undo
				b.Squares[from.Row][from.Col] = piece
				b.Squares[r][c] = originalTarget
			}
		}
	}
	return moves
}

func (b *Board) isValidPieceMove(p *Piece, from, to Position, isCapture bool) bool {
	dRow := to.Row - from.Row
	dCol := to.Col - from.Col
	absRow := abs(dRow)
	absCol := abs(dCol)

	switch p.Type {
	case Pawn:
		direction := -1 // White moves up (decreasing row index)
		if p.Color == Black {
			direction = 1
		}

		// Forward move
		if dCol == 0 {
			// One step
			if dRow == direction && !isCapture {
				return true
			}
			// Two steps from starting position
			startRow := 6
			if p.Color == Black {
				startRow = 1
			}
			if from.Row == startRow && dRow == 2*direction && !isCapture {
				// Check path is clear
				midRow := from.Row + direction
				if b.Squares[midRow][from.Col] == nil {
					return true
				}
			}
		} else if absCol == 1 && dRow == direction && isCapture {
			// Capture
			return true
		}
		return false

	case Rook:
		return (dRow == 0 || dCol == 0) && b.isPathClear(from, to)

	case Knight:
		return (absRow == 2 && absCol == 1) || (absRow == 1 && absCol == 2)

	case Bishop:
		return absRow == absCol && b.isPathClear(from, to)

	case Queen:
		return (dRow == 0 || dCol == 0 || absRow == absCol) && b.isPathClear(from, to)

	case King:
		return absRow <= 1 && absCol <= 1
	}

	return false
}

func (b *Board) isPathClear(from, to Position) bool {
	dRow := 0
	if to.Row > from.Row {
		dRow = 1
	} else if to.Row < from.Row {
		dRow = -1
	}

	dCol := 0
	if to.Col > from.Col {
		dCol = 1
	} else if to.Col < from.Col {
		dCol = -1
	}

	currRow, currCol := from.Row+dRow, from.Col+dCol
	for currRow != to.Row || currCol != to.Col {
		if b.Squares[currRow][currCol] != nil {
			return false
		}
		currRow += dRow
		currCol += dCol
	}
	return true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
