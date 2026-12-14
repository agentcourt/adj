package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestCommandsRejectInternalExternalRoles(t *testing.T) {
	t.Parallel()

	commands := map[string]func(context.Context, []string, *bytes.Buffer, *bytes.Buffer) error{
		"case": func(ctx context.Context, args []string, stdout, stderr *bytes.Buffer) error {
			return RunCase(ctx, args, stdout, stderr)
		},
		"scenario": func(ctx context.Context, args []string, stdout, stderr *bytes.Buffer) error {
			return RunScenarioCase(ctx, args, stdout, stderr)
		},
	}
	for name, run := range commands {
		for _, role := range []string{"judge", "clerk"} {
			var stdout, stderr bytes.Buffer
			err := run(context.Background(), []string{"--external-role", "plaintiff", "--external-role", role}, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), `external role "`+role+`" is not supported`) {
				t.Fatalf("adc %s --external-role %s error = %v", name, role, err)
			}
		}
	}
}
