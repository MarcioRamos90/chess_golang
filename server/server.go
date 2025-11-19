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
	Game    *game.Game
	mu      sync.Mutex
	Players map[string]game.Color // Token -> Color
	WhiteID string
	BlackID string
}

// NewServer creates a new game server
func NewServer() *Server {
	return &Server{
		Game:    game.NewGame(),
		Players: make(map[string]game.Color),
	}
}

// Start runs the HTTP server
func (s *Server) Start(port string) error {
	http.Handle("/", http.FileServer(http.Dir("./web")))
	http.HandleFunc("/api/state", s.handleState)
	http.HandleFunc("/api/move", s.handleMove)
	http.HandleFunc("/api/moves", s.handleMoves)
	http.HandleFunc("/api/join", s.handleJoin)
	http.HandleFunc("/api/reset", s.handleReset)

	fmt.Printf("Server started at http://localhost%s\n", port)
	return http.ListenAndServe(port, nil)
}

func (s *Server) handleJoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Color string `json:"color"` // "white", "black", or "spectator"
	}
	json.NewDecoder(r.Body).Decode(&req) // Ignore error, optional

	s.mu.Lock()
	defer s.mu.Unlock()

	// Generate simple token
	token := fmt.Sprintf("player-%d", len(s.Players)+1)
	
	var assignedColor string
	var colorEnum game.Color

	// Logic to assign color
	// If requested specific color, try to give it
	// Else give available
	
	wantsWhite := req.Color == "white"
	wantsBlack := req.Color == "black"

	if wantsWhite && s.WhiteID == "" {
		s.WhiteID = token
		colorEnum = game.White
		assignedColor = "white"
	} else if wantsBlack && s.BlackID == "" {
		s.BlackID = token
		colorEnum = game.Black
		assignedColor = "black"
	} else if s.WhiteID == "" {
		s.WhiteID = token
		colorEnum = game.White
		assignedColor = "white"
	} else if s.BlackID == "" {
		s.BlackID = token
		colorEnum = game.Black
		assignedColor = "black"
	} else {
		assignedColor = "spectator"
	}

	if assignedColor != "spectator" {
		s.Players[token] = colorEnum
	}

	json.NewEncoder(w).Encode(map[string]string{
		"token": token,
		"color": assignedColor,
	})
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
	
	col := int(posStr[0] - 'a')
	row := 8 - int(posStr[1]-'0')
	from := game.Position{Row: row, Col: col}

	s.mu.Lock()
	defer s.mu.Unlock()

	moves := s.Game.Board.GetValidMoves(from)
	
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
		From  string `json:"from"`
		To    string `json:"to"`
		Token string `json:"token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Validate Player
	playerColor, ok := s.Players[req.Token]
	if !ok {
		http.Error(w, "Unauthorized: Invalid token or spectator", http.StatusUnauthorized)
		return
	}

	if playerColor != s.Game.Turn {
		http.Error(w, "Not your turn", http.StatusBadRequest)
		return
	}

	from, to, err := parseMove(req.From, req.To)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.Game.Board.Move(from, to, s.Game.Turn); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.Game.SwitchTurn()

	json.NewEncoder(w).Encode(s.gameStateToJSON())
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Game = game.NewGame()
	// Optional: Reset players too? Or keep them seated?
	// Let's keep them seated for now.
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
