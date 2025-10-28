package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSegfaultExampleBuilds verifies that the segfault_example.cpp compiles successfully
func TestSegfaultExampleBuilds(t *testing.T) {
	// Get the parent directory
	parentDir := filepath.Join("..", "segfault_example.cpp")

	// Check if the source file exists
	if _, err := os.Stat(parentDir); os.IsNotExist(err) {
		t.Skipf("Skipping test: %s not found", parentDir)
	}

	// Build the example
	outputPath := filepath.Join("..", "segfault_example_test")
	cmd := exec.Command("g++", "-o", outputPath, parentDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to build segfault_example: %v\nOutput: %s", err, output)
	}

	// Clean up
	defer os.Remove(outputPath)

	// Verify the binary was created
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Fatal("Binary was not created after successful build")
	}
}

// TestSegfaultExampleCrashes verifies that segfault_example crashes as expected
func TestSegfaultExampleCrashes(t *testing.T) {
	// Build the example first
	parentDir := filepath.Join("..", "segfault_example.cpp")
	if _, err := os.Stat(parentDir); os.IsNotExist(err) {
		t.Skipf("Skipping test: %s not found", parentDir)
	}

	outputPath := filepath.Join("..", "segfault_example_test")
	cmd := exec.Command("g++", "-o", outputPath, parentDir)
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build segfault_example: %v", err)
	}
	defer os.Remove(outputPath)

	// Run the program and expect it to crash
	result, err := runProgram(outputPath, []string{})
	if err != nil {
		t.Fatalf("runProgram returned error: %v", err)
	}

	// Verify it was terminated by a signal
	if result.Signal == "" {
		t.Error("Expected program to be terminated by signal, but it exited normally")
	}

	// Should be a segmentation fault
	signalLower := strings.ToLower(result.Signal)
	if !strings.Contains(signalLower, "segmentation") && !strings.Contains(signalLower, "sigsegv") {
		t.Errorf("Expected segmentation fault, got signal: %s", result.Signal)
	}

	// Exit code should be -1 (signal termination)
	if result.ExitCode != -1 {
		t.Errorf("Expected exit code -1 for signal termination, got %d", result.ExitCode)
	}
}

// TestSegfaultExampleWithSegcatch is a full integration test
func TestSegfaultExampleWithSegcatch(t *testing.T) {
	// Build segfault_example
	parentDir := filepath.Join("..", "segfault_example.cpp")
	if _, err := os.Stat(parentDir); os.IsNotExist(err) {
		t.Skipf("Skipping test: %s not found", parentDir)
	}

	outputPath := filepath.Join("..", "segfault_example_test")
	buildCmd := exec.Command("g++", "-o", outputPath, parentDir)
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Failed to build segfault_example: %v", err)
	}
	defer os.Remove(outputPath)

	// Build segcatch if not already built
	if _, err := os.Stat("./segcatch"); os.IsNotExist(err) {
		buildSegcatch := exec.Command("go", "build", "-o", "segcatch")
		if err := buildSegcatch.Run(); err != nil {
			t.Fatalf("Failed to build segcatch: %v", err)
		}
	}

	// Run segcatch with the example program
	cmd := exec.Command("./segcatch", "--", outputPath)
	output, err := cmd.CombinedOutput()

	// segcatch should exit with error code (because the program crashed)
	if err == nil {
		t.Error("Expected segcatch to exit with error when program crashes")
	}

	outputStr := string(output)

	// Verify output contains expected information
	expectedStrings := []string{
		"About to cause a segmentation fault",
		"Process terminated by signal",
		"segmentation fault",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(outputStr, expected) {
			t.Errorf("segcatch output missing expected string %q\nGot:\n%s", expected, outputStr)
		}
	}

	// Should show exit code information
	if !strings.Contains(outputStr, "Exit code") {
		t.Error("segcatch output should contain exit code information")
	}
}

// TestDebuggerIntegration tests that debug mode works (if lldb/gdb available)
func TestDebuggerIntegration(t *testing.T) {
	// Check if lldb or gdb is available
	if !isCommandAvailable("lldb") && !isCommandAvailable("gdb") {
		t.Skip("Skipping debugger integration test: no debugger available")
	}

	// Build segfault_example
	parentDir := filepath.Join("..", "segfault_example.cpp")
	if _, err := os.Stat(parentDir); os.IsNotExist(err) {
		t.Skipf("Skipping test: %s not found", parentDir)
	}

	outputPath := filepath.Join("..", "segfault_example_test")
	buildCmd := exec.Command("g++", "-g", "-o", outputPath, parentDir) // -g for debug symbols
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Failed to build segfault_example: %v", err)
	}
	defer os.Remove(outputPath)

	// Build segcatch if not already built
	if _, err := os.Stat("./segcatch"); os.IsNotExist(err) {
		buildSegcatch := exec.Command("go", "build", "-o", "segcatch")
		if err := buildSegcatch.Run(); err != nil {
			t.Fatalf("Failed to build segcatch: %v", err)
		}
	}

	// Run segcatch with --debug flag
	cmd := exec.Command("./segcatch", "--debug", "--", outputPath)
	output, err := cmd.CombinedOutput()

	// segcatch should exit with error code
	if err == nil {
		t.Error("Expected segcatch to exit with error when program crashes")
	}

	outputStr := string(output)

	// Should contain debugger output
	debuggerIndicators := []string{
		"Running under debugger",
		"backtrace",
	}

	foundDebugger := false
	for _, indicator := range debuggerIndicators {
		if strings.Contains(strings.ToLower(outputStr), strings.ToLower(indicator)) {
			foundDebugger = true
			break
		}
	}

	if !foundDebugger {
		t.Logf("Debug output:\n%s", outputStr)
		t.Error("Expected debug mode output to contain debugger information")
	}
}
