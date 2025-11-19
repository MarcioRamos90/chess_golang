package server

import (
	"chess/game"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// Server holds the game state and handles HTTP requests
type Server struct {
	Game *game.Game
	mu   sync.Mutex
}

// NewServer creates a new game server
func NewServer() *Server {
	return &Server{
		Game: game.NewGame(),
	}
}

// Start runs the HTTP server
func (s *Server) Start(port string) error {
	http.Handle("/", http.FileServer(http.Dir("./web")))
	http.HandleFunc("/api/state", s.handleState)
	http.HandleFunc("/api/move", s.handleMove)
	http.HandleFunc("/api/moves", s.handleMoves)
	http.HandleFunc("/api/reset", s.handleReset)

	fmt.Printf("Server started at http://localhost%s\n", port)
	return http.ListenAndServe(port, nil)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	json.NewEncoder(w).Encode(s.gameStateToJSON())
}

func (s *Server) handleMoves(w http.ResponseWriter, r *http.Request) {
	posStr := r.URL.Query().Get("pos")
	if posStr == "" {
		http.Error(w, "Missing pos parameter", http.StatusBadRequest)
		return
	}

	// Parse position (using helper from before, need to make sure it's available or duplicated)
	// Since parseMove is at bottom, let's duplicate/extract parsePos logic if needed or use a helper.
	// Actually parseMove uses a local closure. Let's extract parsePosition to package level or method if possible, 
	// but for now I'll just implement the parsing here to be safe and quick.
	
	col := int(posStr[0] - 'a')
	row := 8 - int(posStr[1]-'0')
	from := game.Position{Row: row, Col: col}

	s.mu.Lock()
	defer s.mu.Unlock()

	moves := s.Game.Board.GetValidMoves(from)
	
	// Convert to strings
	var moveStrs []string
	for _, m := range moves {
		moveStrs = append(moveStrs, m.String())
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"moves": moveStrs,
	})
}

func (s *Server) handleMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	from, to, err := parseMove(req.From, req.To)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.Game.Board.Move(from, to, s.Game.Turn); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.Game.SwitchTurn() // Need to export this or add method to Game

	json.NewEncoder(w).Encode(s.gameStateToJSON())
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Game = game.NewGame()
	json.NewEncoder(w).Encode(s.gameStateToJSON())
}

// Helper to convert game state to JSON-friendly format
func (s *Server) gameStateToJSON() map[string]interface{} {
	board := make([][]string, 8)
	for r := 0; r < 8; r++ {
		board[r] = make([]string, 8)
		for c := 0; c < 8; c++ {
			p := s.Game.Board.Squares[r][c]
			if p != nil {
				// Format: "wP", "bK", etc.
				colorPrefix := "w"
				if p.Color == game.Black {
					colorPrefix = "b"
				}
				// We need a way to get short type string from PieceType
				// For now using the Symbol method logic but simplified
				typeStr := ""
				switch p.Type {
				case game.Pawn:
					typeStr = "P"
				case game.Rook:
					typeStr = "R"
				case game.Knight:
					typeStr = "N"
				case game.Bishop:
					typeStr = "B"
				case game.Queen:
					typeStr = "Q"
				case game.King:
					typeStr = "K"
				}
				board[r][c] = colorPrefix + typeStr
			} else {
				board[r][c] = ""
			}
		}
	}

	return map[string]interface{}{
		"board":   board,
		"turn":    s.Game.Turn.String(),
		"state":   s.Game.State.String(),
		"winner":  s.Game.Winner, // Will be null/nil if no winner
		"inCheck": s.Game.Board.IsKingInCheck(s.Game.Turn),
	}
}

// parseMove helper (duplicated logic, should ideally be shared but simple enough)
func parseMove(fromStr, toStr string) (game.Position, game.Position, error) {
	parsePos := func(s string) (game.Position, error) {
		if len(s) != 2 {
			return game.Position{}, fmt.Errorf("invalid pos")
		}
		col := int(s[0] - 'a')
		row := 8 - int(s[1]-'0')
		return game.Position{Row: row, Col: col}, nil
	}

	from, err := parsePos(fromStr)
	if err != nil {
		return game.Position{}, game.Position{}, err
	}
	to, err := parsePos(toStr)
	if err != nil {
		return game.Position{}, game.Position{}, err
	}
	return from, to, nil
}
