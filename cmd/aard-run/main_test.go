package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestCommandHelpAndArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := runLocal(context.Background(), []string{"-h"}, &stdout, &stderr); err != nil {
		t.Fatalf("help: %v", err)
	}
	if !strings.Contains(stderr.String(), "Usage: aard-run") {
		t.Fatalf("help output = %q", stderr.String())
	}
	for _, flagName := range []string{"-plaintiff-lawyer", "-defendant-lawyer", "-launcher-prompt-dir", "-launcher-prompt-file", "-plaintiff-lawyer-api-key-env", "-defendant-lawyer-resume", "-council-endpoint", "-minimum-distinct-council-endpoints"} {
		if !strings.Contains(stderr.String(), flagName) {
			t.Fatalf("help output lacks %s: %q", flagName, stderr.String())
		}
	}
	if err := runLocal(context.Background(), []string{"one", "two"}, &stdout, &stderr); err == nil || !strings.Contains(err.Error(), "at most one example") {
		t.Fatalf("argument error = %v", err)
	}
}
