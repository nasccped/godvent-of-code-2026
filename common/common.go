package common

import (
	"fmt"
	"os"
)

// Prints the provided message to stderr with a newline at then + exits the current process with
// '1' status code.
func Fatal(message ...string) {
	fmt.Fprintln(os.Stderr, "Fatal:")
	for _, row := range message {
		fmt.Fprintf(os.Stderr, " > %s\n", row)
	}
	os.Exit(1)
}
