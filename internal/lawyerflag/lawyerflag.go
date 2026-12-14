// Package lawyerflag defines the lawyer profile options that aar-run,
// aard-run, and adc-run accept for each locally started lawyer.
package lawyerflag

import (
	"flag"
	"strconv"
	"strings"

	lawyerlaunch "github.com/agentcourt/adj/internal/lawyer"
	"github.com/agentcourt/adj/runtime/agent"
)

// Profile is one lawyer's profile as the options select it.  The launcher
// fills the fields left empty.
type Profile struct {
	Runner          string
	Provider        agent.Provider
	Command         string
	Model           string
	ReasoningEffort string
	AuthMode        agent.AuthMode
	CredentialsFile string
	APIKeyEnv       string
	Resume          *bool
}

// Flags holds the parsed options of one lawyer role.
type Flags struct {
	runner      *string
	provider    *string
	command     *string
	model       *string
	reasoning   *string
	auth        *string
	credentials *string
	apiKeyEnv   *string
	resume      optionalBool
}

// Register defines the --ROLE-lawyer options on fs, with defaultRunner as
// the default runner.
func Register(fs *flag.FlagSet, role, defaultRunner string) *Flags {
	name := strings.ToUpper(role[:1]) + role[1:]
	prefix := role + "-lawyer"
	f := &Flags{
		runner:      fs.String(prefix, defaultRunner, name+" lawyer runner: openclaw, pi, codex, or claude"),
		provider:    fs.String(prefix+"-provider", "", name+" provider"),
		command:     fs.String(prefix+"-command", "", name+" Codex or Claude command"),
		model:       fs.String(prefix+"-model", "", name+" model; Pi requires a provider-qualified model and defaults to "+lawyerlaunch.DefaultPiModel),
		reasoning:   fs.String(prefix+"-reasoning-effort", "", name+" reasoning effort"),
		auth:        fs.String(prefix+"-auth", "", name+" authentication: subscription or api-key"),
		credentials: fs.String(prefix+"-credentials", "", name+" subscription credential file"),
		apiKeyEnv:   fs.String(prefix+"-api-key-env", "", name+" API-key source environment variable"),
	}
	fs.Var(&f.resume, prefix+"-resume", "Resume the "+role+" session after a successful invocation")
	return f
}

// Profile returns the selected profile.
func (f *Flags) Profile() Profile {
	auth := agent.AuthMode(strings.TrimSpace(*f.auth))
	if auth == "api-key" {
		auth = agent.AuthAPIKey
	}
	return Profile{
		Runner:          strings.TrimSpace(*f.runner),
		Provider:        agent.Provider(strings.TrimSpace(*f.provider)),
		Command:         strings.TrimSpace(*f.command),
		Model:           strings.TrimSpace(*f.model),
		ReasoningEffort: strings.TrimSpace(*f.reasoning),
		AuthMode:        auth,
		CredentialsFile: strings.TrimSpace(*f.credentials),
		APIKeyEnv:       strings.TrimSpace(*f.apiKeyEnv),
		Resume:          f.resume.pointer(),
	}
}

// optionalBool is a boolean option that records whether it was set, so that
// an omitted option leaves the launcher default in force.
type optionalBool struct {
	set   bool
	value bool
}

func (b *optionalBool) String() string {
	if b == nil || !b.set {
		return ""
	}
	return strconv.FormatBool(b.value)
}

func (b *optionalBool) Set(value string) error {
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return err
	}
	b.set = true
	b.value = parsed
	return nil
}

func (b *optionalBool) IsBoolFlag() bool { return true }

func (b *optionalBool) pointer() *bool {
	if !b.set {
		return nil
	}
	value := b.value
	return &value
}
