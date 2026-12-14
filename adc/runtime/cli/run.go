package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/agentcourt/adj/adc/runtime/lean"
	"github.com/agentcourt/adj/adc/runtime/report"
	"github.com/agentcourt/adj/adc/runtime/runner"
	"github.com/agentcourt/adj/adc/runtime/store"
	"github.com/agentcourt/adj/common/modelgateway"
	"github.com/agentcourt/adj/common/modelrequest"
	"github.com/agentcourt/adj/common/openai"
)

func RunScenarioCase(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) (returnErr error) {
	var fs *flag.FlagSet
	fs = newFlagSet("scenario", stderr, func() {
		fmt.Fprintf(fs.Output(), "Usage: adc scenario --scenario <json> [options]\n\n")
		fs.PrintDefaults()
	})
	scenarioPath := fs.String("scenario", "", "Path to scenario JSON")
	outputPath := fs.String("output", "out/adc-run.json", "Run evidence output path")
	runtimePath := fs.String("runtime", "out/adc-runtime.json", "Runtime limits evidence output path")
	eventsPath := fs.String("events", "out/adc-actions.ndjson", "Event log output path")
	dbPath := fs.String("db", "out/adc-run.db", "SQLite path")
	model := fs.String("model", "", "Override the scenario default model for roles without their own model")
	temperature := fs.String("temperature", "", "Override the scenario default temperature for roles without their own temperature")
	jurorTemperature := fs.String("juror-temperature", "", "Override runtime temperature for jurors only")
	jurorPersonas := fs.String("juror-personas", defaultPersonaRecordsPath(), "Path to juror model/persona pairs file")
	var councilEndpoints stringListFlag
	minimumDistinctCouncilEndpoints := fs.Int("minimum-distinct-council-endpoints", 0, "Minimum distinct endpoints assigned across juror candidates")
	jurorCount := fs.Int("juror-count", 0, "Jury size for jury trials, 6 through 12. Omit to use the scenario or court default")
	minimumConcurring := fs.Int("minimum-concurring", 0, "Minimum concurring jurors needed for a verdict. Omit to use the scenario or court default")
	unanimousRequired := fs.String("unanimous-required", "", "Whether the jury verdict must be unanimous: true or false. Omit to use the scenario or court default")
	online := fs.Bool("online", false, "Enable web search tool")
	offline := fs.Bool("offline", false, "Disable LLM calls; only deterministic turns")
	var externalRoles stringListFlag
	caseID := fs.String("case-id", "", "Case ID for role API clients. Default: run id")
	caseAPIAddr := fs.String("caseapi-addr", "", "Listen address for the role API, for example 127.0.0.1:9001")
	roleAPITimeoutSeconds := fs.Int("roleapi-timeout-seconds", defaultRoleAPITimeoutSeconds, "Timeout in seconds for each external role opportunity")
	maxResponseBytes := fs.Int("max-response-bytes", runner.DefaultMaxResponseBytes, "Maximum bytes allowed in one direct-runtime model response")
	runID := fs.String("run-id", "", "Run ID override")
	engineCommand := fs.String("engine", defaultEngineCommand(), "Engine command string")
	timeoutSeconds := fs.Int("timeout-seconds", defaultLLMTimeoutSeconds, "LLM HTTP timeout")
	invalidAttemptLimit := fs.Int("invalid-attempt-limit", runner.DefaultInvalidAttemptLimit, "Maximum invalid model responses before a turn fails")
	jsonSummary := fs.Bool("json-summary", true, "Emit JSON summary to stdout")
	transcriptPath := fs.String("transcript", "", "Optional transcript markdown output path")
	digestPath := fs.String("digest", "", "Optional digest/report markdown output path")
	reportModel := fs.String("report-model", "", "Model for digest generation")
	reportReasoningEffort := fs.String("report-reasoning-effort", "", "Reasoning effort for digest generation")
	promptDir := fs.String("prompt-dir", "", "ADC prompt catalog directory")
	var promptFiles promptFileFlag
	allowAssertionFailures := fs.Bool("allow-assertion-failures", false, "Return success after recording failed scenario assertions")
	fs.Var(&externalRoles, "external-role", "Role to serve through the role API during opportunity turns; repeat as needed")
	fs.Var(&councilEndpoints, "council-endpoint", "Allowed juror endpoint; repeat as needed")
	fs.Var(&promptFiles, "prompt-file", "ADC prompt override as ID=PATH; repeat as needed")
	help, parseErr := parseFlagSet(fs, args)
	if parseErr != nil {
		return parseErr
	}
	if help {
		return nil
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("adc scenario accepts no positional arguments")
	}
	if err := runner.ValidateExternalRoles(externalRoles); err != nil {
		return err
	}
	if strings.TrimSpace(*scenarioPath) == "" {
		return fmt.Errorf("--scenario is required")
	}
	if strings.TrimSpace(*reportReasoningEffort) != "" {
		if _, err := modelrequest.ParseReasoningEffort(*reportReasoningEffort); err != nil {
			return fmt.Errorf("--report-reasoning-effort: %w", err)
		}
	}
	resolvedPromptDir, resolvedPromptFiles, err := resolvePromptOptions(*promptDir, promptFiles)
	if err != nil {
		return err
	}
	for _, path := range []string{*outputPath, *runtimePath, *eventsPath, *dbPath, *transcriptPath, *digestPath} {
		if strings.TrimSpace(path) == "" {
			continue
		}
		if err := ensureParentDir(path); err != nil {
			return err
		}
	}
	effectiveRunID := strings.TrimSpace(*runID)
	if effectiveRunID == "" {
		effectiveRunID = fmt.Sprintf("run-%d", time.Now().UTC().UnixNano())
	}
	st, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	closeStore := func(err error) error {
		if closeErr := st.Close(); closeErr != nil {
			return errors.Join(err, fmt.Errorf("close sqlite: %w", closeErr))
		}
		return err
	}
	defer func() {
		returnErr = closeStore(returnErr)
	}()

	engine := lean.New(strings.Fields(strings.TrimSpace(*engineCommand)))
	var client *openai.Client
	var jurorClient runner.ResponseClient
	resolvedModel := strings.TrimSpace(*model)
	if !*offline {
		client, err = openai.NewFromEnv(*online, time.Duration(*timeoutSeconds)*time.Second)
		if err != nil {
			return err
		}
		if strings.TrimSpace(*jurorPersonas) != "" {
			jurorClient, err = modelgateway.New(time.Duration(*timeoutSeconds)*time.Second, 4)
			if err != nil {
				return err
			}
		}
	}

	tempPtr, err := parseOptionalFloat(*temperature)
	if err != nil {
		return fmt.Errorf("parse --temperature: %w", err)
	}
	jurorTempPtr, err := parseOptionalFloat(*jurorTemperature)
	if err != nil {
		return fmt.Errorf("parse --juror-temperature: %w", err)
	}
	unanimousRequiredPtr, err := parseOptionalBool(*unanimousRequired)
	if err != nil {
		return fmt.Errorf("parse --unanimous-required: %w", err)
	}
	policyOverrides, err := juryPolicyOverrides(*jurorCount, *minimumConcurring, unanimousRequiredPtr)
	if err != nil {
		return err
	}
	runtimeLimits := runner.RuntimeLimits{
		LLMTimeoutSeconds:     *timeoutSeconds,
		RoleAPITimeoutSeconds: *roleAPITimeoutSeconds,
		MaxResponseBytes:      *maxResponseBytes,
		InvalidAttemptLimit:   *invalidAttemptLimit,
	}.Normalized()
	if err := writeJSONFile(*runtimePath, runtimeLimits); err != nil {
		return err
	}

	r, err := runner.New(st, engine, client, jurorClient, runner.Config{
		ScenarioPath:            *scenarioPath,
		OutputPath:              *outputPath,
		EventsPath:              *eventsPath,
		RunID:                   effectiveRunID,
		CaseID:                  resolveDefault(*caseID, effectiveRunID),
		CaseAPIAddr:             strings.TrimSpace(*caseAPIAddr),
		ExternalRoles:           []string(externalRoles),
		Model:                   resolvedModel,
		Temperature:             tempPtr,
		JurorTemperature:        jurorTempPtr,
		JurorPersonasPath:       strings.TrimSpace(*jurorPersonas),
		CouncilAllowedEndpoints: []string(councilEndpoints),
		CouncilMinEndpoints:     *minimumDistinctCouncilEndpoints,
		Runtime:                 runtimeLimits,
		Offline:                 *offline,
		PolicyOverrides:         policyOverrides,
		PromptDir:               resolvedPromptDir,
		PromptFiles:             resolvedPromptFiles,
	})
	if err != nil {
		return err
	}
	if *offline && r.RequiresLLMTurns() {
		if _, err := fmt.Fprintln(stderr, "warning: --offline is set, but scenario includes non-deterministic turns that require an LLM"); err != nil {
			return fmt.Errorf("write offline warning: %w", err)
		}
	}
	result, err := r.Run(ctx)
	if err != nil {
		return err
	}
	failed := 0
	for _, a := range result.Assertions {
		if passed, _ := a["passed"].(bool); !passed {
			failed++
		}
	}
	if err := report.WriteTranscript(strings.TrimSpace(*transcriptPath), result); err != nil {
		return err
	}
	digestErr := report.WriteDigestWithOptions(strings.TrimSpace(*digestPath), result, report.DigestOptions{
		ReasoningEffort: strings.TrimSpace(*reportReasoningEffort),
		Model:           strings.TrimSpace(*reportModel),
		Client:          client,
		PromptDir:       resolvedPromptDir,
		PromptFiles:     resolvedPromptFiles,
	})
	accountingErr := r.RefreshProviderAccounting(&result)
	if err := errors.Join(digestErr, accountingErr); err != nil {
		return err
	}
	summary := map[string]any{
		"scenario":           result.Scenario,
		"assertion_failures": failed,
		"output":             *outputPath,
		"runtime":            *runtimePath,
		"events":             *eventsPath,
		"db":                 *dbPath,
		"run_id":             effectiveRunID,
	}
	if *jsonSummary {
		payload, err := json.MarshalIndent(summary, "", "  ")
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(stdout, string(payload)); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(
			stdout,
			"scenario=%s run_id=%s assertion_failures=%d output=%s runtime=%s events=%s db=%s\n",
			result.Scenario,
			effectiveRunID,
			failed,
			*outputPath,
			*runtimePath,
			*eventsPath,
			*dbPath,
		); err != nil {
			return err
		}
	}
	if failed > 0 && !*allowAssertionFailures {
		return fmt.Errorf("assertions failed: %d", failed)
	}
	return nil
}
