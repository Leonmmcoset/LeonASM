package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: leonasm <assembly-file>")
		os.Exit(1)
	}

	filePath := os.Args[1]
	source, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	lexer := NewLexer(string(source))
	parser := NewParser(lexer)
	instructions, _, err := parser.Parse()
	if err != nil {
		fmt.Printf("Parse error: %v\n", err)
		os.Exit(1)
	}

	vm := NewVM(instructions)

	// Measure execution time
	startTime := time.Now()
	err = vm.Run()
	endTime := time.Now()

	if err != nil {
		fmt.Printf("VM error: %v\n", err)
		os.Exit(1)
	}

	vm.Dump()

	// Print execution time
	executionTime := endTime.Sub(startTime)
	fmt.Printf("Execution time: %v\n", executionTime)
}
