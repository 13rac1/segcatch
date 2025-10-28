package main

import (
	"strings"
	"testing"
)

func TestGetSignalDescription(t *testing.T) {
	tests := []struct {
		signal      string
		wantContains string
	}{
		{"SIGSEGV", "Segmentation fault"},
		{"segmentation fault", "Invalid memory access"},
		{"SIGABRT", "Abort signal"},
		{"abort trap", "Program aborted"},
		{"SIGILL", "Illegal instruction"},
		{"illegal instruction", "invalid instruction"},
		{"SIGFPE", "Floating point exception"},
		{"floating point exception", "arithmetic"},
		{"SIGBUS", "Bus error"},
		{"bus error", "memory alignment"},
		{"SIGTRAP", "Trace/breakpoint trap"},
		{"trace/BPT trap", "breakpoint"},
		{"SIGKILL", "Killed"},
		{"killed", "forcibly terminated"},
		{"SIGTERM", "Terminated"},
		{"terminated", "gracefully"},
		{"SIGINT", "Interrupted"},
		{"interrupt", "Ctrl+C"},
		{"UNKNOWN_SIGNAL", "Process terminated by signal"},
	}

	for _, tt := range tests {
		t.Run(tt.signal, func(t *testing.T) {
			got := getSignalDescription(tt.signal)
			if !strings.Contains(strings.ToLower(got), strings.ToLower(tt.wantContains)) {
				t.Errorf("getSignalDescription(%q) = %q, want to contain %q",
					tt.signal, got, tt.wantContains)
			}
		})
	}
}

func TestRunProgramSuccess(t *testing.T) {
	// Test with a simple successful command
	result, err := runProgram("echo", []string{"test"})
	if err != nil {
		t.Fatalf("runProgram failed: %v", err)
	}

	if result.ExitCode != 0 {
		t.Errorf("Expected exit code 0, got %d", result.ExitCode)
	}

	if result.Signal != "" {
		t.Errorf("Expected no signal, got %q", result.Signal)
	}

	if result.Program != "echo" {
		t.Errorf("Expected program 'echo', got %q", result.Program)
	}
}

func TestRunProgramFailure(t *testing.T) {
	// Test with a command that exits with error
	result, err := runProgram("sh", []string{"-c", "exit 42"})
	if err != nil {
		t.Fatalf("runProgram failed: %v", err)
	}

	if result.ExitCode != 42 {
		t.Errorf("Expected exit code 42, got %d", result.ExitCode)
	}

	if result.Signal != "" {
		t.Errorf("Expected no signal, got %q", result.Signal)
	}
}

func TestRunProgramNotFound(t *testing.T) {
	// Test with a command that doesn't exist
	_, err := runProgram("this_command_does_not_exist_xyz123", []string{})
	if err == nil {
		t.Error("Expected error for non-existent command, got nil")
	}
}

func TestRunResultStructure(t *testing.T) {
	result := &RunResult{
		ExitCode:  1,
		Signal:    "SIGSEGV",
		SignalNum: 11,
		Program:   "test_program",
		Args:      []string{"arg1", "arg2"},
	}

	if result.ExitCode != 1 {
		t.Errorf("Expected ExitCode 1, got %d", result.ExitCode)
	}

	if result.Signal != "SIGSEGV" {
		t.Errorf("Expected Signal 'SIGSEGV', got %q", result.Signal)
	}

	if result.SignalNum != 11 {
		t.Errorf("Expected SignalNum 11, got %d", result.SignalNum)
	}

	if result.Program != "test_program" {
		t.Errorf("Expected Program 'test_program', got %q", result.Program)
	}

	if len(result.Args) != 2 {
		t.Errorf("Expected 2 args, got %d", len(result.Args))
	}
}
