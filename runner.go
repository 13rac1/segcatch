package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
)

// RunResult contains information about the program execution
type RunResult struct {
	ExitCode   int
	Signal     string
	SignalNum  int
	Stdout     string
	Stderr     string
	Program    string
	Args       []string
}

// runProgram executes the target program and captures its execution details
func runProgram(program string, args []string) (*RunResult, error) {
	cmd := exec.Command(program, args...)

	// Set up pipes for stdout and stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start program: %w", err)
	}

	// Stream stdout and stderr in real-time
	go io.Copy(os.Stdout, stdout)
	go io.Copy(os.Stderr, stderr)

	// Wait for the command to complete
	err = cmd.Wait()

	result := &RunResult{
		Program: program,
		Args:    args,
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			// Process exited with an error
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				if status.Exited() {
					result.ExitCode = status.ExitStatus()
				} else if status.Signaled() {
					result.SignalNum = int(status.Signal())
					result.Signal = status.Signal().String()
					result.ExitCode = -1
				}
			}
		} else {
			return nil, fmt.Errorf("error waiting for program: %w", err)
		}
	} else {
		// Process exited successfully
		result.ExitCode = 0
	}

	return result, nil
}

// getSignalDescription returns a human-readable description of common signals
func getSignalDescription(signal string) string {
	descriptions := map[string]string{
		"SIGSEGV":            "Segmentation fault - Invalid memory access",
		"segmentation fault": "Invalid memory access (null pointer or bad address)",
		"SIGABRT":            "Abort signal - Program aborted",
		"abort trap":         "Program aborted (assertion or explicit abort)",
		"SIGILL":             "Illegal instruction",
		"illegal instruction": "CPU encountered invalid instruction",
		"SIGFPE":             "Floating point exception",
		"floating point exception": "Invalid arithmetic operation",
		"SIGBUS":             "Bus error - Invalid memory alignment or non-existent address",
		"bus error":          "Invalid memory alignment or hardware access error",
		"SIGTRAP":            "Trace/breakpoint trap",
		"trace/BPT trap":     "Debugger breakpoint or trace",
		"SIGKILL":            "Killed",
		"killed":             "Process forcibly terminated",
		"SIGTERM":            "Terminated",
		"terminated":         "Process terminated gracefully",
		"SIGINT":             "Interrupted",
		"interrupt":          "Process interrupted (Ctrl+C)",
	}

	if desc, ok := descriptions[signal]; ok {
		return desc
	}
	return "Process terminated by signal"
}
