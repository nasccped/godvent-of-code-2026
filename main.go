package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/nasccped/godvent-of-code-2026/common"
	"github.com/nasccped/godvent-of-code-2026/solves"
)

// Prints the string message (with a newline) to the stderr.
func EPrintln(message string) {
	fmt.Fprintf(os.Stderr, "%s\n", message)
}

// When the program isn't used correctly. Display the message to stderr and exit with '1' status
// code.
func badUsage(message string) {
	common.Fatal(
		message+" Usage example:",
		"$ go run main.go <DAY_NUMBER>",
		"  part 1 result: ...",
		"  part 2 result: ...",
	)
}

func main() {
	var (
		args      []string
		targetStr string
		target    int
		err       error
	)

	if args = os.Args[1:]; len(args) == 0 {
		badUsage("Missing target day.")
	} else if len(args) > 1 {
		badUsage("Passing more than one argument isn't allowed. Expecting the target day.")
	}

	targetStr = args[0]
	sols := solves.GetSolves()

	if target, err = strconv.Atoi(targetStr); target < 1 || err != nil {
		badUsage(fmt.Sprintf("Expecting a positive number, got: %s.", targetStr))
	} else if solLenght := len(sols); target > solLenght {
		common.Fatal(
			fmt.Sprintf("Can't proceed with %s solve (current length is %d).", targetStr, solLenght),
		)
	}

	sols[target-1].Run()
}
