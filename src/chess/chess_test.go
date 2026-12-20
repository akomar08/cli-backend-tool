package main

import (
	"strings"
	"testing"
)

func perft(p Position, depth int) int {
	if depth == 0 {
		return 1
	}
	n := 0
	for _, m := range p.LegalMoves() {
		if depth == 1 {
			n++
			continue
		}
		next := p.Apply(m)
		n += perft(next, depth-1)
	}
	return n
}

func mustFEN(t *testing.T, fen string) Position {
	t.Helper()
	p, err := ParseFEN(fen)
	if err != nil {
		t.Fatalf("ParseFEN(%q): %v", fen, err)
	}
	return p
}

func TestPerft(t *testing.T) {
	tests := []struct {
		name  string
		fen   string
		nodes []int // nodes[d-1] is the expected count at depth d
	}{
		{"start", startFEN, []int{20, 400, 8902, 197281}},
		{"kiwipete", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", []int{48, 2039, 97862}},
		{"endgame", "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", []int{14, 191, 2812, 43238}},
		{"promotions", "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", []int{6, 264, 9467}},
		{"position5", "rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", []int{44, 1486, 62379}},
	}
	for _, tc := range tests {
		p := mustFEN(t, tc.fen)
		for d, want := range tc.nodes {
			if got := perft(p, d+1); got != want {
				t.Errorf("%s depth %d: got %d nodes, want %d", tc.name, d+1, got, want)
			}
		}
	}
}

func TestFENRoundTrip(t *testing.T) {
	for _, fen := range []string{
		startFEN,
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"rnbqkbnr/1pp1pppp/p7/3pP3/8/8/PPPP1PPP/RNBQKBNR w KQkq d6 0 3",
	} {
		p := mustFEN(t, fen)
		if got := p.FEN(); got != fen {
			t.Errorf("FEN round trip:\n got  %s\n want %s", got, fen)
		}
	}
	if _, err := ParseFEN("not a fen"); err == nil {
		t.Error("expected an error for a bad FEN")
	}
}

func play(t *testing.T, p Position, sans ...string) Position {
	t.Helper()
	for _, s := range sans {
		m, err := p.ParseSAN(s)
		if err != nil {
			t.Fatalf("ParseSAN(%q): %v", s, err)
		}
		p = p.Apply(m)
	}
	return p
}

func sq(name string) int { return int(name[1]-'1')*8 + int(name[0]-'a') }

func TestEnPassant(t *testing.T) {
	p := play(t, startPosition, "e4", "a6", "e5", "d5")
	if p.EP != sq("d6") {
		t.Fatalf("EP square = %d, want d6", p.EP)
	}
	p = play(t, p, "exd6")
	if p.Board[sq("d6")] != 'P' || p.Board[sq("d5")] != 0 || p.Board[sq("e5")] != 0 {
		t.Error("en passant did not remove the captured pawn correctly")
	}
}

func TestCastling(t *testing.T) {
	p := mustFEN(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")
	p = play(t, p, "O-O")
	if p.Board[sq("g1")] != 'K' || p.Board[sq("f1")] != 'R' || p.WK || p.WQ {
		t.Error("white kingside castling went wrong")
	}
	p = play(t, p, "0-0-0") // zero-style notation
	if p.Board[sq("c8")] != 'k' || p.Board[sq("d8")] != 'r' || p.BK || p.BQ {
		t.Error("black queenside castling went wrong")
	}

	// A rook on f8 covers f1: castling kingside is illegal, queenside is fine.
	p = mustFEN(t, "5r1k/8/8/8/8/8/8/R3K2R w KQ - 0 1")
	if _, err := p.ParseSAN("O-O"); err == nil {
		t.Error("castling through an attacked square should be illegal")
	}
	if _, err := p.ParseSAN("O-O-O"); err != nil {
		t.Errorf("queenside castling should be legal: %v", err)
	}
	// Moving a rook forfeits that side's castling right.
	p = mustFEN(t, "4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1")
	p = play(t, p, "Rh2")
	if p.WK || !p.WQ {
		t.Error("moving the h1 rook should only remove the kingside right")
	}
}

func TestPromotion(t *testing.T) {
	p := mustFEN(t, "8/P6k/8/8/8/8/8/K7 w - - 0 1")
	if _, err := p.ParseSAN("a8"); err == nil || !strings.Contains(err.Error(), "promotion") {
		t.Errorf("expected a promotion error, got %v", err)
	}
	q := play(t, p, "a8=Q")
	if q.Board[sq("a8")] != 'Q' {
		t.Error("a8=Q did not create a queen")
	}
	n := play(t, p, "a8=N")
	if n.Board[sq("a8")] != 'N' {
		t.Error("a8=N did not create a knight")
	}
	if m, err := p.ParseSAN("a8Q"); err != nil || m.Promo != 'Q' {
		t.Errorf("short promotion form a8Q: %v %v", m, err)
	}
}

func TestDisambiguation(t *testing.T) {
	p := mustFEN(t, "4k3/8/8/8/8/R7/8/R3K3 w - - 0 1")
	if _, err := p.ParseSAN("Ra2"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("expected ambiguity error, got %v", err)
	}
	m, err := p.ParseSAN("R1a2")
	if err != nil {
		t.Fatal(err)
	}
	if m.From != sq("a1") {
		t.Error("R1a2 should move the rook from a1")
	}
	if got := p.sanBase(m); got != "R1a2" {
		t.Errorf("sanBase = %q, want R1a2", got)
	}
	// long algebraic input is also accepted
	if m2, err := p.ParseSAN("a3a2"); err != nil || m2.From != sq("a3") {
		t.Errorf("long algebraic a3a2: %v %v", m2, err)
	}
}

func TestIllegalMoves(t *testing.T) {
	for _, s := range []string{"e5", "Nf6", "Ke2", "O-O", "xx", "e9", "Qd4"} {
		if _, err := startPosition.ParseSAN(s); err == nil {
			t.Errorf("%q should not be accepted from the start position", s)
		}
	}
	// pinned piece may not move
	p := mustFEN(t, "4k3/4r3/8/8/8/8/4N3/4K3 w - - 0 1")
	if _, err := p.ParseSAN("Nc3"); err == nil {
		t.Error("a pinned knight must not be allowed to move")
	}
}

func TestMateAndStalemate(t *testing.T) {
	g := &Game{Moves: strings.Fields("f3 e5 g4 Qh4#")}
	r, err := BuildReplay(g)
	if err != nil || r.Err != nil {
		t.Fatal(err, r.Err)
	}
	last := r.Steps[len(r.Steps)-1]
	if !last.Checkmate || last.SAN != "Qh4#" {
		t.Errorf("fool's mate: got %+v", last)
	}

	st := mustFEN(t, "7k/8/6K1/8/8/8/8/5Q2 w - - 0 1")
	next := play(t, st, "Qf7")
	if next.InCheck() || len(next.LegalMoves()) != 0 {
		t.Error("expected stalemate after Qf7")
	}
}

func TestParsePGN(t *testing.T) {
	text := `[Event "Test"]
[White "A \"quoted\" name"]
[Black "B"]
[Result "1-0"]

1. e4 {best by test} e5 2. Nf3 (2. f4 exf4 (2... d5)) 2... Nc6 $1 3. Bb5 ; rest of line
a6 1-0

[Event "Second"]

1.d4 d5 *
`
	games := ParsePGN(text)
	if len(games) != 2 {
		t.Fatalf("got %d games, want 2", len(games))
	}
	g := games[0]
	if got, want := strings.Join(g.Moves, " "), "e4 e5 Nf3 Nc6 Bb5 a6"; got != want {
		t.Errorf("moves = %q, want %q", got, want)
	}
	if g.Outcome() != "1-0" || g.Tag("White") != `A "quoted" name` {
		t.Errorf("headers/result wrong: %+v", g)
	}
	if got, want := strings.Join(games[1].Moves, " "), "d4 d5"; got != want || games[1].Outcome() != "*" {
		t.Errorf("second game wrong: %+v", games[1])
	}

	bare := ParsePGN("e4 e5 Nf3")
	if len(bare) != 1 || len(bare[0].Moves) != 3 {
		t.Errorf("bare move list not parsed: %+v", bare)
	}
}

func TestDemoGame(t *testing.T) {
	games := ParsePGN(demoPGN)
	if len(games) != 1 {
		t.Fatalf("demo has %d games", len(games))
	}
	r, err := BuildReplay(games[0])
	if err != nil {
		t.Fatal(err)
	}
	if r.Err != nil {
		t.Fatalf("demo game failed to replay: %v", r.Err)
	}
	if len(r.Steps) != 33 {
		t.Fatalf("demo has %d plies, want 33", len(r.Steps))
	}
	if last := r.Steps[32]; last.SAN != "Rd8#" || !last.Checkmate {
		t.Errorf("last move = %+v, want Rd8#", last)
	}
	// The moves must round-trip: our generated SAN equals the PGN's.
	for i, s := range r.Steps {
		if s.SAN != games[0].Moves[i] {
			t.Errorf("ply %d: generated %q, PGN has %q", i+1, s.SAN, games[0].Moves[i])
		}
	}
}

func TestReplayStopsAtIllegalMove(t *testing.T) {
	r, err := BuildReplay(&Game{Moves: []string{"e4", "e5", "Qh5", "Nc6", "Qxf7"}})
	if err != nil {
		t.Fatal(err)
	}
	// Qxf7 is legal here (it is Scholar's-mate territory), so use a truly illegal one.
	r, _ = BuildReplay(&Game{Moves: []string{"e4", "e5", "Ke3", "Ke6"}})
	if r.Err == nil || len(r.Steps) != 2 {
		t.Errorf("expected 2 valid steps then an error, got %d steps, err=%v", len(r.Steps), r.Err)
	}
}