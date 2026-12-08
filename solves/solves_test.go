package solves

import (
	"fmt"
	"testing"
)

// Expected values for testing cases.
type testExpects struct {

	// Day solve index (1 based).
	index int

	// Solve attached to this testing entry.
	solve Solve

	// Expected values for samples
	sample1, sample2 int64

	// Expected values for full inputs.
	full1, full2 int64
}

// Creates a new testExpects instance to run testing properly.
func newTestExpects(i int) testExpects {
	return testExpects{index: i, solve: newSolve("../", i-1)}
}

// Set the expected outputs for sample inputs.
func (te *testExpects) setupSampleExpectations(s1, s2 int64) *testExpects {
	te.sample1, te.sample2 = s1, s2
	return te
}

// Set the expected outputs for full inputs.
func (te *testExpects) setupFullExpectations(f1, f2 int64) *testExpects {
	te.full1, te.full2 = f1, f2
	return te
}

// Runs the test expected fields.
func (te *testExpects) runTests(tester *testing.T) {

	// Local type for function testing.
	type funcFields struct {

		// Name of the function being run (sample or full).
		name string

		// Function to be ran.
		f func(string) int64

		// Function input pointer.
		input *string

		// Output value that is expected.
		expectedValue int64
	}

	var (
		// Short-hand for funcField generating
		genFuncFields func(string, func(string) int64, *string, int64) funcFields

		// Function callback where te testing actually occurs.
		funcFieldsCallback func(int, *funcFields)
	)

	genFuncFields = func(name string, f func(string) int64, input *string, expected int64) funcFields {
		return funcFields{name, f, input, expected}
	}

	funcFieldsCallback = func(ind int, ff *funcFields) {
		partNumber := (ind % 2) + 1
		ffString := fmt.Sprintf("Part %d solve from Day %d", partNumber, te.index)

		if ff.f == nil {
			tester.Errorf("%s is nil", ffString)
			return
		}

		if got := ff.f(*ff.input); got != ff.expectedValue {
			var extra string
			if ff.expectedValue == 0 {
				extra = " (expected value maybe not initialized)"
			}
			tester.Errorf("%s failed. %s solving Got %d when %d was expected%s", ffString, ff.name, got, ff.expectedValue, extra)
		}
	}

	fFields := []funcFields{
		genFuncFields("Sample", te.solve.solve1, &te.solve.inputSample, te.sample1),
		genFuncFields("Full", te.solve.solve1, &te.solve.inputFull, te.full1),
		genFuncFields("Sample", te.solve.solve2, &te.solve.inputSample, te.sample2),
		genFuncFields("Full", te.solve.solve2, &te.solve.inputFull, te.full2),
	}

	for i, ff := range fFields {
		funcFieldsCallback(i, &ff)
	}
}

func TestD1(t *testing.T) {
	te := newTestExpects(1)
	te.setupSampleExpectations(186276, 193050).setupFullExpectations(392977760, 93999312)
	te.runTests(t)
}

func TestD2(t *testing.T) {
	te := newTestExpects(2)
	te.setupSampleExpectations(16, 32).setupFullExpectations(3415, 5467)
	te.runTests(t)
}
