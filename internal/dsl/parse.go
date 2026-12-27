package dsl

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// FilterOp is the operator for a parsed filter.
type FilterOp string

const (
	OpEq          FilterOp = "eq"
	OpNeq         FilterOp = "neq"
	OpContains    FilterOp = "contains"
	OpNotContains FilterOp = "not_contains"
	OpRegex       FilterOp = "regex"
	OpIn          FilterOp = "in"
	OpNotIn       FilterOp = "not_in"
	OpGt          FilterOp = "gt"
	OpGte         FilterOp = "gte"
	OpLt          FilterOp = "lt"
	OpLte         FilterOp = "lte"
	OpExists      FilterOp = "exists"
	OpNotExists   FilterOp = "not_exists"
)

// Filter is a single parsed DSL filter (e.g. service:api → {Field:"service", Op:"eq", Value:"api"}).
type Filter struct {
	Field string
	Op    FilterOp
	Value string
}

// ParseError describes a problem at a specific offset in the DSL input.
type ParseError struct {
	Offset  int
	Length  int
	Message string
}

// ParseResult contains the parsed filters and any errors.
type ParseResult struct {
	Filters []Filter
	Errors  []ParseError
}

// Parse converts a Datadog-style DSL string into filters. Mirrors
// web/src/shared/search/dsl/parseDsl.ts.
func Parse(input string, fields []KnownField) ParseResult {
	var result ParseResult
	for _, tok := range Tokenize(input) {
		switch tok.Kind {
		case TokenBare:
			handleBare(tok, &result)
		case TokenQuoted:
			handleQuoted(tok, &result)
		case TokenKV:
			handleKV(tok, &result, fields)
		}
	}
	return result
}

func handleBare(tok Token, r *ParseResult) {
	if tok.Raw == "" {
		return
	}
	r.Filters = append(r.Filters, Filter{Field: "search", Op: OpContains, Value: tok.Raw})
}

func handleQuoted(tok Token, r *ParseResult) {
	if tok.Value == "" {
		return
	}
	r.Filters = append(r.Filters, Filter{Field: "search", Op: OpContains, Value: tok.Value})
}

func handleKV(tok Token, r *ParseResult, fields []KnownField) {
	keyRaw := tok.Key
	valueRaw := tok.Value
	negate := strings.HasPrefix(keyRaw, "-")
	key := keyRaw
	if negate {
		key = keyRaw[1:]
	}
	if key == "" || valueRaw == "" {
		r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Empty field or value"})
		return
	}
	if !isValidField(key, fields) {
		r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Unknown field \"" + key + "\""})
		return
	}
	if valueRaw == "*" {
		if !strings.HasPrefix(key, "@") {
			r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "The :* exists operator only works on @attributes"})
			return
		}
		op := OpExists
		if negate {
			op = OpNotExists
		}
		r.Filters = append(r.Filters, Filter{Field: key, Op: op, Value: ""})
		return
	}
	parsed, parseErr := parseValue(valueRaw)
	if parseErr != "" {
		r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: parseErr})
		return
	}
	op := effectiveOp(parsed.op, negate)
	if (negate && parsed.op != OpEq && parsed.op != OpIn) || !strings.HasPrefix(key, "@") && !validScalar(key, op, parsed.value, negate) {
		r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Invalid value or unsupported operator for " + key})
		return
	}
	if strings.HasPrefix(key, "@") && !isValidAttrOp(op) {
		r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Operator \"" + string(op) + "\" not supported on \"" + key + "\" — supported: eq/neq/contains/regex/gt/gte/lt/lte/exists/not_exists"})
		return
	}
	r.Filters = append(r.Filters, Filter{Field: key, Op: op, Value: parsed.value})
}

type parsedValue struct {
	op    FilterOp
	value string
}

