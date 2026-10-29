package multidimchess

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

type Position struct {
    Coordinates []int
}

type Piece struct {
    Type     string
    Color    string
    Position Position
}

type Board struct {
    Pieces []Piece
}

// copyPosition returns an independent copy of a position.
func copyPosition(p Position) Position {
    copied := Position{}

    if p.Coordinates != nil {
        copied.Coordinates = make([]int, len(p.Coordinates))
        copy(copied.Coordinates, p.Coordinates)
    }

    return copied
}

// copyPiece returns an independent copy of a chess piece.
func copyPiece(p Piece) Piece {
    copied := p
    copied.Position = copyPosition(p.Position)
    return copied
}

// copyBoard returns an independent copy of a chess board.
func copyBoard(b Board) Board {
    copied := Board{}

    if b.Pieces != nil {
        copied.Pieces = make([]Piece, len(b.Pieces))

        for i, piece := range b.Pieces {
            copied.Pieces[i] = copyPiece(piece)
        }
    }

    return copied
}
