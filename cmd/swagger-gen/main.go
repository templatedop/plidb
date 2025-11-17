package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/templatedop/plidb/pkg/generator"
	"github.com/templatedop/plidb/pkg/parser"
	"github.com/templatedop/plidb/pkg/writer"
)

func main() {
	// Define CLI flags
	inputFile := flag.String("input", "", "Path to Swagger YAML file (required)")
	outputDir := flag.String("output", "./generated", "Output directory for generated structs")
	packageName := flag.String("package", "models", "Package name for generated structs")
	flag.Parse()

	// Validate required flags
	if *inputFile == "" {
		fmt.Println("Error: -input flag is required")
		flag.Usage()
		os.Exit(1)
	}

	// Parse Swagger file
	fmt.Printf("Parsing Swagger file: %s\n", *inputFile)
	spec, err := parser.ParseSwaggerFile(*inputFile)
	if err != nil {
		log.Fatalf("Failed to parse Swagger file: %v", err)
	}

	// Generate Go structs
	fmt.Println("Generating Go structs...")
	structs, err := generator.GenerateStructs(spec, *packageName)
	if err != nil {
		log.Fatalf("Failed to generate structs: %v", err)
	}

	// Write structs to files
	fmt.Printf("Writing structs to: %s\n", *outputDir)
	err = writer.WriteStructs(*outputDir, structs)
	if err != nil {
		log.Fatalf("Failed to write structs: %v", err)
	}

	fmt.Println("✓ Successfully generated structs!")
}
