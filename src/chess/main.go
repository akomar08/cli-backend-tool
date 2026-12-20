// chessreplay replays a chess game from PGN notation one move at a time.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const demoPGN = `[Event "Paris Opera"]
[Site "Paris FRA"]
[Date "1858.??.??"]
[White "Paul Morphy"]
[Black "Duke of Brunswick and Count Isouard"]
[Result "1-0"]

1. e4 e5 2. Nf3 d6 3. d4 Bg4 4. dxe5 Bxf3 5. Qxf3 dxe5 6. Bc4 Nf6 7. Qb3 Qe7
8. Nc3 c6 9. Bg5 b5 10. Nxb5 cxb5 11. Bxb5+ Nbd7 12. O-O-O Rd8 13. Rxd7 Rxd7
14. Rd1 Qe6 15. Bxd7+ Nxd7 16. Qb8+ Nxb8 17. Rd8# 1-0
`

const helpText = `
Commands (type then press Enter):
  Enter, n      next move
  p             previous move
  f             first position (before any move)
  l             last position
  g N           go to ply N   (g 12w = after White's 12th move, g 12b = after Black's)
  a [delay]     autoplay to the end, e.g. "a 500ms" (default 1s)
  x             flip the board
  m             list all moves (* marks the current one)
  fen           print the FEN of the current position
  ?             this help
  q             quit
`

func usage(w io.Writer) {
	fmt.Fprint(w, `chessreplay - replay a chess game from PGN, one move at a time

Usage:
  chessreplay [flags] game.pgn        replay a PGN file
  chessreplay [flags] -               read PGN from stdin
  chessreplay [flags] -pgn "1. e4 e5 2. Nf3"
  chessreplay -demo                   replay a built-in famous game

