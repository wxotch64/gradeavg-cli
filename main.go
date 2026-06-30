package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type options struct {
	gradesPath string
	weights    string
	csvOut     bool
}

var errHelp = errors.New("help requested")

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		if errors.Is(err, errHelp) {
			printUsage(stdout)
			return 0
		}
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}

	weights, err := LoadWeights(opts.weights)
	if err != nil {
		fmt.Fprintln(stderr, "weights:", err)
		return 1
	}

	file, err := os.Open(opts.gradesPath)
	if err != nil {
		fmt.Fprintln(stderr, "grades:", err)
		return 1
	}
	defer file.Close()

	rows, err := ReadGrades(file)
	if err != nil {
		fmt.Fprintln(stderr, "grades:", err)
		return 1
	}

	results, err := WeightedAverages(rows, weights)
	if err != nil {
		fmt.Fprintln(stderr, "average:", err)
		return 1
	}

	if opts.csvOut {
		err = WriteCSV(stdout, results)
	} else {
		err = WriteTable(stdout, results)
	}
	if err != nil {
		fmt.Fprintln(stderr, "output:", err)
		return 1
	}
	return 0
}

func parseArgs(args []string) (options, error) {
	var opts options
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--weights":
			i++
			if i >= len(args) {
				return opts, errors.New("--weights needs a path or URL")
			}
			opts.weights = args[i]
		case "--csv":
			opts.csvOut = true
		case "-h", "--help":
			return opts, errHelp
		default:
			if len(arg) > 0 && arg[0] == '-' {
				return opts, fmt.Errorf("unknown flag %s", arg)
			}
			if opts.gradesPath != "" {
				return opts, errors.New("only one grades file is allowed")
			}
			opts.gradesPath = arg
		}
	}
	if opts.gradesPath == "" {
		return opts, errors.New("grades csv path is required")
	}
	if opts.weights == "" {
		return opts, errors.New("--weights is required")
	}
	return opts, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: gradeavg grades.csv --weights weights.json [--csv]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "grades.csv columns: student,assignment,score")
	fmt.Fprintln(w, "weights may be a local JSON file or an http(s) URL")
}
