package main

import (
	"flag"
	"fmt"
	"os"
)

var version = "1.0.0"

func main() {
	config := DefaultConfig()

	// Define flags
	flag.IntVar(&config.IndentSize, "indent", config.IndentSize, "Number of spaces for indentation (0-16, default: 2)")
	flag.BoolVar(&config.NoColor, "no-color", config.NoColor, "Disable syntax highlighting")
	flag.BoolVar(&config.Compact, "compact", config.Compact, "Output compact JSON (no whitespace)")
	flag.BoolVar(&config.SortKeys, "sort-keys", config.SortKeys, "Sort object keys alphabetically")
	showVersion := flag.Bool("version", false, "Show version information")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "jpp - JSON Pretty Printer v%s\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  jpp [options] [file]\n")
		fmt.Fprintf(os.Stderr, "  echo '{...}' | jpp [options]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  echo '{\"key\": \"value\"}' | jpp\n")
		fmt.Fprintf(os.Stderr, "  jpp data.json\n")
		fmt.Fprintf(os.Stderr, "  jpp -indent 4 -sort-keys data.json\n")
		fmt.Fprintf(os.Stderr, "  jpp -compact data.json\n")
		fmt.Fprintf(os.Stderr, "  jpp -no-color data.json\n")
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("jpp version %s\n", version)
		os.Exit(0)
	}

	// Validate indent size
	if config.IndentSize < 0 || config.IndentSize > 16 {
		fmt.Fprintln(os.Stderr, "Error: -indent must be between 0 and 16")
		os.Exit(1)
	}

	// Validate argument count
	if flag.NArg() > 1 {
		fmt.Fprintln(os.Stderr, "Error: Only one file argument is allowed")
		fmt.Fprintln(os.Stderr, "Usage: jpp [options] [file]")
		os.Exit(1)
	}

	// Get file path from args (if provided)
	var filePath string
	if flag.NArg() > 0 {
		filePath = flag.Arg(0)
	}

	// Read input
	data, err := ReadInput(filePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	// Parse JSON
	parsed, err := ParseJSON(data)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	// Create highlighter and formatter
	highlighter := NewHighlighter(config.NoColor)
	formatter := NewFormatter(config)

	// Format and output
	output, err := formatter.Format(parsed, highlighter)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Println(output)
}
