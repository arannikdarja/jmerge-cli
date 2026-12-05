package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run wires the CLI together and returns a process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("jmerge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	key := fs.String("key", "id", "dotted path to the merge key")
	out := fs.String("out", "-", "output file, - for stdout")
	stats := fs.Bool("stats", false, "print counters to stderr")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(stderr, "jmerge: no input files")
		return 2
	}
	records, counters, err := MergeFiles(fs.Args(), *key)
	if err != nil {
		fmt.Fprintf(stderr, "jmerge: %v\n", err)
		return 1
	}
	w := stdout
	if *out != "-" {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintf(stderr, "jmerge: %v\n", err)
			return 1
		}
		defer f.Close()
		w = f
	}
	if err := WriteRecords(w, records); err != nil {
		fmt.Fprintf(stderr, "jmerge: %v\n", err)
		return 1
	}
	if *stats {
		fmt.Fprintf(stderr, "lines=%d keys=%d\n", counters.Lines, counters.Keys)
	}
	return 0
}
