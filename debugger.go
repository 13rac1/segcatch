package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// getBacktrace runs the program under a debugger and captures the backtrace
func getBacktrace(program string, args []string) (string, error) {
	// Try lldb first (common on macOS)
	if isCommandAvailable("lldb") {
		return runLLDB(program, args)
	}

	// Fall back to gdb (common on Linux)
	if isCommandAvailable("gdb") {
		return runGDB(program, args)
	}

	return "", fmt.Errorf("no debugger found (tried lldb and gdb)")
}

// runLLDB runs the program under lldb and captures the backtrace
func runLLDB(program string, args []string) (string, error) {
	// Build lldb command
	// -b: batch mode
	// -o: execute command
	cmdArgs := []string{
		"-b",
		"-o", "run",
		"-o", "bt",
		"-o", "quit",
		"--",
		program,
	}
	cmdArgs = append(cmdArgs, args...)

	cmd := exec.Command("lldb", cmdArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Run the command (it will fail because the program crashes, but that's expected)
	_ = cmd.Run()

	output := stdout.String()
	if output == "" {
		output = stderr.String()
	}

	// Parse and format the output
	formatted := formatLLDBOutput(output)
	if formatted == "" {
		return "", fmt.Errorf("no backtrace found in lldb output")
	}

	return formatted, nil
}

// runGDB runs the program under gdb and captures the backtrace
func runGDB(program string, args []string) (string, error) {
	// Build gdb command
	// -batch: batch mode
	// -ex: execute command
	cmdArgs := []string{
		"-batch",
		"-ex", "run",
		"-ex", "bt",
		"-ex", "quit",
		"--args",
		program,
	}
	cmdArgs = append(cmdArgs, args...)

	cmd := exec.Command("gdb", cmdArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Run the command (it will fail because the program crashes, but that's expected)
	_ = cmd.Run()

	output := stdout.String()
	if output == "" {
		output = stderr.String()
	}

	// Parse and format the output
	formatted := formatGDBOutput(output)
	if formatted == "" {
		return "", fmt.Errorf("no backtrace found in gdb output")
	}

	return formatted, nil
}

// formatLLDBOutput extracts and formats the relevant parts of lldb output
func formatLLDBOutput(output string) string {
	lines := strings.Split(output, "\n")
	var result []string
	inBacktrace := false
	foundSignal := false

	for _, line := range lines {
		// Look for signal information
		if strings.Contains(line, "signal SIG") || strings.Contains(line, "stopped") {
			foundSignal = true
			result = append(result, line)
		}

		// Look for backtrace
		if strings.HasPrefix(line, "* thread") || strings.HasPrefix(line, "frame #") {
			inBacktrace = true
			result = append(result, line)
		} else if inBacktrace && strings.TrimSpace(line) == "" {
			inBacktrace = false
		} else if inBacktrace {
			result = append(result, line)
		}
	}

	if !foundSignal && len(result) == 0 {
		return output // Return raw output if we couldn't parse it
	}

	return strings.Join(result, "\n")
}

// formatGDBOutput extracts and formats the relevant parts of gdb output
func formatGDBOutput(output string) string {
	lines := strings.Split(output, "\n")
	var result []string
	inBacktrace := false

	for _, line := range lines {
		// Look for signal information
		if strings.Contains(line, "signal SIG") || strings.Contains(line, "received signal") {
			result = append(result, line)
		}

		// Look for backtrace
		if strings.HasPrefix(line, "#0") {
			inBacktrace = true
		}

		if inBacktrace {
			if strings.HasPrefix(line, "#") || strings.HasPrefix(line, " ") {
				result = append(result, line)
			} else if strings.TrimSpace(line) == "" {
				continue
			} else {
				inBacktrace = false
			}
		}
	}

	if len(result) == 0 {
		return output // Return raw output if we couldn't parse it
	}

	return strings.Join(result, "\n")
}

// isCommandAvailable checks if a command is available in PATH
func isCommandAvailable(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}
