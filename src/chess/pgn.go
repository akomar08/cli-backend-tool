package main

import "strings"

// Tag is one PGN header pair such as [White "Kasparov, Garry"].
type Tag struct{ Key, Value string }

// Game is a parsed PGN game: headers plus the raw SAN move tokens.
type Game struct {
	Tags   []Tag
	Moves  []string
	Result string // result token from the movetext, if present
}

// Tag returns the value of a header, or "".
func (g *Game) Tag(key string) string {
	for _, t := range g.Tags {
		if t.Key == key {
			return t.Value
		}
	}
	return ""
}

// Outcome returns the game result from the movetext or the Result header.
func (g *Game) Outcome() string {
	if g.Result != "" {
		return g.Result
	}
	return g.Tag("Result")
}

func skipLine(s string, i int) int {
	j := strings.IndexByte(s[i:], '\n')
	if j < 0 {
		return len(s)
	}
	return i + j + 1
}

func skipBrace(s string, i int) int {
	j := strings.IndexByte(s[i:], '}')
	if j < 0 {
		return len(s)
	}
	return i + j + 1
}

// skipVariation skips a (possibly nested) parenthesised variation.
func skipVariation(s string, i int) int {
	depth := 0
	for i < len(s) {
		switch s[i] {
		case '(':
			depth++
			i++
		case ')':
			depth--
			i++
			if depth == 0 {
				return i
			}
		case '{':
			i = skipBrace(s, i)
		case ';':
			i = skipLine(s, i)
		default:
			i++
		}
	}
	return i
}

func parseTag(s string, i int) (key, val string, next int) {
	n := len(s)
	j := i + 1
	for j < n && s[j] != ' ' && s[j] != '\t' && s[j] != '"' && s[j] != ']' && s[j] != '\n' {
		j++
	}
	key = s[i+1 : j]
	for j < n && (s[j] == ' ' || s[j] == '\t') {
		j++
	}
	if j < n && s[j] == '"' {
		j++
		var sb strings.Builder
		for j < n && s[j] != '"' {
			if s[j] == '\\' && j+1 < n {
				j++
			}
			sb.WriteByte(s[j])
			j++
		}
		val = sb.String()
		j++
	}
	for j < n && s[j] != ']' && s[j] != '\n' {
		j++
	}
	if j < n && s[j] == ']' {
		j++
	}
	if j > n {
		j = n
	}
	return key, val, j
}

// ParsePGN reads every game in text. It copes with comments, variations,
// NAGs, move numbers (1. and 1...), and also with a bare list of moves that has
// no headers at all.
func ParsePGN(text string) []*Game {
	text = strings.TrimPrefix(text, "\ufeff")
	var games []*Game
	var cur *Game
	flush := func() {
		if cur != nil && (len(cur.Tags) > 0 || len(cur.Moves) > 0 || cur.Result != "") {
			games = append(games, cur)
		}
		cur = nil
	}
	ensure := func() {
		if cur == nil {
			cur = &Game{}
		}
	}

	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		case c == '%' && (i == 0 || text[i-1] == '\n'):
			i = skipLine(text, i)
		case c == ';':
			i = skipLine(text, i)
		case c == '{':
			i = skipBrace(text, i)
		case c == '(':
			i = skipVariation(text, i)
		case c == '[':
			key, val, next := parseTag(text, i)
			i = next
			if key == "" {
				continue
			}
			if cur != nil && (len(cur.Moves) > 0 || cur.Result != "") {
				flush()
			}
			ensure()
			cur.Tags = append(cur.Tags, Tag{key, val})
		case c == '$':
			i++
			for i < n && text[i] >= '0' && text[i] <= '9' {
				i++
			}
		default:
			j := i
			for j < n && !strings.ContainsRune(" \t\r\n{;()[", rune(text[j])) {
				j++
			}
			if j == i { // stray ')' or similar
				i++
				continue
			}
			tok := text[i:j]
			i = j
			switch tok {
			case "1-0", "0-1", "1/2-1/2", "*":
				ensure()
				cur.Result = tok
				flush()
				continue
			case "e.p.":
				continue
			}
			// Strip a leading move number such as "12." or "12...".
			k := 0
			for k < len(tok) && tok[k] >= '0' && tok[k] <= '9' {
				k++
			}
			if k == len(tok) {
				continue // bare number
			}
			if k > 0 && tok[k] == '.' {
				tok = tok[k:]
			}
			tok = strings.TrimLeft(tok, ".")
			if tok == "" {
				continue
			}
			ensure()
			cur.Moves = append(cur.Moves, tok)
		}
	}
	flush()
	return games
}