# chessreplay

A command-line tool that replays a chess game from PGN notation one move at a
time. Written in Go with no dependencies.

Every move is checked against the full rules of chess (check, pins, castling,
en passant, promotion), so a typo or an impossible move in the notation is
reported instead of silently showing a wrong board.

## Build and run

```
go build -o chessreplay .
./chessreplay sample.pgn          # step through a game
./chessreplay -demo               # built-in game (Morphy's Opera Game)
./chessreplay -pgn "1. e4 e5 2. Nf3 Nc6 3. Bb5 a6"
cat game.pgn | ./chessreplay -    # PGN on stdin, keys from the terminal
```

## Controls

Type a command and press Enter:

| Command    | Action                                                     |
|------------|------------------------------------------------------------|
| Enter, `n` | next move                                                  |
| `p`        | previous move                                              |
| `f` / `l`  | first / last position                                      |
| `g N`      | jump to ply N (`g 12w` = after White's 12th move, `g 12b`) |
| `a [ms]`   | autoplay to the end, e.g. `a 500ms`                        |
| `x`        | flip the board                                             |
| `m`        | list all moves, `*` marks the current one                  |
| `fen`      | print the FEN of the current position                      |
| `?`, `q`   | help, quit                                                 |

## Flags

```
-pgn string     PGN text (or just a list of SAN moves)
-demo           replay the built-in demo game
-game N         pick game N when a file holds several (default 1)
-list           list the games in the input and exit
-start N        start at ply N
-auto 800ms     autoplay with a delay, no interaction
-all            print every position in sequence, no interaction
-ascii          letters instead of Unicode chess symbols
-color MODE     auto | always | never
-flip           view from Black's side
-no-clear       don't clear the screen between moves
```

If the Unicode pieces look odd in your terminal (some render the black pawn as
an emoji), use `-ascii`.

## Notation support

- Standard PGN headers, `{comments}`, `; line comments`, `(variations)` (skipped),
  `$NAG` codes, `1.` and `1...` move numbers, and `1-0 0-1 1/2-1/2 *` results
- Multiple games per file
- A `[FEN "..."]` header sets up a non-standard starting position
- A bare list of moves with no headers
- Check/mate marks and `!?` annotations are ignored on input; the displayed
  moves are regenerated in canonical SAN with correct `+`/`#`
- Long algebraic (`e2e4`, `Ng1-f3`) and `0-0` style castling are also accepted

## Tests

```
go test ./...
```

The move generator is verified with perft node counts on the standard
reference positions, plus tests for castling, en passant, promotion,
disambiguation, mate/stalemate, and the PGN parser.