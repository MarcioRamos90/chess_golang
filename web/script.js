const boardElement = document.getElementById('board');
const statusElement = document.getElementById('status');

let selectedSquare = null;
let isWhiteTurn = true; // Sync with server state

function initBoard() {
    boardElement.innerHTML = '';
    for (let r = 0; r < 8; r++) {
        for (let c = 0; c < 8; c++) {
            const square = document.createElement('div');
            square.classList.add('square');
            square.classList.add((r + c) % 2 === 0 ? 'light' : 'dark');
            square.dataset.row = r;
            square.dataset.col = c;
            square.dataset.coord = String.fromCharCode(97 + c) + (8 - r); // e.g., "a8"
            square.addEventListener('click', handleSquareClick);
            boardElement.appendChild(square);
        }
    }
    fetchState();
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
    const squares = document.querySelectorAll('.square');
    squares.forEach(sq => {
        const r = parseInt(sq.dataset.row);
        const c = parseInt(sq.dataset.col);
        const piece = boardData[r][c];

        sq.className = 'square ' + ((r + c) % 2 === 0 ? 'light' : 'dark'); // Reset classes
        if (selectedSquare && selectedSquare.dataset.coord === sq.dataset.coord) {
            sq.classList.add('selected');
        }

        if (piece) {
            sq.classList.add(piece); // e.g., "wP"
            sq.classList.add('piece');
        }
    });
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

    statusElement.textContent = statusText;
    isWhiteTurn = data.turn === "White";

    if (data.state !== "Playing") {
        isWhiteTurn = null; // Disable moves
    }
}

async function handleSquareClick(e) {
    if (isWhiteTurn === null) return; // Game over

    const square = e.target.classList.contains('square') ? e.target : e.target.parentElement;
    const coord = square.dataset.coord;
    const hasPiece = square.classList.contains('piece');

    // If nothing selected, select if it's a piece of current turn
    if (!selectedSquare) {
        if (hasPiece) {
            // Basic client-side turn check (visual only, server validates)
            // Assuming w* is white, b* is black
            const isWhitePiece = square.classList.toString().includes('w');
            if ((isWhiteTurn && isWhitePiece) || (!isWhiteTurn && !isWhitePiece)) {
                selectedSquare = square;
                square.classList.add('selected');
            }
        }
        return;
    }

    // If something selected
    if (selectedSquare === square) {
        // Deselect
        selectedSquare.classList.remove('selected');
        selectedSquare = null;
        return;
    }

    // Attempt move
    const from = selectedSquare.dataset.coord;
    const to = coord;

    try {
        const response = await fetch('/api/move', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ from, to })
        });

        if (response.ok) {
            const data = await response.json();
            selectedSquare.classList.remove('selected');
            selectedSquare = null;
            renderBoard(data.board);
            updateStatus(data);
        } else {
            const err = await response.text();
            alert("Invalid move: " + err);
            // Don't deselect on error, let user retry or choose another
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
