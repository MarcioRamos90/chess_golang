const boardElement = document.getElementById('board');
const statusElement = document.getElementById('status');
const lobbyModal = document.getElementById('lobby-modal');

let selectedSquare = null;
let isWhiteTurn = true; // Sync with server state
let myToken = null;
let myColor = null; // "white", "black", "spectator"

function initBoard() {
    // Show lobby
    lobbyModal.style.display = "block";
}

async function joinGame(color) {
    try {
        const response = await fetch('/api/join', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ color })
        });
        const data = await response.json();
        myToken = data.token;
        myColor = data.color;

        lobbyModal.style.display = "none";
        fetchState();

        // Start polling for updates
        setInterval(fetchState, 1000);
    } catch (error) {
        console.error("Error joining:", error);
    }
}

async function fetchState() {
    try {
        const response = await fetch('/api/state');
        const data = await response.json();
        renderBoard(data.board);
        updateStatus(data);
    } catch (error) {
        console.error('Error fetching state:', error);
    }
}

function renderBoard(boardData) {
    boardElement.innerHTML = ''; // Re-render full board to handle rotation easily

    const isBlackView = myColor === 'black';

    // If Black, we want row 0 at bottom (visual row 7), row 7 at top (visual row 0)
    // Standard loop: r=0 (top) to 7 (bottom).
    // If Black view: r=7 (top) to 0 (bottom).

    const startR = isBlackView ? 7 : 0;
    const endR = isBlackView ? -1 : 8;
    const stepR = isBlackView ? -1 : 1;

    const startC = isBlackView ? 7 : 0;
    const endC = isBlackView ? -1 : 8;
    const stepC = isBlackView ? -1 : 1;

    for (let r = startR; r !== endR; r += stepR) {
        for (let c = startC; c !== endC; c += stepC) {
            const square = document.createElement('div');
            square.classList.add('square');
            square.classList.add((r + c) % 2 === 0 ? 'light' : 'dark');
            square.dataset.row = r;
            square.dataset.col = c;
            square.dataset.coord = String.fromCharCode(97 + c) + (8 - r);
            square.addEventListener('click', handleSquareClick);

            const piece = boardData[r][c];
            if (piece) {
                square.classList.add(piece);
                square.classList.add('piece');
            }

            // Re-apply selection
            if (selectedSquare && selectedSquare.dataset.coord === square.dataset.coord) {
                square.classList.add('selected');
                // Update our reference to the new DOM element
                selectedSquare = square;
            }

            boardElement.appendChild(square);
        }
    }

    // Re-apply highlights if we have a selection
    if (selectedSquare) {
        // We need to re-fetch or re-apply highlights because the DOM was wiped.
        // Ideally we cache valid moves, but for now let's just re-trigger the highlight fetch
        // or simpler: just don't clear them if we can help it. 
        // Since we wiped DOM, we MUST re-apply 'highlight' class to the new squares.
        // Let's just call showValidMoves again if we have a selection.
        showValidMoves(selectedSquare.dataset.coord);
    }
}

function updateStatus(data) {
    let statusText = data.turn + "'s Turn";

    if (data.state === "Checkmate") {
        statusText = "Checkmate! Game Over.";
        if (data.winner !== null) {
            // Assuming default int serialization: 0=White, 1=Black
            const winnerName = data.winner === 0 ? "White" : "Black";
            statusText = "Checkmate! " + winnerName + " Wins!";
        }
    } else if (data.state === "Stalemate") {
        statusText = "Stalemate! Draw.";
    } else if (data.inCheck) {
        statusText += " (CHECK!)";
    }

    if (myColor) {
        statusText += ` (You are ${myColor})`;
    }

    statusElement.textContent = statusText;
    isWhiteTurn = data.turn === "White";

    if (data.state !== "Playing") {
        isWhiteTurn = null; // Disable moves
    }
}

async function handleSquareClick(e) {
    if (isWhiteTurn === null) return; // Game over
    if (myColor === 'spectator') return;

    // Turn check against myColor
    if (isWhiteTurn && myColor !== 'white') return;
    if (!isWhiteTurn && myColor !== 'black') return;

    const square = e.target.classList.contains('square') ? e.target : e.target.parentElement;
    const coord = square.dataset.coord;
    const hasPiece = square.classList.contains('piece');
    const isHighlight = square.classList.contains('highlight');

    // If clicking a highlighted square (valid move), execute move
    if (isHighlight && selectedSquare) {
        const from = selectedSquare.dataset.coord;
        const to = coord;
        await makeMove(from, to);
        return;
    }

    // If clicking own piece (or any piece if we want to allow changing selection freely)
    if (hasPiece) {
        const isWhitePiece = square.classList.toString().includes('w');
        // Allow selecting own piece
        if ((myColor === 'white' && isWhitePiece) || (myColor === 'black' && !isWhitePiece)) {
            // If already selected, maybe deselect? Or just keep selected. 
            // Let's just select (or re-select) and show moves.

            if (selectedSquare) {
                selectedSquare.classList.remove('selected');
            }

            selectedSquare = square;
            square.classList.add('selected');

            // Fetch and show valid moves
            await showValidMoves(coord);
            return;
        }
    }

    // If clicking empty square or enemy piece that is NOT a highlight -> Deselect
    if (selectedSquare) {
        selectedSquare.classList.remove('selected');
        selectedSquare = null;
        clearHighlights();
    }
}

async function showValidMoves(pos) {
    clearHighlights();
    try {
        const response = await fetch(`/api/moves?pos=${pos}`);
        const data = await response.json();

        data.moves.forEach(moveCoord => {
            // Find square with this coord
            // We didn't store map of squares, so query selector
            // Optimization: store squares in 2D array or map
            const squares = document.querySelectorAll('.square');
            squares.forEach(sq => {
                if (sq.dataset.coord === moveCoord) {
                    sq.classList.add('highlight');
                }
            });
        });
    } catch (error) {
        console.error("Error fetching moves:", error);
    }
}

function clearHighlights() {
    document.querySelectorAll('.highlight').forEach(el => el.classList.remove('highlight'));
}

async function makeMove(from, to) {
    try {
        const response = await fetch('/api/move', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ from, to, token: myToken })
        });

        if (response.ok) {
            const data = await response.json();
            selectedSquare = null; // Clear selection locally immediately
            clearHighlights();
            renderBoard(data.board);
            updateStatus(data);
        } else {
            const err = await response.text();
            alert("Invalid move: " + err);
        }
    } catch (error) {
        console.error('Error making move:', error);
    }
}

async function resetGame() {
    await fetch('/api/reset');
    selectedSquare = null;
    fetchState();
}

initBoard();
