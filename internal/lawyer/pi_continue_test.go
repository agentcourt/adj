package lawyer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	headless "github.com/agentcourt/adj/runtime/agent"
)

const testContinuePrompt = "continue the case"

// fakePiRuntime writes a container command that records its arguments, one
// invocation per line, and prints a Pi event stream whose final assistant
// message has stopReason.
func fakePiRuntime(t *testing.T, dir, stopReason string) (command, argsLog string) {
	t.Helper()
	command = filepath.Join(dir, "fake-podman")
	argsLog = filepath.Join(dir, "podman-args.log")
	stream := strings.Join([]string{
		`{"type":"session","id":"session-1"}`,
		`{"type":"message_end","message":{"role":"assistant","usage":{"input":10,"output":5,"cacheRead":0,"cacheWrite":0,"totalTokens":15}}}`,
		fmt.Sprintf(`{"type":"agent_end","messages":[{"role":"assistant","stopReason":%q}]}`, stopReason),
		`{"type":"agent_settled"}`,
	}, "\n")
	script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' \"$*\" >> %q\ncat <<'EOF'\n%s\nEOF\n", argsLog, stream)
	if err := os.WriteFile(command, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return command, argsLog
}

func piContinueSetup(t *testing.T, stopReason string, verify func(context.Context, string, string) error) (*Supervisor, Profile, Assignment, string) {
	t.Helper()
	dir := t.TempDir()
	command, argsLog := fakePiRuntime(t, dir, stopReason)
	supervisor := newTestSupervisor(t, dir, []string{"HOME=" + dir, "SELECTED_PI_KEY=selected"})
	supervisor.runtime.PodmanCommand = command
	profile := Profile{
		Runner: RunnerPi,
		Headless: headless.Profile{
			Runner:     headless.RunnerPi,
			Model:      "openrouter/anthropic/claude-sonnet-4",
			MCPAdapter: "/adapter",
			Auth:       headless.Auth{Mode: headless.AuthAPIKey, APIKeyEnv: "SELECTED_PI_KEY"},
		},
	}
	assignment := testAssignment("plaintiff", verify)
	assignment.ContinuePrompt = testContinuePrompt
	return supervisor, profile, assignment, argsLog
}

func exitedBeforeCompletion(_ context.Context, _ string, name string) error {
	return fmt.Errorf("lawyer process %s %w", name, ErrExitedBeforeCompletion)
}

func waitForProcessCount(t *testing.T, supervisor *Supervisor, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		supervisor.mu.Lock()
		processes := append([]*processRecord(nil), supervisor.processes...)
		supervisor.mu.Unlock()
		if len(processes) == want {
			finished := true
			for _, process := range processes {
				finished = finished && process.isExited()
			}
			if finished {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("supervisor did not finish %d processes", want)
}

func TestPiLawyerContinuesAfterNormalStop(t *testing.T) {
	var verifications atomic.Int32
	verify := func(ctx context.Context, role, name string) error {
		if verifications.Add(1) == 1 {
			return exitedBeforeCompletion(ctx, role, name)
		}
		return nil
	}
	supervisor, profile, assignment, argsLog := piContinueSetup(t, "stop", verify)
	var settled atomic.Int32
	assignment.ObservePiEvent = func(line []byte) {
		if bytes.Contains(line, []byte(`"agent_settled"`)) {
			settled.Add(1)
		}
	}
	if err := supervisor.Start(context.Background(), profile, assignment); err != nil {
		t.Fatal(err)
	}
	waitForProcessCount(t, supervisor, 2)
	if err := supervisor.Stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-supervisor.Errors():
		t.Fatalf("continued lawyer reported %v", err)
	default:
	}
	if got := settled.Load(); got != 2 {
		t.Fatalf("Pi event observer saw %d settled runs, want 2", got)
	}
	logs := supervisor.StdoutLogs("plaintiff")
	if len(logs) != 2 || filepath.Base(logs[0]) != "pi-plaintiff.stdout" || filepath.Base(logs[1]) != "pi-plaintiff-continue-1.stdout" {
		t.Fatalf("stdout logs = %#v", logs)
	}
	raw, err := os.ReadFile(argsLog)
	if err != nil {
		t.Fatal(err)
	}
	invocations := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(invocations) != 4 || invocations[2] != "container rm -f aar-case-1-plaintiff-pi" || invocations[3] != "container rm -f aar-case-1-plaintiff-continue-1-pi" {
		t.Fatalf("container invocations = %#v, want two runs and the removal of each container at cleanup", invocations)
	}
	first, second := invocations[0], invocations[1]
	if strings.Contains(first, "--continue") || !strings.HasSuffix(first, assignment.Prompt) || !strings.Contains(first, "--name aar-case-1-plaintiff-pi ") {
		t.Fatalf("first invocation = %q", first)
	}
	if !strings.Contains(second, " --continue "+testContinuePrompt) || !strings.Contains(second, "--name aar-case-1-plaintiff-continue-1-pi ") {
		t.Fatalf("continued invocation = %q", second)
	}
}

func TestPiLawyerContinuationLimit(t *testing.T) {
	supervisor, profile, assignment, _ := piContinueSetup(t, "stop", exitedBeforeCompletion)
	if err := supervisor.Start(context.Background(), profile, assignment); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-supervisor.Errors():
		if !errors.Is(err, ErrExitedBeforeCompletion) || !strings.Contains(err.Error(), fmt.Sprintf("after %d continuations", maxPiContinuations)) {
			t.Fatalf("limit error = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("continuation limit produced no error")
	}
	if got := len(supervisor.StdoutLogs("plaintiff")); got != maxPiContinuations+1 {
		t.Fatalf("lawyer processes = %d, want %d", got, maxPiContinuations+1)
	}
	if err := supervisor.Stop(); !errors.Is(err, ErrExitedBeforeCompletion) {
		t.Fatalf("stop error = %v", err)
	}
}

func TestPiLawyerOutputLimitStopIsNotContinued(t *testing.T) {
	supervisor, profile, assignment, _ := piContinueSetup(t, "length", exitedBeforeCompletion)
	if err := supervisor.Start(context.Background(), profile, assignment); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-supervisor.Errors():
		if !errors.Is(err, ErrExitedBeforeCompletion) || !strings.Contains(err.Error(), `Pi stop reason "length"`) {
			t.Fatalf("output limit error = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("output limit stop produced no error")
	}
	if got := len(supervisor.StdoutLogs("plaintiff")); got != 1 {
		t.Fatalf("lawyer processes = %d, want 1", got)
	}
	if err := supervisor.Stop(); !errors.Is(err, ErrExitedBeforeCompletion) {
		t.Fatalf("stop error = %v", err)
	}
}
