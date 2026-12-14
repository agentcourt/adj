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
	if !strings.Contains(stderr.String(), "Usage: aar-run") {
		t.Fatalf("help output = %q", stderr.String())
	}
	for _, flagName := range []string{"-plaintiff-lawyer", "-defendant-lawyer", "-launcher-prompt-dir", "-launcher-prompt-file", "-plaintiff-lawyer-api-key-env", "-defendant-lawyer-resume", "-required-votes", "-council-endpoint", "-minimum-distinct-council-endpoints"} {
		if !strings.Contains(stderr.String(), flagName) {
			t.Fatalf("help output lacks %s: %q", flagName, stderr.String())
		}
	}
	for _, removed := range []string{"-lawyer-instructions", "-headless-lawyer-instructions", "-pi-lawyer-instructions", "-remote-lawyer-skill", "-council-instructions"} {
		if strings.Contains(stderr.String(), removed) {
			t.Fatalf("help output retains %s: %q", removed, stderr.String())
		}
	}
	if err := runLocal(context.Background(), []string{"one", "two"}, &stdout, &stderr); err == nil || !strings.Contains(err.Error(), "at most one example") {
		t.Fatalf("argument error = %v", err)
	}
}
