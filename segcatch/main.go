package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	debug := flag.Bool("debug", false, "Enable debugger integration for detailed backtraces")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] -- program [args...]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  %s -- ./my_program arg1 arg2\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --debug -- ./my_program arg1 arg2\n", os.Args[0])
	}
	flag.Parse()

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

	formatOutput(result)

	if result.Signal != "" && *debug {
		fmt.Println("\n" + separator)
		fmt.Println("Running under debugger for detailed backtrace...")
		fmt.Println(separator)

		backtrace, err := getBacktrace(program, programArgs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Could not get backtrace: %v\n", err)
		} else {
			fmt.Println(backtrace)
		}
	}

	if result.ExitCode != 0 || result.Signal != "" {
		os.Exit(1)
	}
}
