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
	OpEq        FilterOp = "eq"
	OpNeq       FilterOp = "neq"
	OpContains  FilterOp = "contains"
	OpRegex     FilterOp = "regex"
	OpIn        FilterOp = "in"
	OpNotIn     FilterOp = "not_in"
	OpGt        FilterOp = "gt"
	OpGte       FilterOp = "gte"
	OpLt        FilterOp = "lt"
	OpLte       FilterOp = "lte"
	OpExists    FilterOp = "exists"
	OpNotExists FilterOp = "not_exists"
)

// Filter is a single parsed DSL filter (e.g. service:api → {Field:"service", Op:"eq", Value:"api"}).
type Filter struct {
	Field  string
	Op     FilterOp
	Value  string
	Values []string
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
	var bounds durationBounds
	singles := map[string]string{}
	for _, tok := range Tokenize(input) {
		if tok.Invalid {
			result.Errors = append(result.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Unclosed or unmatched delimiter"})
			continue
		}
		switch tok.Kind {
		case TokenBare:
			handleBare(tok, &result)
		case TokenQuoted:
			handleQuoted(tok, &result)
		case TokenKV:
			before := len(result.Filters)
			handleKV(tok, &result, fields)
			if len(result.Filters) > before {
				f := result.Filters[before]
				switch f.Field {
				case "has_error", "trace_id", "span_id":
					value := f.Value
					if f.Field == "has_error" {
						value = strconv.FormatBool(boolValue(f))
					}
					if prior, ok := singles[f.Field]; ok {
						result.Filters = result.Filters[:before]
						if prior != value {
							result.Errors = append(result.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Conflicting " + f.Field})
						}
						continue
					}
					singles[f.Field] = value
				}
				if f.Field == "duration_ms" && !bounds.add(f) {
					result.Filters = result.Filters[:before]
					result.Errors = append(result.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Invalid or conflicting duration bounds"})
				}
			}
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
	if (negate && parsed.op != OpEq && parsed.op != OpIn) || !strings.HasPrefix(key, "@") && !validScalar(FindKnownField(key, fields).policy, op, parsed.value, negate) {
		r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Invalid value or unsupported operator for " + key})
		return
	}
	if strings.HasPrefix(key, "@") && (op == OpLt || op == OpLte || op == OpGt || op == OpGte) {
		v, err := strconv.ParseFloat(parsed.value, 64)
		if !decimalNumber.MatchString(parsed.value) || err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Attribute comparison requires a finite number"})
			return
		}
	}
	if strings.HasPrefix(key, "@") && !isValidAttrOp(op) {
		r.Errors = append(r.Errors, ParseError{Offset: tok.Offset, Length: tok.Length, Message: "Operator \"" + string(op) + "\" not supported on \"" + key + "\" — supported: eq/neq/contains/regex/gt/gte/lt/lte/exists/not_exists"})
		return
	}
	r.Filters = append(r.Filters, Filter{Field: key, Op: op, Value: parsed.value, Values: parsed.values})
}

type parsedValue struct {
	op     FilterOp
	value  string
	values []string
}

func parseValue(raw string) (*parsedValue, string) {
	if len(raw) >= 2 && strings.HasPrefix(raw, `"`) && strings.HasSuffix(raw, `"`) {
		inner := unescapeLiteral(raw[1 : len(raw)-1])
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
		return &parsedValue{op: OpIn, value: strings.Join(parts, ","), values: parts}, ""
	}
	if len(raw) > 2 && strings.HasPrefix(raw, "*") && strings.HasSuffix(raw, "*") {
		return &parsedValue{op: OpContains, value: unescapeLiteral(raw[1 : len(raw)-1])}, ""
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
	var parts []string
	quoted := false
	start := 0
	for i := 0; i <= len(s); i++ {
		if i < len(s) && s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if i < len(s) && s[i] == '"' {
			quoted = !quoted
			continue
		}
		if i < len(s) && (quoted || i+4 > len(s) || !strings.EqualFold(s[i:i+4], " OR ")) {
			continue
		}
		part := strings.TrimSpace(s[start:i])
		if len(part) >= 2 && part[0] == '"' && part[len(part)-1] == '"' {
			part = unescapeLiteral(part[1 : len(part)-1])
		}
		if part == "" || quoted {
			return nil
		}
		parts = append(parts, part)
		i += 3
		start = i + 1
	}
	return parts
}

var decimalNumber = regexp.MustCompile("^[+-]?([0-9]+([.][0-9]*)?|[.][0-9]+)([eE][+-]?[0-9]+)?$")

func boolValue(f Filter) bool {
	return (strings.EqualFold(f.Value, "true") || f.Value == "1") != (f.Op == OpNeq)
}

func validScalar(policy fieldPolicy, op FilterOp, value string, negate bool) bool {
	switch policy {
	case duration:
		return !negate
	case boolean:
		return (op == OpEq || op == OpNeq) && (strings.EqualFold(value, "true") || strings.EqualFold(value, "false") || value == "1" || value == "0")
	case excludable:
		return op == OpEq || op == OpIn || op == OpNeq || op == OpNotIn
	case exact:
		return op == OpEq
	default:
		return op == OpEq || op == OpIn
	}
}
