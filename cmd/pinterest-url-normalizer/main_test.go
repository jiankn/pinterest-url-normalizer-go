package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunJSONFromStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--json"}, strings.NewReader("https://pin.it/AbC123\n"), &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("run() = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"normalized_url":"https://pin.it/AbC123/"`) {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunReportsInvalidInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"https://example.com/pin/123"}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "INVALID_URL") {
		t.Fatalf("run() = %d, stderr = %q", code, stderr.String())
	}
}

func TestRunRequiresInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, strings.NewReader(""), &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "Usage:") {
		t.Fatalf("run() = %d, stderr = %q", code, stderr.String())
	}
}
