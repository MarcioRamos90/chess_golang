package game

import "fmt"

// Position represents a coordinate on the board
type Position struct {
	Row, Col int
}

func (p Position) String() string {
	return fmt.Sprintf("%c%d", 'a'+p.Col, 8-p.Row)
}
