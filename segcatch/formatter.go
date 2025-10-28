package main

import (
	"fmt"
	"strings"
)

const separator = "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

// formatOutput prints a nicely formatted summary of the program execution
func formatOutput(result *RunResult) {
	fmt.Println()
	fmt.Println(separator)

	if result.Signal != "" {
		// Process was terminated by a signal
		fmt.Printf("Process terminated by signal: %s (%d)\n", result.Signal, result.SignalNum)
		fmt.Printf("Description: %s\n", getSignalDescription(result.Signal))
		fmt.Printf("Exit code: N/A (killed by signal)\n")
	} else {
		// Process exited normally
		if result.ExitCode == 0 {
			fmt.Printf("Process completed successfully\n")
			fmt.Printf("Exit code: %d\n", result.ExitCode)
		} else {
			fmt.Printf("Process exited with error\n")
			fmt.Printf("Exit code: %d\n", result.ExitCode)
		}
	}

	fmt.Printf("Program: %s %s\n", result.Program, strings.Join(result.Args, " "))
	fmt.Println(separator)
}
