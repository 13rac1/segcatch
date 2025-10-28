package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	debug := flag.Bool("debug", false, "Enable debugger integration for detailed backtraces")
	jsonOutput := flag.Bool("json", false, "Output results in JSON format")
	prompt := flag.Bool("prompt", false, "Show AI agent usage guide")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] program [args...]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  --debug\n")
		fmt.Fprintf(os.Stderr, "        Enable debugger integration for detailed backtraces\n")
		fmt.Fprintf(os.Stderr, "  --json\n")
		fmt.Fprintf(os.Stderr, "        Output results in JSON format\n")
		fmt.Fprintf(os.Stderr, "  --prompt\n")
		fmt.Fprintf(os.Stderr, "        Show AI agent usage guide\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s ./my_program arg1 arg2\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --debug ./my_program arg1 arg2\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --json ./my_program arg1 arg2\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --debug --json ./my_program arg1 arg2\n", os.Args[0])
	}
	flag.Parse()

	// Show AI guide if requested
	if *prompt {
		printAIGuide()
		os.Exit(0)
	}

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: No program specified\n\n")
		flag.Usage()
		os.Exit(1)
	}

	program := args[0]
	programArgs := args[1:]

	result, err := runProgram(program, programArgs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}

	// Get backtrace if needed
	var backtrace string
	if result.Signal != "" && *debug {
		bt, err := getBacktrace(program, programArgs)
		if err != nil {
			if !*jsonOutput {
				fmt.Fprintf(os.Stderr, "Warning: Could not get backtrace: %v\n", err)
			}
		} else {
			backtrace = bt
		}
	}

	// Output results
	if *jsonOutput {
		formatOutputJSON(result, backtrace)
	} else {
		formatOutput(result)
		if backtrace != "" {
			fmt.Println("\n" + separator)
			fmt.Println("Running under debugger for detailed backtrace...")
			fmt.Println(separator)
			fmt.Println(backtrace)
		}
	}

	if result.ExitCode != 0 || result.Signal != "" {
		os.Exit(1)
	}
}

// printAIGuide prints a concise guide for AI agents
func printAIGuide() {
	fmt.Print(`SEGCATCH - AI Agent Usage Guide

PURPOSE: Captures C++ crash information (signals, backtraces) that would
otherwise be lost when running programs through tool interfaces.

USAGE PATTERNS:
  segcatch PROGRAM [ARGS]              # Basic crash detection
  segcatch --debug PROGRAM [ARGS]      # Include lldb/gdb backtrace
  segcatch --json PROGRAM [ARGS]       # Machine-readable output
  segcatch --json --debug PROGRAM      # JSON + backtrace

OUTPUT YOU'LL SEE:
- Without flags: Formatted text showing signal, exit code, description
- With --json: JSON object with fields: exit_code, signal, signal_number,
  description, program, args, success, backtrace (if --debug)
- With --debug: Includes lldb/gdb backtrace showing crash location,
  assembly, registers

INTERPRETING RESULTS:
- success=true: Program ran without errors
- signal="segmentation fault": Null pointer or bad memory access
- signal="abort trap": Assertion failure or explicit abort()
- backtrace field: Contains file:line if debug symbols present (-g flag)

EXIT BEHAVIOR:
- segcatch exits 1 if wrapped program crashes or errors
- Exit code preserved in JSON output

EXAMPLE JSON OUTPUT:
{
  "exit_code": -1,
  "signal": "segmentation fault",
  "signal_number": 11,
  "description": "Invalid memory access (null pointer or bad address)",
  "program": "./test",
  "args": [],
  "backtrace": "frame #0: test` + "`" + `main at test.cpp:42",
  "success": false
}

USE WHEN: Running C++ programs that might crash, to get diagnostic info.
`)
}
