package solves

import (
	"iter"
	"strings"
)

// Interface for any kind of number-like type.
type number interface {
	~int | ~int64 | ~float64
}

// Returns a iterable sequence of s string where each item refers to a line (uses the "\n" as
// separator).
func stringLines(s string) iter.Seq[string] {
	return strings.SplitSeq(s, "\n")
}

// Converts a slice of T to a slice of U by using a mapper function. Analogous to Rust's 'map'.
func sliceMap[T any, U any](s []T, mapper func(T) U) []U {
	result := make([]U, 0, len(s))

	for _, item := range s {
		result = append(result, mapper(item))
	}

	return result
}

// Multiplies all the items within the s sequence. The base value of multiplying is done with a 'T'
// casting of '1'.
func seqMul[T number](s iter.Seq[T]) T {
	result := T(1)

	for item := range s {
		result *= item
	}

	return result
}
