// Package dsl implements a Datadog-style query DSL parser for the optikk CLI.
// It is a faithful Go port of the TypeScript tokenizer and parser used by the
// web UI (web/src/shared/search/dsl/).
package dsl

import "strings"

var literalEscapes = strings.NewReplacer("\\\\", "\\", "\\\"", "\"", "\\ ", " ", "\\*", "*", "\\(", "(", "\\)", ")")

func unescapeLiteral(s string) string { return literalEscapes.Replace(s) }

// TokenKind classifies a DSL token.
type TokenKind string

const (
	TokenBare   TokenKind = "bare"
	TokenQuoted TokenKind = "quoted"
	TokenKV     TokenKind = "kv"
)

// Token is a single parsed element from a DSL input string.
type Token struct {
	Invalid bool
	Kind    TokenKind
	Offset  int
	Length  int
	Raw     string
	Key     string // populated for KV tokens
	Value   string // populated for KV and Quoted tokens
}

// Tokenize splits a DSL input string into tokens. This is a 1:1 Go port of
// web/src/shared/search/dsl/tokenizeDsl.ts.
func Tokenize(input string) []Token {
	var out []Token
	i := 0
	for i < len(input) {
		ch := input[i]
		if ch == ' ' || ch == '\t' {
			i++
			continue
		}
		if ch == '"' {
			i = readQuoted(input, i, &out)
			continue
		}
		i = readBareOrKV(input, i, &out)
	}
	return out
}

func readQuoted(input string, start int, out *[]Token) int {
	j := start + 1
	for j < len(input) && input[j] != '"' {
		if input[j] == '\\' && j+1 < len(input) {
			j++
		}
		j++
	}
	endIncl := j
	if j < len(input) {
		endIncl = j + 1
	}
	*out = append(*out, Token{
		Kind: TokenQuoted, Invalid: j == len(input),
		Offset: start,
		Length: endIncl - start,
		Raw:    input[start:endIncl],
		Value:  unescapeLiteral(input[start+1 : j]),
	})
	return endIncl
}

func readBareOrKV(input string, start int, out *[]Token) int {
	j := start
	colonAt := -1
	inParens, inQuotes, invalid := false, false, false
	for j < len(input) {
		c := input[j]
		if c == '\\' && j+1 < len(input) {
			j += 2
			continue
		}
		if c == '/' && colonAt >= 0 && j == colonAt+1 {
			if end := regexEnd(input, j); end > j {
				j = end
				continue
			}
		}
		if c == '"' {
			inQuotes = !inQuotes
		}
		if inQuotes {
			j++
			continue
		}
		if (c == ' ' || c == '\t') && !inParens {
			break
		}
		if c == '(' {
			invalid = invalid || inParens
			inParens = true
		} else if c == ')' {
			invalid = invalid || !inParens
			inParens = false
		} else if c == ':' && colonAt == -1 {
			colonAt = j
		}
		j++
	}
	raw := input[start:j]
	if colonAt > start {
		key := input[start:colonAt]
		value := input[colonAt+1 : j]
		*out = append(*out, Token{Invalid: invalid || inQuotes || inParens, Kind: TokenKV, Offset: start, Length: j - start, Raw: raw, Key: key, Value: value})
	} else {
		*out = append(*out, Token{Kind: TokenBare, Offset: start, Length: j - start, Raw: raw})
	}
	return j
}

// An unpaired slash may start a literal path such as /health.
func regexEnd(input string, start int) int {
	for i := start + 1; i < len(input); i++ {
		if input[i] == '\\' {
			i++
			continue
		}
		if input[i] == '/' {
			if i+1 == len(input) || input[i+1] == ' ' || input[i+1] == '\t' {
				return i + 1
			}
			return -1
		}
	}
	return -1
}
