package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func captureOutput(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestFormatOutputSignalTermination(t *testing.T) {
	result := &RunResult{
		ExitCode:  -1,
		Signal:    "segmentation fault",
		SignalNum: 11,
		Program:   "./test_program",
		Args:      []string{"arg1", "arg2"},
	}

	output := captureOutput(func() {
		formatOutput(result)
	})

	// Check that output contains expected strings
	expectedStrings := []string{
		"Process terminated by signal",
		"segmentation fault",
		"(11)",
		"Exit code: N/A (killed by signal)",
		"./test_program arg1 arg2",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(output, expected) {
			t.Errorf("Output missing expected string %q\nGot:\n%s", expected, output)
		}
	}

	// Should contain separator lines
	if !strings.Contains(output, "━") {
		t.Error("Output should contain separator lines")
	}
}

func TestFormatOutputSuccessfulExit(t *testing.T) {
	result := &RunResult{
		ExitCode: 0,
		Signal:   "",
		Program:  "./test_program",
		Args:     []string{},
	}

	output := captureOutput(func() {
		formatOutput(result)
	})

	expectedStrings := []string{
		"Process completed successfully",
		"Exit code: 0",
		"./test_program",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(output, expected) {
			t.Errorf("Output missing expected string %q\nGot:\n%s", expected, output)
		}
	}

	// Should NOT contain signal information
	if strings.Contains(output, "terminated by signal") {
		t.Error("Output should not contain signal information for successful exit")
	}
}

func TestFormatOutputErrorExit(t *testing.T) {
	result := &RunResult{
		ExitCode: 1,
		Signal:   "",
		Program:  "./test_program",
		Args:     []string{"--fail"},
	}

	output := captureOutput(func() {
		formatOutput(result)
	})

	expectedStrings := []string{
		"Process exited with error",
		"Exit code: 1",
		"./test_program --fail",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(output, expected) {
			t.Errorf("Output missing expected string %q\nGot:\n%s", expected, output)
		}
	}

	// Should NOT contain signal information
	if strings.Contains(output, "terminated by signal") {
		t.Error("Output should not contain signal information for error exit")
	}
}

func TestFormatOutputWithMultipleArgs(t *testing.T) {
	result := &RunResult{
		ExitCode: 0,
		Signal:   "",
		Program:  "/usr/bin/test",
		Args:     []string{"arg1", "arg2", "arg3", "--flag"},
	}

	output := captureOutput(func() {
		formatOutput(result)
	})

	// Check that all arguments are included
	if !strings.Contains(output, "/usr/bin/test arg1 arg2 arg3 --flag") {
		t.Errorf("Output should contain full program path and all arguments\nGot:\n%s", output)
	}
}

func TestSeparatorConstant(t *testing.T) {
	// Verify the separator is defined and has content
	if separator == "" {
		t.Error("Separator constant should not be empty")
	}

	// Should be a reasonable length (not too short)
	if len(separator) < 10 {
		t.Errorf("Separator should be at least 10 characters, got %d", len(separator))
	}
}