func parseValue(raw string) (*parsedValue, string) {
	if len(raw) >= 2 && strings.HasPrefix(raw, `"`) && strings.HasSuffix(raw, `"`) {
		inner := raw[1 : len(raw)-1]
		if inner == "" {
			return nil, "Could not parse value"
		}
		return &parsedValue{op: OpEq, value: inner}, ""
	}
	if cmp := parseComparison(raw); cmp != nil {
		return cmp, ""
	}
	if strings.HasPrefix(raw, "(") && strings.HasSuffix(raw, ")") {
		inner := raw[1 : len(raw)-1]
		// Split on " OR " (case-insensitive).
		parts := splitOR(inner)
		if len(parts) == 0 {
			return nil, "Could not parse value"
		}
		return &parsedValue{op: OpIn, value: strings.Join(parts, ",")}, ""
	}
	if len(raw) > 2 && strings.HasPrefix(raw, "*") && strings.HasSuffix(raw, "*") {
		return &parsedValue{op: OpContains, value: raw[1 : len(raw)-1]}, ""
	}
	if len(raw) > 2 && strings.HasPrefix(raw, "/") && strings.HasSuffix(raw, "/") {
		pattern := strings.ReplaceAll(raw[1:len(raw)-1], `\/`, `/`)
		if _, err := regexp.Compile(pattern); err != nil {
			return nil, "Invalid regex pattern: " + err.Error()
		}
		return &parsedValue{op: OpRegex, value: pattern}, ""
	}
	return &parsedValue{op: OpEq, value: raw}, ""
}

func parseComparison(raw string) *parsedValue {
	if strings.HasPrefix(raw, ">=") {
		return &parsedValue{op: OpGte, value: raw[2:]}
	}
	if strings.HasPrefix(raw, "<=") {
		return &parsedValue{op: OpLte, value: raw[2:]}
	}
	if strings.HasPrefix(raw, ">") {
		return &parsedValue{op: OpGt, value: raw[1:]}
	}
	if strings.HasPrefix(raw, "<") {
		return &parsedValue{op: OpLt, value: raw[1:]}
	}
	return nil
}

func effectiveOp(op FilterOp, negate bool) FilterOp {
	if !negate {
		return op
	}
	switch op {
	case OpEq:
		return OpNeq
	case OpIn:
		return OpNotIn
	case OpContains:
		return OpNotContains
	default:
		return op
	}
}

func isValidAttrOp(op FilterOp) bool {
	switch op {
	case OpEq, OpNeq, OpContains, OpRegex, OpGt, OpGte, OpLt, OpLte, OpExists, OpNotExists:
		return true
	default:
		return false
	}
}

func isValidField(key string, fields []KnownField) bool {
	// Custom attribute fields start with @.
	if strings.HasPrefix(key, "@") {
		return len(key) > 1
	}
	return FindKnownField(key, fields) != nil
}

// splitOR splits on " OR " (case-insensitive), trims, and drops empty parts.
func splitOR(s string) []string {
	// Use a case-insensitive split.
	var parts []string
	remaining := s
	for {
		idx := indexOR(remaining)
		if idx < 0 {
			p := strings.TrimSpace(remaining)
			if p != "" {
				parts = append(parts, p)
			}
			break
		}
		p := strings.TrimSpace(remaining[:idx])
		if p != "" {
			parts = append(parts, p)
		}
		remaining = remaining[idx+4:] // len(" OR ") == 4
	}
	return parts
}

func indexOR(s string) int {
	lower := strings.ToLower(s)
	return strings.Index(lower, " or ")
}

func validScalar(key string, op FilterOp, value string, negate bool) bool {
	switch key {
	case "duration_ms":
		n, err := strconv.ParseFloat(value, 64)
		ns := n * 1e6
		return !negate && (op == OpEq || op == OpGt || op == OpGte || op == OpLt || op == OpLte) && err == nil && ns >= 0 && ns < 1<<53 && !(op == OpGt && ns == 1<<53-1) && math.Trunc(ns) == ns && !(op == OpLt && ns == 0)
	case "has_error":
		return (op == OpEq || op == OpNeq) && (strings.EqualFold(value, "true") || strings.EqualFold(value, "false") || value == "1" || value == "0")
	case "service", "status", "host", "severity_text":
		return op == OpEq || op == OpIn || op == OpNeq || op == OpNotIn
	case "trace_id", "span_id", "body":
		return op == OpEq
	default:
		return op == OpEq || op == OpIn
	}
}
