package lawyerflag

import (
	"flag"
	"io"
	"reflect"
	"testing"

	"github.com/agentcourt/adj/runtime/agent"
)

func parse(t *testing.T, args ...string) (Profile, Profile) {
	t.Helper()
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	plaintiff := Register(fs, "plaintiff", "pi")
	defendant := Register(fs, "defendant", "pi")
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	return plaintiff.Profile(), defendant.Profile()
}

func TestProfileDefaults(t *testing.T) {
	plaintiff, defendant := parse(t)
	want := Profile{Runner: "pi"}
	if !reflect.DeepEqual(plaintiff, want) || !reflect.DeepEqual(defendant, want) {
		t.Fatalf("profiles = %#v, %#v", plaintiff, defendant)
	}
}

func TestProfileOptions(t *testing.T) {
	plaintiff, defendant := parse(t,
		"--plaintiff-lawyer", "openclaw",
		"--defendant-lawyer", "codex",
		"--defendant-lawyer-provider", "openai",
		"--defendant-lawyer-command", " codex ",
		"--defendant-lawyer-model", "gpt-6.2-sol",
		"--defendant-lawyer-reasoning-effort", "high",
		"--defendant-lawyer-auth", "api-key",
		"--defendant-lawyer-credentials", "auth.json",
		"--defendant-lawyer-api-key-env", "OPENAI_API_KEY",
		"--defendant-lawyer-resume=false",
	)
	if !reflect.DeepEqual(plaintiff, Profile{Runner: "openclaw"}) {
		t.Fatalf("plaintiff = %#v", plaintiff)
	}
	resume := false
	want := Profile{
		Runner:          "codex",
		Provider:        agent.Provider("openai"),
		Command:         "codex",
		Model:           "gpt-6.2-sol",
		ReasoningEffort: "high",
		AuthMode:        agent.AuthAPIKey,
		CredentialsFile: "auth.json",
		APIKeyEnv:       "OPENAI_API_KEY",
		Resume:          &resume,
	}
	if !reflect.DeepEqual(defendant, want) {
		t.Fatalf("defendant = %#v", defendant)
	}
}

func TestProfileSubscriptionAuthAndResume(t *testing.T) {
	plaintiff, _ := parse(t, "--plaintiff-lawyer-auth", "subscription", "--plaintiff-lawyer-resume")
	if plaintiff.AuthMode != agent.AuthSubscription {
		t.Fatalf("auth mode = %q", plaintiff.AuthMode)
	}
	if plaintiff.Resume == nil || !*plaintiff.Resume {
		t.Fatalf("resume = %#v", plaintiff.Resume)
	}
}
