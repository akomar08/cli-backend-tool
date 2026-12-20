package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Board squares are indexed 0..63 with a1 = 0, b1 = 1, ... h1 = 7, a2 = 8, ... h8 = 63.
// Pieces are stored as ASCII letters: uppercase for White, lowercase for Black, 0 for empty.

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

var startPosition, _ = ParseFEN(startFEN)

// Position is a complete chess position.
type Position struct {
	Board          [64]byte
	WhiteMove      bool
	WK, WQ, BK, BQ bool // castling rights
	EP             int  // en passant target square, or -1
	Halfmove       int
	Fullmove       int
}

// Move is a from/to move with an optional promotion piece (uppercase letter).
type Move struct {
	From, To int
	Promo    byte
}

var (
	knightD = [8][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	kingD   = [8][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}
	rookD   = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	bishD   = [4][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	queenD  = [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
)

func onBoard(f, r int) bool { return f >= 0 && f < 8 && r >= 0 && r < 8 }
func isWhite(p byte) bool   { return p >= 'A' && p <= 'Z' }
func sqName(sq int) string  { return string([]byte{byte('a' + sq%8), byte('1' + sq/8)}) }

func upper(p byte) byte {
	if p >= 'a' && p <= 'z' {
		return p - 32
	}
	return p
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// ParseFEN builds a Position from a FEN string.
func ParseFEN(fen string) (Position, error) {
	var p Position
	p.EP = -1
	f := strings.Fields(fen)
	if len(f) < 4 {
		return p, fmt.Errorf("FEN needs at least 4 fields: %q", fen)
	}
	rows := strings.Split(f[0], "/")
	if len(rows) != 8 {
		return p, fmt.Errorf("FEN must have 8 ranks, got %d", len(rows))
	}
	for i, row := range rows {
		rank, file := 7-i, 0
		for _, c := range row {
			switch {
			case c >= '1' && c <= '8':
				file += int(c - '0')
			case strings.ContainsRune("PNBRQKpnbrqk", c):
				if file > 7 {
					return p, fmt.Errorf("FEN rank %d is too long", rank+1)
				}
				p.Board[rank*8+file] = byte(c)
				file++
			default:
				return p, fmt.Errorf("bad character %q in FEN", c)
			}
		}
		if file != 8 {
			return p, fmt.Errorf("FEN rank %d does not have 8 squares", rank+1)
		}
	}
	switch f[1] {
	case "w":
		p.WhiteMove = true
	case "b":
	default:
		return p, fmt.Errorf("bad side to move %q", f[1])
	}
	for _, c := range f[2] {
		switch c {
		case 'K':
			p.WK = true
		case 'Q':
			p.WQ = true
		case 'k':
			p.BK = true
		case 'q':
			p.BQ = true
		case '-':
		default:
			return p, fmt.Errorf("bad castling field %q", f[2])
		}
	}
	if f[3] != "-" {
		if len(f[3]) != 2 || f[3][0] < 'a' || f[3][0] > 'h' || (f[3][1] != '3' && f[3][1] != '6') {
			return p, fmt.Errorf("bad en passant square %q", f[3])
		}
		p.EP = int(f[3][1]-'1')*8 + int(f[3][0]-'a')
	}
	p.Fullmove = 1
	if len(f) > 4 {
		n, err := strconv.Atoi(f[4])
		if err != nil || n < 0 {
			return p, fmt.Errorf("bad halfmove clock %q", f[4])
		}
		p.Halfmove = n
	}
	if len(f) > 5 {
		n, err := strconv.Atoi(f[5])
		if err != nil || n < 1 {
			return p, fmt.Errorf("bad fullmove number %q", f[5])
		}
		p.Fullmove = n
	}
	var wk, bk int
	for _, pc := range p.Board {
		if pc == 'K' {
			wk++
		} else if pc == 'k' {
			bk++
		}
	}
	if wk != 1 || bk != 1 {
		return p, fmt.Errorf("FEN must have exactly one king per side")
	}
	return p, nil
}

// FEN returns the position as a FEN string. The en passant square is only
// included when an en passant capture is actually possible.
func (p *Position) FEN() string {
	var sb strings.Builder
	for r := 7; r >= 0; r-- {
		empty := 0
		for f := 0; f < 8; f++ {
			pc := p.Board[r*8+f]
			if pc == 0 {
				empty++
				continue
			}
			if empty > 0 {
				sb.WriteByte(byte('0' + empty))
				empty = 0
			}
			sb.WriteByte(pc)
		}
		if empty > 0 {
			sb.WriteByte(byte('0' + empty))
		}
		if r > 0 {
			sb.WriteByte('/')
		}
	}
	if p.WhiteMove {
		sb.WriteString(" w ")
	} else {
		sb.WriteString(" b ")
	}
	castle := ""
	if p.WK {
		castle += "K"
	}
	if p.WQ {
		castle += "Q"
	}
	if p.BK {
		castle += "k"
	}
	if p.BQ {
		castle += "q"
	}
	if castle == "" {
		castle = "-"
	}
	sb.WriteString(castle)
	ep := "-"
	if p.EP >= 0 {
		for _, m := range p.LegalMoves() {
			if m.To == p.EP && upper(p.Board[m.From]) == 'P' && m.From%8 != m.To%8 {
				ep = sqName(p.EP)
				break
			}
		}
	}
	fmt.Fprintf(&sb, " %s %d %d", ep, p.Halfmove, p.Fullmove)
	return sb.String()
}

// attacked reports whether square sq is attacked by the given side.
func (p *Position) attacked(sq int, byWhite bool) bool {
	f, r := sq%8, sq/8
	pc := func(t byte) byte {
		if byWhite {
			return t
		}
		return t + 32
	}
	dr := 1
	if byWhite {
		dr = -1
	}
	for _, df := range [2]int{-1, 1} {
		ff, rr := f+df, r+dr
		if onBoard(ff, rr) && p.Board[rr*8+ff] == pc('P') {
			return true
		}
	}
	for _, d := range knightD {
		ff, rr := f+d[0], r+d[1]
		if onBoard(ff, rr) && p.Board[rr*8+ff] == pc('N') {
			return true
		}
	}
	for _, d := range kingD {
		ff, rr := f+d[0], r+d[1]
		if onBoard(ff, rr) && p.Board[rr*8+ff] == pc('K') {
			return true
		}
	}
	for _, d := range rookD {
		for ff, rr := f+d[0], r+d[1]; onBoard(ff, rr); ff, rr = ff+d[0], rr+d[1] {
			x := p.Board[rr*8+ff]
			if x == 0 {
				continue
			}
			if x == pc('R') || x == pc('Q') {
				return true
			}
			break
		}
	}
	for _, d := range bishD {
		for ff, rr := f+d[0], r+d[1]; onBoard(ff, rr); ff, rr = ff+d[0], rr+d[1] {
			x := p.Board[rr*8+ff]
			if x == 0 {
				continue
			}
			if x == pc('B') || x == pc('Q') {
				return true
			}
			break
		}
	}
	return false
}

func (p *Position) kingSquare(white bool) int {
	k := byte('k')
	if white {
		k = 'K'
	}
	for i, pc := range p.Board {
		if pc == k {
			return i
		}
	}
	return -1
}

// InCheck reports whether the side to move is in check.
func (p *Position) InCheck() bool {
	k := p.kingSquare(p.WhiteMove)
	return k >= 0 && p.attacked(k, !p.WhiteMove)
}

func (p *Position) pseudoMoves() []Move {
	moves := make([]Move, 0, 48)
	white := p.WhiteMove
	for sq := 0; sq < 64; sq++ {
		pc := p.Board[sq]
		if pc == 0 || isWhite(pc) != white {
			continue
		}
		f, r := sq%8, sq/8
		step := func(ff, rr int) {
			if !onBoard(ff, rr) {
				return
			}
			t := p.Board[rr*8+ff]
			if t == 0 || isWhite(t) != white {
				moves = append(moves, Move{sq, rr*8 + ff, 0})
			}
		}
		slide := func(dirs [][2]int) {
			for _, d := range dirs {
				for ff, rr := f+d[0], r+d[1]; onBoard(ff, rr); ff, rr = ff+d[0], rr+d[1] {
					t := p.Board[rr*8+ff]
					if t == 0 {
						moves = append(moves, Move{sq, rr*8 + ff, 0})
						continue
					}
					if isWhite(t) != white {
						moves = append(moves, Move{sq, rr*8 + ff, 0})
					}
					break
				}
			}
		}
		switch upper(pc) {
		case 'P':
			dir, start, last := 1, 1, 7
			if !white {
				dir, start, last = -1, 6, 0
			}
			add := func(to int) {
				if to/8 == last {
					for _, pr := range []byte{'Q', 'R', 'B', 'N'} {
						moves = append(moves, Move{sq, to, pr})
					}
				} else {
					moves = append(moves, Move{sq, to, 0})
				}
			}
			nr := r + dir
			if onBoard(f, nr) && p.Board[nr*8+f] == 0 {
				add(nr*8 + f)
				if r == start && p.Board[(r+2*dir)*8+f] == 0 {
					add((r+2*dir)*8 + f)
				}
			}
			for _, df := range [2]int{-1, 1} {
				ff := f + df
				if !onBoard(ff, nr) {
					continue
				}
				to := nr*8 + ff
				t := p.Board[to]
				if t != 0 && isWhite(t) != white {
					add(to)
				} else if t == 0 && to == p.EP {
					add(to)
				}
			}
		case 'N':
			for _, d := range knightD {
				step(f+d[0], r+d[1])
			}
		case 'K':
			for _, d := range kingD {
				step(f+d[0], r+d[1])
			}
			p.castlingMoves(sq, &moves)
		case 'B':
			slide(bishD[:])
		case 'R':
			slide(rookD[:])
		case 'Q':
			slide(queenD[:])
		}
	}
	return moves
}

func (p *Position) castlingMoves(sq int, moves *[]Move) {
	white := p.WhiteMove
	base, king, rook := 0, byte('K'), byte('R')
	kside, qside := p.WK, p.WQ
	if !white {
		base, king, rook = 56, 'k', 'r'
		kside, qside = p.BK, p.BQ
	}
	if sq != base+4 || p.Board[sq] != king {
		return
	}
	enemy := !white
	if !kside && !qside || p.attacked(sq, enemy) {
		return
	}
	if kside && p.Board[base+7] == rook && p.Board[base+5] == 0 && p.Board[base+6] == 0 &&
		!p.attacked(base+5, enemy) && !p.attacked(base+6, enemy) {
		*moves = append(*moves, Move{sq, base + 6, 0})
	}
	if qside && p.Board[base] == rook && p.Board[base+1] == 0 && p.Board[base+2] == 0 && p.Board[base+3] == 0 &&
		!p.attacked(base+3, enemy) && !p.attacked(base+2, enemy) {
		*moves = append(*moves, Move{sq, base + 2, 0})
	}
}

// Apply returns the position after playing m. It does not check legality.
func (p *Position) Apply(m Move) Position {
	np := *p
	pc := np.Board[m.From]
	captured := np.Board[m.To]
	white := isWhite(pc)
	t := upper(pc)

	np.Board[m.From] = 0
	np.Board[m.To] = pc
	if t == 'P' && captured == 0 && m.From%8 != m.To%8 { // en passant
		np.Board[(m.From/8)*8+m.To%8] = 0
		captured = 'P'
	}
	if m.Promo != 0 {
		if white {
			np.Board[m.To] = m.Promo
		} else {
			np.Board[m.To] = m.Promo + 32
		}
	}
	if t == 'K' && abs(m.To-m.From) == 2 { // castling: move the rook too
		if m.To > m.From {
			np.Board[m.From+1], np.Board[m.From+3] = np.Board[m.From+3], 0
		} else {
			np.Board[m.From-1], np.Board[m.From-4] = np.Board[m.From-4], 0
		}
	}

	np.EP = -1
	if t == 'P' && abs(m.To-m.From) == 16 {
		np.EP = (m.From + m.To) / 2
	}
	if t == 'K' {
		if white {
			np.WK, np.WQ = false, false
		} else {
			np.BK, np.BQ = false, false
		}
	}
	for _, sq := range [2]int{m.From, m.To} {
		switch sq {
		case 0:
			np.WQ = false
		case 7:
			np.WK = false
		case 56:
			np.BQ = false
		case 63:
			np.BK = false
		}
	}
	if t == 'P' || captured != 0 {
		np.Halfmove = 0
	} else {
		np.Halfmove++
	}
	if !white {
		np.Fullmove++
	}
	np.WhiteMove = !p.WhiteMove
	return np
}

// LegalMoves returns every legal move for the side to move.
func (p *Position) LegalMoves() []Move {
	pseudo := p.pseudoMoves()
	legal := pseudo[:0]
	mover := p.WhiteMove
	for _, m := range pseudo {
		np := p.Apply(m)
		if k := np.kingSquare(mover); k >= 0 && np.attacked(k, !mover) {
			continue
		}
		legal = append(legal, m)
	}
	return legal
}

// ParseSAN resolves a move written in Standard Algebraic Notation (also
// tolerating long algebraic like e2e4 or Ng1-f3, and 0-0 for castling)
// against the legal moves of the position.
func (p *Position) ParseSAN(san string) (Move, error) {
	s := strings.TrimSpace(san)
	s = strings.TrimSuffix(s, "e.p.")
	s = strings.TrimRight(s, "+#!?")
	s = strings.ReplaceAll(s, "0", "O")
	legal := p.LegalMoves()

	if s == "O-O" || s == "O-O-O" {
		for _, m := range legal {
			if upper(p.Board[m.From]) == 'K' && abs(m.To-m.From) == 2 && (s == "O-O") == (m.To > m.From) {
				return m, nil
			}
		}
		return Move{}, fmt.Errorf("castling %s is not legal in this position", s)
	}

	piece := byte('P')
	if len(s) > 0 && strings.IndexByte("NBRQK", s[0]) >= 0 {
		piece, s = s[0], s[1:]
	}
	var promo byte
	if i := strings.IndexByte(s, '='); i >= 0 {
		if i+2 != len(s) {
			return Move{}, fmt.Errorf("cannot read promotion in %q", san)
		}
		promo, s = upper(s[i+1]), s[:i]
	} else if n := len(s); piece == 'P' && n >= 3 && strings.IndexByte("QRBNqrbn", s[n-1]) >= 0 && s[n-2] >= '1' && s[n-2] <= '8' {
		promo, s = upper(s[n-1]), s[:n-1]
	}
	if promo != 0 && strings.IndexByte("QRBN", promo) < 0 {
		return Move{}, fmt.Errorf("bad promotion piece in %q", san)
	}
	capture := strings.Contains(s, "x")
	s = strings.NewReplacer("x", "", "-", "").Replace(s)
	if len(s) < 2 || len(s) > 4 {
		return Move{}, fmt.Errorf("cannot read move %q", san)
	}
	dest := s[len(s)-2:]
	if dest[0] < 'a' || dest[0] > 'h' || dest[1] < '1' || dest[1] > '8' {
		return Move{}, fmt.Errorf("cannot read move %q", san)
	}
	to := int(dest[1]-'1')*8 + int(dest[0]-'a')
	dis := s[:len(s)-2]
	disFile, disRank := -1, -1
	isFile := func(c byte) bool { return c >= 'a' && c <= 'h' }
	isRank := func(c byte) bool { return c >= '1' && c <= '8' }
	switch len(dis) {
	case 0:
	case 1:
		if isFile(dis[0]) {
			disFile = int(dis[0] - 'a')
		} else if isRank(dis[0]) {
			disRank = int(dis[0] - '1')
		} else {
			return Move{}, fmt.Errorf("cannot read move %q", san)
		}
	case 2:
		if !isFile(dis[0]) || !isRank(dis[1]) {
			return Move{}, fmt.Errorf("cannot read move %q", san)
		}
		disFile, disRank = int(dis[0]-'a'), int(dis[1]-'1')
	}

	// Pure coordinate notation (e2e4, a3a2) has no piece letter: when both
	// squares are given, whatever stands on the from-square is the mover.
	anyPiece := piece == 'P' && disFile >= 0 && disRank >= 0

	var cands []Move
	promoMissing := false
	for _, m := range legal {
		if !anyPiece && upper(p.Board[m.From]) != piece || m.To != to {
			continue
		}
		if disFile >= 0 && m.From%8 != disFile || disRank >= 0 && m.From/8 != disRank {
			continue
		}
		if piece == 'P' && !capture && dis == "" && m.From%8 != to%8 {
			continue // a plain pawn move is a push, not a capture
		}
		if m.Promo != promo {
			if promo == 0 {
				promoMissing = true
			}
			continue
		}
		cands = append(cands, m)
	}
	switch len(cands) {
	case 1:
		return cands[0], nil
	case 0:
		if promoMissing {
			return Move{}, fmt.Errorf("move %q needs a promotion piece (e.g. =Q)", san)
		}
		return Move{}, fmt.Errorf("move %q is illegal or unreadable in this position", san)
	default:
		return Move{}, fmt.Errorf("move %q is ambiguous", san)
	}
}

// sanBase formats a legal move in SAN without the check/mate suffix.
func (p *Position) sanBase(m Move) string {
	pc := p.Board[m.From]
	t := upper(pc)
	if t == 'K' && abs(m.To-m.From) == 2 {
		if m.To > m.From {
			return "O-O"
		}
		return "O-O-O"
	}
	var sb strings.Builder
	capture := p.Board[m.To] != 0 || (t == 'P' && m.From%8 != m.To%8)
	if t == 'P' {
		if capture {
			sb.WriteByte(byte('a' + m.From%8))
			sb.WriteByte('x')
		}
		sb.WriteString(sqName(m.To))
		if m.Promo != 0 {
			sb.WriteByte('=')
			sb.WriteByte(m.Promo)
		}
		return sb.String()
	}
	sb.WriteByte(t)
	ambiguous, sameFile, sameRank := false, false, false
	for _, o := range p.LegalMoves() {
		if o.From == m.From || o.To != m.To || upper(p.Board[o.From]) != t {
			continue
		}
		ambiguous = true
		if o.From%8 == m.From%8 {
			sameFile = true
		}
		if o.From/8 == m.From/8 {
			sameRank = true
		}
	}
	if ambiguous {
		switch {
		case !sameFile:
			sb.WriteByte(byte('a' + m.From%8))
		case !sameRank:
			sb.WriteByte(byte('1' + m.From/8))
		default:
			sb.WriteString(sqName(m.From))
		}
	}
	if capture {
		sb.WriteByte('x')
	}
	sb.WriteString(sqName(m.To))
	return sb.String()
}