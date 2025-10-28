package main

import (
	"bytes"
	"encoding/json"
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

func TestFormatOutputJSONSignalTermination(t *testing.T) {
	result := &RunResult{
		ExitCode:  -1,
		Signal:    "segmentation fault",
		SignalNum: 11,
		Program:   "./test_program",
		Args:      []string{"arg1", "arg2"},
	}

	output := captureOutput(func() {
		formatOutputJSON(result, "")
	})

	// Parse JSON
	var jsonOut JSONOutput
	if err := json.Unmarshal([]byte(output), &jsonOut); err != nil {
		t.Fatalf("Failed to parse JSON output: %v\nOutput:\n%s", err, output)
	}

	// Verify fields
	if jsonOut.ExitCode != -1 {
		t.Errorf("Expected exit_code -1, got %d", jsonOut.ExitCode)
	}

	if jsonOut.Signal != "segmentation fault" {
		t.Errorf("Expected signal 'segmentation fault', got %q", jsonOut.Signal)
	}

	if jsonOut.SignalNum != 11 {
		t.Errorf("Expected signal_number 11, got %d", jsonOut.SignalNum)
	}

	if jsonOut.Program != "./test_program" {
		t.Errorf("Expected program './test_program', got %q", jsonOut.Program)
	}

	if len(jsonOut.Args) != 2 || jsonOut.Args[0] != "arg1" || jsonOut.Args[1] != "arg2" {
		t.Errorf("Expected args [arg1, arg2], got %v", jsonOut.Args)
	}

	if jsonOut.Description == "" {
		t.Error("Expected non-empty description")
	}

	if jsonOut.Success {
		t.Error("Expected success to be false for signal termination")
	}
}

func TestFormatOutputJSONSuccessfulExit(t *testing.T) {
	result := &RunResult{
		ExitCode: 0,
		Signal:   "",
		Program:  "./test_program",
		Args:     []string{},
	}

	output := captureOutput(func() {
		formatOutputJSON(result, "")
	})

	var jsonOut JSONOutput
	if err := json.Unmarshal([]byte(output), &jsonOut); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if jsonOut.ExitCode != 0 {
		t.Errorf("Expected exit_code 0, got %d", jsonOut.ExitCode)
	}

	if jsonOut.Signal != "" {
		t.Errorf("Expected empty signal, got %q", jsonOut.Signal)
	}

	if !jsonOut.Success {
		t.Error("Expected success to be true for successful exit")
	}

	if jsonOut.Program != "./test_program" {
		t.Errorf("Expected program './test_program', got %q", jsonOut.Program)
	}
}

func TestFormatOutputJSONErrorExit(t *testing.T) {
	result := &RunResult{
		ExitCode: 1,
		Signal:   "",
		Program:  "./test_program",
		Args:     []string{"--fail"},
	}

	output := captureOutput(func() {
		formatOutputJSON(result, "")
	})

	var jsonOut JSONOutput
	if err := json.Unmarshal([]byte(output), &jsonOut); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if jsonOut.ExitCode != 1 {
		t.Errorf("Expected exit_code 1, got %d", jsonOut.ExitCode)
	}

	if jsonOut.Success {
		t.Error("Expected success to be false for error exit")
	}

	if len(jsonOut.Args) != 1 || jsonOut.Args[0] != "--fail" {
		t.Errorf("Expected args [--fail], got %v", jsonOut.Args)
	}
}

func TestFormatOutputJSONWithBacktrace(t *testing.T) {
	result := &RunResult{
		ExitCode:  -1,
		Signal:    "SIGSEGV",
		SignalNum: 11,
		Program:   "./test_program",
		Args:      []string{},
	}

	backtrace := "frame #0: 0x100000538 test`main at test.cpp:42"

	output := captureOutput(func() {
		formatOutputJSON(result, backtrace)
	})

	var jsonOut JSONOutput
	if err := json.Unmarshal([]byte(output), &jsonOut); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if jsonOut.Backtrace != backtrace {
		t.Errorf("Expected backtrace %q, got %q", backtrace, jsonOut.Backtrace)
	}
}

func TestJSONOutputOmitsEmptyFields(t *testing.T) {
	result := &RunResult{
		ExitCode: 0,
		Signal:   "",
		Program:  "./test",
		Args:     []string{},
	}

	output := captureOutput(func() {
		formatOutputJSON(result, "")
	})

	// Should not contain signal-related fields when there's no signal
	if strings.Contains(output, `"signal"`) {
		t.Error("JSON should not contain signal field when empty (omitempty)")
	}

	if strings.Contains(output, `"backtrace"`) {
		t.Error("JSON should not contain backtrace field when empty (omitempty)")
	}
}