Flags:
`)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// App holds the state of one replay session.
type App struct {
	out   io.Writer
	rep   *Replay
	opts  renderOpts
	clear bool
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("chessreplay", flag.ContinueOnError)
	pgnText := fs.String("pgn", "", "PGN text (or just a list of SAN moves) given on the command line")
	gameNo := fs.Int("game", 1, "which game to replay when the file contains several")
	list := fs.Bool("list", false, "list the games in the input and exit")
	demo := fs.Bool("demo", false, "replay the built-in demo game (Morphy's Opera Game)")
	ascii := fs.Bool("ascii", false, "draw pieces as letters instead of Unicode chess symbols")
	colorMode := fs.String("color", "auto", "colour output: auto, always or never")
	flip := fs.Bool("flip", false, "show the board from Black's side")
	noClear := fs.Bool("no-clear", false, "do not clear the screen between moves")
	all := fs.Bool("all", false, "print every position in sequence and exit (no interaction)")
	auto := fs.Duration("auto", 0, "autoplay with this delay between moves, e.g. 800ms (no interaction)")
	startPly := fs.Int("start", 0, "start at this ply (half-move) instead of the beginning")
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { usage(os.Stderr); fs.PrintDefaults() }

	// Allow flags after the file name, e.g. "chessreplay game.pgn -ascii".
	var pos []string
	rest := args
	for {
		if err := fs.Parse(rest); err != nil {
			if err == flag.ErrHelp {
				return 0
			}
			return 2
		}
		if fs.NArg() == 0 {
			break
		}
		pos = append(pos, fs.Arg(0))
		rest = fs.Args()[1:]
	}

	// ---- load PGN text
	var text string
	fromStdin := false
	switch {
	case *demo:
		text = demoPGN
	case *pgnText != "":
		text = *pgnText
	case len(pos) > 0 && pos[0] != "-":
		data, err := os.ReadFile(pos[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		text = string(data)
	case len(pos) > 0 || !isTerminal(os.Stdin):
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		text, fromStdin = string(data), true
	default:
		fs.Usage()
		return 2
	}

	games := ParsePGN(text)
	if len(games) == 0 {
		fmt.Fprintln(os.Stderr, "error: no games found in the input")
		return 1
	}
	if *list {
		for i, g := range games {
			fmt.Printf("%3d  %s vs %s  %s  [%s, %s]  %d plies\n", i+1,
				orDefault(g.Tag("White"), "?"), orDefault(g.Tag("Black"), "?"),
				orDefault(g.Outcome(), "*"), orDefault(g.Tag("Event"), "?"),
				orDefault(g.Tag("Date"), "?"), len(g.Moves))
		}
		return 0
	}
	if *gameNo < 1 || *gameNo > len(games) {
		fmt.Fprintf(os.Stderr, "error: -game %d is out of range (input has %d game(s))\n", *gameNo, len(games))
		return 1
	}
	rep, err := BuildReplay(games[*gameNo-1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	if rep.Err != nil {
		fmt.Fprintf(os.Stderr, "warning: replay stops early: %v\n", rep.Err)
		fmt.Fprintf(os.Stderr, "         (%d of %d moves could be played)\n", len(rep.Steps), len(games[*gameNo-1].Moves))
	}
	if *startPly < 0 || *startPly > len(rep.Steps) {
		fmt.Fprintf(os.Stderr, "error: -start %d is out of range (0..%d)\n", *startPly, len(rep.Steps))
		return 1
	}

	// ---- display options
	useColor := false
	switch *colorMode {
	case "always":
		useColor = true
	case "never":
	case "auto":
		useColor = isTerminal(os.Stdout) && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
	default:
		fmt.Fprintln(os.Stderr, "error: -color must be auto, always or never")
		return 2
	}
	app := &App{
		out:   os.Stdout,
		rep:   rep,
		opts:  renderOpts{ascii: *ascii, color: useColor, flip: *flip},
		clear: isTerminal(os.Stdout) && !*noClear && !*all,
	}

	// ---- non-interactive modes
	if *all || *auto > 0 {
		app.playThrough(*startPly, *auto, *all)
		return 0
	}

	// ---- interactive mode
	var in *bufio.Reader
	if fromStdin {
		// PGN came from stdin, so read keyboard commands from the terminal.
		if tty, err := os.Open("/dev/tty"); err == nil {
			defer tty.Close()
			in = bufio.NewReader(tty)
		}
	} else {
		in = bufio.NewReader(os.Stdin)
	}
	if in == nil {
		fmt.Fprintln(os.Stderr, "note: no terminal available for interactive input; printing all positions")
		app.clear = false
		app.playThrough(*startPly, 0, true)
		return 0
	}
	app.interactive(in, *startPly)
	return 0
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func known(v string) bool { return strings.Trim(v, "?.- ") != "" }

func (a *App) header() string {
	g := a.rep.Game
	name := func(key, fallback string) string {
		n := fallback
		if v := g.Tag(key); known(v) {
			n = v
		}
		if e := g.Tag(key + "Elo"); known(e) {
			n += " (" + e + ")"
		}
		return n
	}
	var sb strings.Builder
	line := fmt.Sprintf("%s (White)  vs  %s (Black)", name("White", "White"), name("Black", "Black"))
	if a.opts.color {
		line = bold + line + reset
	}
	sb.WriteString(line + "\n")
	var meta []string
	for _, k := range []string{"Event", "Site", "Date"} {
		if v := g.Tag(k); known(v) {
			meta = append(meta, strings.TrimRight(v, "?.-"))
		}
	}
	if len(meta) > 0 {
		sb.WriteString(strings.Join(meta, " · ") + "\n")
	}
	sb.WriteString("\n")
	return sb.String()
}

func resultText(res string) string {
	switch res {
	case "1-0":
		return "1-0, White wins"
	case "0-1":
		return "0-1, Black wins"
	case "1/2-1/2":
		return "1/2-1/2, draw"
	}
	return ""
}

func (a *App) status(i int) string {
	r := a.rep
	n := len(r.Steps)
	var sb strings.Builder
	sb.WriteString("\n")
	if i == 0 {
		if r.Game.Tag("FEN") != "" {
			sb.WriteString("Starting position (from FEN)\n")
		} else {
			sb.WriteString("Starting position\n")
		}
	} else {
		st := r.Steps[i-1]
		label := st.Label()
		if a.opts.color {
			label = bold + label + reset
		}
		sb.WriteString("Move: " + label)
		switch {
		case st.Checkmate:
			sb.WriteString("   Checkmate!")
		case st.Check:
			sb.WriteString("   Check!")
		case st.Stalemate:
			sb.WriteString("   Stalemate.")
		}
		sb.WriteString("\n")
	}
	pos := r.PosAt(i)
	if i < n {
		side := "Black"
		if pos.WhiteMove {
			side = "White"
		}
		fmt.Fprintf(&sb, "%s to move\n", side)
	}
	fmt.Fprintf(&sb, "Ply %d of %d\n", i, n)
	if i == n {
		switch {
		case r.Err != nil:
			fmt.Fprintf(&sb, "Replay stopped: %v\n", r.Err)
		case resultText(r.Game.Outcome()) != "":
			fmt.Fprintf(&sb, "Game over: %s\n", resultText(r.Game.Outcome()))
		}
	}
	return sb.String()
}

func (a *App) show(i int) {
	var sb strings.Builder
	if a.clear {
		sb.WriteString("\x1b[H\x1b[2J")
	}
	sb.WriteString(a.header())
	pos := a.rep.PosAt(i)
	var last *Move
	if i > 0 {
		m := a.rep.Steps[i-1].Move
		last = &m
	}
	sb.WriteString(renderBoard(&pos, last, a.opts))
	sb.WriteString(a.status(i))
	io.WriteString(a.out, sb.String())
}

// playThrough prints positions from ply start to the end without prompting.
func (a *App) playThrough(start int, delay time.Duration, separate bool) {
	n := len(a.rep.Steps)
	for i := start; i <= n; i++ {
		a.show(i)
		if separate && i < n {
			fmt.Fprintln(a.out)
		}
		if delay > 0 && i < n {
			time.Sleep(delay)
		}
	}
}

func (a *App) parseGoto(arg string) (int, error) {
	n := len(a.rep.Steps)
	if v, err := strconv.Atoi(arg); err == nil {
		if v < 0 || v > n {
			return 0, fmt.Errorf("ply must be between 0 and %d", n)
		}
		return v, nil
	}
	if len(arg) > 1 && (strings.HasSuffix(arg, "w") || strings.HasSuffix(arg, "b")) {
		if num, err := strconv.Atoi(arg[:len(arg)-1]); err == nil {
			white := strings.HasSuffix(arg, "w")
			for i, s := range a.rep.Steps {
				if s.Number == num && s.White == white {
					return i + 1, nil
				}
			}
			return 0, fmt.Errorf("no such move in this game: %s", arg)
		}
	}
	return 0, fmt.Errorf("usage: g N | g 12w | g 12b")
}

func (a *App) interactive(in *bufio.Reader, i int) {
	n := len(a.rep.Steps)
	say := func(format string, args ...any) { fmt.Fprintf(a.out, format+"\n", args...) }
	a.show(i)
	for {
		fmt.Fprint(a.out, "\n[Enter]=next  p=prev  f=first  l=last  g N=goto  a=auto  x=flip  m=moves  ?=help  q=quit > ")
		line, err := in.ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			fmt.Fprintln(a.out)
			return
		}
		f := strings.Fields(strings.ToLower(line))
		cmd := ""
		if len(f) > 0 {
			cmd = f[0]
		}
		switch cmd {
		case "", "n", "next", "+", ".", "\x1b[c":
			if i >= n {
				say("Already at the end of the game.")
				continue
			}
			i++
			a.show(i)
		case "p", "prev", "b", "back", "-", ",", "\x1b[d":
			if i == 0 {
				say("Already at the start of the game.")
				continue
			}
			i--
			a.show(i)
		case "f", "first", "start", "s":
			i = 0
			a.show(i)
		case "l", "last", "end", "e":
			i = n
			a.show(i)
		case "g", "goto":
			if len(f) < 2 {
				say("usage: g N | g 12w | g 12b")
				continue
			}
			t, err := a.parseGoto(f[1])
			if err != nil {
				say("%v", err)
				continue
			}
			i = t
			a.show(i)
		case "a", "auto":
			delay := time.Second
			if len(f) > 1 {
				if d, err := time.ParseDuration(f[1]); err == nil {
					delay = d
				} else if ms, err := strconv.Atoi(f[1]); err == nil {
					delay = time.Duration(ms) * time.Millisecond
				}
			}
			if i >= n {
				say("Already at the end of the game.")
				continue
			}
			say("Autoplaying (Ctrl-C to stop)...")
			for i < n {
				time.Sleep(delay)
				i++
				a.show(i)
			}
		case "x", "flip":
			a.opts.flip = !a.opts.flip
			a.show(i)
		case "m", "moves":
			fmt.Fprintln(a.out)
			io.WriteString(a.out, movesList(a.rep, i))
		case "fen":
			p := a.rep.PosAt(i)
			say("%s", p.FEN())
		case "?", "h", "help":
			io.WriteString(a.out, helpText)
		case "q", "quit", "exit":
			return
		default:
			say("Unknown command %q. Type ? for help.", cmd)
		}
	}
}