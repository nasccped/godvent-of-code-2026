package solves

import (
	"iter"
	"slices"
	"strconv"
)

// Type for d1 solve (id counting). This is required since we need to store the id value + it's
// counting to latter sort and calculates the result.
type d1IdCountPair struct {
	id    string
	count int
}

// Returns an slice of ints meaning the counts of ids (proposed by day 1). Since the id it must be
// sorted by count value, a simple map[string]int doesn't solves the problem.
func getIdCountPairs(lines iter.Seq[string], ascending bool) []d1IdCountPair {
	var ids = map[string]int{}
	var length int = 0
	var sortMode func(l, r d1IdCountPair) int

	sortMode = func(l, r d1IdCountPair) int {
		if ascending {
			return l.count - r.count
		} else {
			return r.count - l.count
		}
	}

	for line := range lines {
		ids[line]++
		length++
	}

	idCounting := make([]d1IdCountPair, 0, length)

	for id, count := range ids {
		idCounting = append(idCounting, d1IdCountPair{id, count})
	}

	slices.SortFunc(idCounting, sortMode)

	return idCounting
}

// Placeholder for day solve (since both solves for part 1 and 2 looks kinda similar).
func d1Placeholder(input string, ascending bool) int64 {
	lines := stringLines(input)
	idcs := getIdCountPairs(lines, ascending)

	nums := sliceMap(idcs[:3], func(idc d1IdCountPair) int64 {
		num, _ := strconv.Atoi(idc.id)
		return int64(num)
	})

	return seqMul(slices.Values(nums))
}

func d1s1(input string) int64 {
	return d1Placeholder(input, false)
}

func d1s2(input string) int64 {
	return d1Placeholder(input, true)
}
