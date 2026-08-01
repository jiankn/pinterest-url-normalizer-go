package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	pinteresturl "github.com/jiankn/pinterest-url-normalizer-go"
)

type errorOutput struct {
	Input string                   `json:"input"`
	Error *pinteresturl.ParseError `json:"error"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(arguments []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("pinterest-url-normalizer", flag.ContinueOnError)
	flags.SetOutput(stderr)
	jsonOutput := flags.Bool("json", false, "emit JSON Lines")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: pinterest-url-normalizer [--json] [URL ...]")
		fmt.Fprintln(stderr, "With no URL arguments, reads one URL per line from stdin.")
	}
	if err := flags.Parse(arguments); err != nil {
		return 2
	}

	inputs := flags.Args()
	if len(inputs) == 0 {
		var err error
		inputs, err = readInputs(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "read input: %v\n", err)
			return 2
		}
	}
	if len(inputs) == 0 {
		flags.Usage()
		return 2
	}

	exitCode := 0
	encoder := json.NewEncoder(stdout)
	for _, input := range inputs {
		parsed, err := pinteresturl.Parse(input)
		if err != nil {
			exitCode = 1
			if *jsonOutput {
				parseErr, ok := err.(*pinteresturl.ParseError)
				if !ok {
					parseErr = &pinteresturl.ParseError{Code: pinteresturl.ErrorCodeOf(err), Message: err.Error()}
				}
				_ = encoder.Encode(errorOutput{Input: input, Error: parseErr})
			} else {
				fmt.Fprintf(stderr, "%s: %s: %s\n", pinteresturl.ErrorCodeOf(err), err, input)
			}
			continue
		}
		if *jsonOutput {
			_ = encoder.Encode(parsed)
		} else {
			fmt.Fprintln(stdout, parsed.NormalizedURL)
		}
	}
	return exitCode
}

func readInputs(reader io.Reader) ([]string, error) {
	var inputs []string
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		if input := strings.TrimSpace(scanner.Text()); input != "" {
			inputs = append(inputs, input)
		}
	}
	return inputs, scanner.Err()
}
