package solves

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/nasccped/godvent-of-code-2026/common"
)

// Private type for a solution function pair.
type sfp struct {
	s1, s2 func(string) int64
}

// Local solution function pairs.
var sfps = []sfp{
	{d1s1, d1s2},
	{d2s1, d2s2},
}

// Global type for a solve instance. It contains both full and sample inputs. It holds function
// pointers to the actual solving (can be nil).
type Solve struct {
	inputSample, inputFull string
	solve1, solve2         func(string) int64
}

// Creates a Solve instance by taking it's sfp index. Note that the same index is used to search
// the input file(s). This function also takes a path prefix that must be './' for main.go run.
// Testing runs requires passing '../' as pathPrefix. Go testing seems to change the curdir
// environment to the script path.
func newSolve(pathPrefix string, solvesPairIndex int) Solve {
	var (
		inputSample, inputFull string
		sfpInstance            sfp
		solve1, solve2         func(string) int64
		err                    error

		getFileContent func(parentDirectoryPath string, fileIndex int) string
	)

	getFileContent = func(parentDirectoryPath string, fileIndex int) string {
		var fileContent []byte

		fileIndex++

		indexAsString := strconv.Itoa(fileIndex)

		if fileIndex < 10 {
			indexAsString = "0" + indexAsString
		}

		p := fmt.Sprintf("%s/day-%s.txt", parentDirectoryPath, indexAsString)

		if fileContent, err = os.ReadFile(p); err != nil {
			common.Fatal("Input file reading failed with following error:", err.Error())
		}

		return strings.TrimSpace(string(fileContent))
	}

	sfpInstance = sfps[solvesPairIndex]

	solve1, solve2 = sfpInstance.s1, sfpInstance.s2
	inputSample = getFileContent(pathPrefix+"input-samples", solvesPairIndex)
	inputFull = getFileContent(pathPrefix+"inputs", solvesPairIndex)

	return Solve{inputSample, inputFull, solve1, solve2}
}

// Runs and prints the solution pair by using the inner string input.
func (s *Solve) Run() {
	var f func(string) int64
	var noFuncPlaceholder string = "<function solve not provided>"

	fmt.Print("part 1 result: ")

	if f = s.solve1; f != nil {
		fmt.Println(f(s.inputFull))
	} else {
		fmt.Println(noFuncPlaceholder)
	}

	fmt.Print("part 2 result: ")

	if f = s.solve2; f != nil {
		fmt.Println(f(s.inputFull))
	} else {
		fmt.Println(noFuncPlaceholder)
	}
}

// Returns all solves that can be generated from the local function solve pair. If input/sample
// file doesn't exists, fatal is raised.
func GetSolves() []Solve {
	result := []Solve{}

	for i := range len(sfps) {
		result = append(result, newSolve("./", i))
	}

	return result
}
