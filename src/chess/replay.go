package main

import (
	"fmt"
	"strings"
)

// Step is one half-move of a replayed game.
type Step struct {
	Move      Move
	SAN       string   // normalised SAN including +/# suffix
	Pos       Position // position after the move
	Number    int      // full-move number the move belongs to
	White     bool     // true if White played it
	Check     bool
	Checkmate bool
	Stalemate bool
}

// Label returns e.g. "12. Nf3" or "12... Nc6".
func (s Step) Label() string {
	if s.White {
		return fmt.Sprintf("%d. %s", s.Number, s.SAN)
	}
	return fmt.Sprintf("%d... %s", s.Number, s.SAN)
}

// Replay holds every position of a game so it can be stepped through
// forwards and backwards.
type Replay struct {
	Game  *Game
	Start Position
	Steps []Step
	Err   error // set if a move could not be applied; Steps holds those before it
}

// PosAt returns the position after i half-moves (0 = start).
func (r *Replay) PosAt(i int) Position {
	if i == 0 {
		return r.Start
	}
	return r.Steps[i-1].Pos
}

// BuildReplay plays out all moves of g, validating each against the rules.
func BuildReplay(g *Game) (*Replay, error) {
	start := startPosition
	if fen := g.Tag("FEN"); fen != "" {
		var err error
		if start, err = ParseFEN(fen); err != nil {
			return nil, fmt.Errorf("invalid FEN header: %v", err)
		}
	}
	r := &Replay{Game: g, Start: start}
	cur := start
	for i, tok := range g.Moves {
		m, err := cur.ParseSAN(tok)
		if err != nil {
			r.Err = fmt.Errorf("ply %d: %v", i+1, err)
			break
		}
		san := cur.sanBase(m)
		st := Step{Move: m, Number: cur.Fullmove, White: cur.WhiteMove}
		next := cur.Apply(m)
		st.Check = next.InCheck()
		hasMoves := len(next.LegalMoves()) > 0
		switch {
		case st.Check && !hasMoves:
			st.Checkmate = true
			san += "#"
		case st.Check:
			san += "+"
		case !hasMoves:
			st.Stalemate = true
		}
		st.SAN, st.Pos = san, next
		r.Steps = append(r.Steps, st)
		cur = next
	}
	return r, nil
}

// ---------------------------------------------------------------------------
// Rendering

type renderOpts struct {
	ascii bool // use letters instead of Unicode chess glyphs
	color bool // use ANSI colours
	flip  bool // show the board from Black's side
}

var (
	glyphFilled  = map[byte]string{'K': "♚", 'Q': "♛", 'R': "♜", 'B': "♝", 'N': "♞", 'P': "♟"}
	glyphOutline = map[byte]string{'K': "♔", 'Q': "♕", 'R': "♖", 'B': "♗", 'N': "♘", 'P': "♙"}
)

const (
	reset = "\x1b[0m"
	bold  = "\x1b[1m"

	bgLight     = "48;5;180"
	bgDark      = "48;5;94"
	bgLastLight = "48;5;186"
	bgLastDark  = "48;5;100"
	fgWhite     = "38;5;231"
	fgBlack     = "38;5;16"
)

func glyph(pc byte, o renderOpts) string {
	if o.ascii {
		return string(pc)
	}
	t := upper(pc)
	if o.color || !isWhite(pc) {
		return glyphFilled[t] // colour tells the sides apart
	}
	return glyphOutline[t]
}

// renderBoard draws the board, highlighting the squares of the last move.
func renderBoard(p *Position, last *Move, o renderOpts) string {
	var sb strings.Builder
	files := []int{0, 1, 2, 3, 4, 5, 6, 7}
	ranks := []int{7, 6, 5, 4, 3, 2, 1, 0}
	if o.flip {
		files = []int{7, 6, 5, 4, 3, 2, 1, 0}
		ranks = []int{0, 1, 2, 3, 4, 5, 6, 7}
	}
	sb.WriteString("   ")
	for _, f := range files {
		fmt.Fprintf(&sb, " %c ", 'a'+f)
	}
	sb.WriteString("\n")
	for _, r := range ranks {
		fmt.Fprintf(&sb, " %d ", r+1)
		for _, f := range files {
			sq := r*8 + f
			pc := p.Board[sq]
			isLast := last != nil && (sq == last.From || sq == last.To)
			if o.color {
				dark := (f+r)%2 == 0
				bg := bgLight
				switch {
				case dark && isLast:
					bg = bgLastDark
				case dark:
					bg = bgDark
				case isLast:
					bg = bgLastLight
				}
				code, txt := bg, "   "
				if pc != 0 {
					if isWhite(pc) {
						code += ";" + fgWhite + ";1"
					} else {
						code += ";" + fgBlack
					}
					txt = " " + glyph(pc, o) + " "
				}
				sb.WriteString("\x1b[" + code + "m" + txt + reset)
				continue
			}
			inner := "·"
			if o.ascii {
				inner = "."
			}
			if pc != 0 {
				inner = glyph(pc, o)
			}
			if isLast {
				sb.WriteString("[" + inner + "]")
			} else {
				sb.WriteString(" " + inner + " ")
			}
		}
		fmt.Fprintf(&sb, " %d\n", r+1)
	}
	sb.WriteString("   ")
	for _, f := range files {
		fmt.Fprintf(&sb, " %c ", 'a'+f)
	}
	sb.WriteString("\n")
	return sb.String()
}

// movesList formats all moves as numbered rows, marking the move at ply cur.
func movesList(r *Replay, cur int) string {
	var sb strings.Builder
	rowOpen := false
	mark := func(i int) string {
		if i+1 == cur {
			return "*"
		}
		return " "
	}
	for i, s := range r.Steps {
		if s.White {
			if rowOpen {
				sb.WriteString("\n")
			}
			fmt.Fprintf(&sb, "%3d. %s%-8s", s.Number, mark(i), s.SAN)
			rowOpen = true
			continue
		}
		if !rowOpen {
			fmt.Fprintf(&sb, "%3d. %s%-8s", s.Number, " ", "...")
		}
		fmt.Fprintf(&sb, " %s%s\n", mark(i), s.SAN)
		rowOpen = false
	}
	if rowOpen {
		sb.WriteString("\n")
	}
	return sb.String()
}