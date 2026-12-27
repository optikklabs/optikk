package dsl

import (
	"regexp"
	"strconv"
	"strings"
)

// Keep millisecond wire values small enough to distinguish adjacent nanoseconds.
const maxDurationNs int64 = 1<<52 - 1

var decimalMs = regexp.MustCompile("^[0-9]+([.][0-9]{1,6})?$")

func durationNs(value string) (int64, bool) {
	if !decimalMs.MatchString(value) {
		return 0, false
	}
	whole, fraction, _ := strings.Cut(value, ".")
	ns, err := strconv.ParseInt(whole+fraction+strings.Repeat("0", 6-len(fraction)), 10, 64)
	return ns, err == nil && ns <= maxDurationNs
}

type durationBounds struct{ lower, upper *int64 }

func (b *durationBounds) add(f Filter) bool {
	ns, ok := durationNs(f.Value)
	if !ok {
		return false
	}
	if f.Op == OpGt {
		ns++
	}
	if f.Op == OpLt {
		ns--
	}
	if ns < 0 || ns > maxDurationNs {
		return false
	}
	switch f.Op {
	case OpEq, OpGt, OpGte:
		if b.lower == nil || ns > *b.lower {
			b.lower = &ns
		}
	case OpLt, OpLte:
	default:
		return false
	}
	if f.Op == OpEq || f.Op == OpLt || f.Op == OpLte {
		if b.upper == nil || ns < *b.upper {
			b.upper = &ns
		}
	}
	return b.lower == nil || b.upper == nil || *b.lower <= *b.upper
}

func (b durationBounds) milliseconds() (lo, hi *float64) {
	if b.lower != nil {
		lo = new(float64(*b.lower) / 1e6)
	}
	if b.upper != nil {
		hi = new(float64(*b.upper) / 1e6)
	}
	return lo, hi
}
