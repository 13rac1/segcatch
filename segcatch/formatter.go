package main

import (
	"encoding/json"
	"fmt"
	"os"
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

// JSONOutput represents the JSON output format
type JSONOutput struct {
	ExitCode    int      `json:"exit_code"`
	Signal      string   `json:"signal,omitempty"`
	SignalNum   int      `json:"signal_number,omitempty"`
	Description string   `json:"description,omitempty"`
	Program     string   `json:"program"`
	Args        []string `json:"args"`
	Backtrace   string   `json:"backtrace,omitempty"`
	Success     bool     `json:"success"`
}

// formatOutputJSON prints the execution results in JSON format
func formatOutputJSON(result *RunResult, backtrace string) {
	output := JSONOutput{
		ExitCode: result.ExitCode,
		Program:  result.Program,
		Args:     result.Args,
		Success:  result.ExitCode == 0 && result.Signal == "",
	}

	if result.Signal != "" {
		output.Signal = result.Signal
		output.SignalNum = result.SignalNum
		output.Description = getSignalDescription(result.Signal)
	}

	if backtrace != "" {
		output.Backtrace = backtrace
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(output); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
	}
}
