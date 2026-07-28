package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/anya99katran/fixgen-cli/internal/gen"
	"github.com/anya99katran/fixgen-cli/internal/schema"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "fixgen:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout *os.File) error {
	fs := flag.NewFlagSet("fixgen", flag.ContinueOnError)
	count := fs.Int("count", 10, "number of records to generate")
	seed := fs.Int64("seed", 0, "seed for the deterministic generator")
	out := fs.String("out", "", "write records to this file instead of stdout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: fixgen <schema.json> [--count N] [--seed N]")
	}

	s, err := schema.Load(fs.Arg(0))
	if err != nil {
		return err
	}

	records, err := gen.New(*seed).Records(s, *count)
	if err != nil {
		return err
	}

	payload, err := gen.Marshal(records)
	if err != nil {
		return err
	}

	if *out == "" {
		_, err = stdout.Write(payload)
		return err
	}
	return os.WriteFile(*out, payload, 0o644)
}
