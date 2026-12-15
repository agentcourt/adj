package runner

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agentcourt/adj/adc/runtime/courts"
	"github.com/agentcourt/adj/adc/runtime/lean"
	"github.com/agentcourt/adj/adc/runtime/spec"
	"github.com/agentcourt/adj/adc/runtime/store"
)

func TestJurorFailureOpportunityKinds(t *testing.T) {
	t.Parallel()

	if !isCandidateJurorOpportunity(leanOpportunity{
		Phase:        "voir_dire",
		AllowedTools: []string{"answer_juror_questionnaire"},
	}) {
		t.Fatalf("candidate voir dire opportunity not recognized")
	}
	if !isCandidateJurorOpportunity(leanOpportunity{
		Phase:        "voir_dire",
		AllowedTools: []string{"answer_voir_dire_question"},
	}) {
		t.Fatalf("candidate voir dire answer opportunity not recognized")
	}
	if isCandidateJurorOpportunity(leanOpportunity{
		Phase:        "deliberation",
		AllowedTools: []string{"submit_juror_vote"},
	}) {
		t.Fatalf("deliberation opportunity misclassified as candidate failure")
	}
	if !isDeliberationJurorOpportunity(leanOpportunity{
		Phase:        "deliberation",
		AllowedTools: []string{"submit_juror_vote"},
	}) {
		t.Fatalf("deliberation opportunity not recognized")
	}
	if isDeliberationJurorOpportunity(leanOpportunity{
		Phase:        "voir_dire",
		AllowedTools: []string{"answer_juror_questionnaire"},
	}) {
		t.Fatalf("voir dire opportunity misclassified as deliberation failure")
	}
}

type assertionError string

func (e assertionError) Error() string { return string(e) }

func newEngineTestRunner(t *testing.T) *Runner {
	t.Helper()

	tmpDir := t.TempDir()
	st, err := store.Open(filepath.Join(tmpDir, "run.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Fatalf("close store: %v", err)
		}
	})
	if err := st.CreateRun("run-1", "engine-test"); err != nil {
		t.Fatalf("create run: %v", err)
	}
	enginePath, err := filepath.Abs(filepath.Join("..", "..", "engine", ".lake", "build", "bin", "adcengine"))
	if err != nil {
		t.Fatalf("resolve engine path: %v", err)
	}
	return &Runner{
		lean:  lean.New([]string{enginePath}),
		store: st,
		cfg: Config{
			RunID: "run-1",
		},
		state: buildInitialState(spec.FormalScenario{CourtName: "Test Court"}, courts.Profile{}),
	}
}

func TestCandidateJurorDeadlineReplacesJuror(t *testing.T) {
	r := newEngineTestRunner(t)
	caseObj := r.state["case"].(map[string]any)
	caseObj["status"] = "trial"
	caseObj["trial_mode"] = "jury"
	caseObj["phase"] = "voir_dire"
	caseObj["jury_configuration"] = map[string]any{
		"juror_count":        6,
		"unanimous_required": true,
		"minimum_concurring": 6,
	}
	caseObj["jurors"] = []any{
		map[string]any{"juror_id": "J1", "name": "Juror 1", "status": "candidate", "note": "", "model": "", "persona_filename": ""},
	}
	opportunity := leanOpportunity{
		OpportunityID: "opp-1",
		Phase:         "voir_dire",
		Objective:     "Answer the juror questionnaire.",
		AllowedTools:  []string{"answer_juror_questionnaire"},
		Constraints: map[string]any{
			"required_payload": map[string]any{"juror_id": "J1"},
		},
	}
	log, handled, err := r.handleJurorFailure(context.Background(), 24, spec.RoleSpec{Name: "juror"}, opportunity, "openrouter://model", jurorFailureDeadlineExpired, context.DeadlineExceeded)
	if !handled || err != nil {
		t.Fatalf("handleJurorFailure handled = %t, error = %v", handled, err)
	}
	if log.Steps != 2 {
		t.Fatalf("Steps = %d, want 2", log.Steps)
	}
	caseObj = r.state["case"].(map[string]any)
	jurors := caseObj["jurors"].([]any)
	if len(jurors) != 2 {
		t.Fatalf("juror count = %d, want 2", len(jurors))
	}
	first := jurors[0].(map[string]any)
	second := jurors[1].(map[string]any)
	if first["juror_id"] != "J1" || first["status"] != "failed" {
		t.Fatalf("first juror = %#v", first)
	}
	if second["juror_id"] != "J2" || second["status"] != "candidate" {
		t.Fatalf("replacement juror = %#v", second)
	}
	assertJurorFailureRecorded(t, r, "candidate:J1:deadline_expired")
}

func TestCandidateJurorLauncherFailureReplacesJuror(t *testing.T) {
	for _, reason := range []string{jurorFailureAgentOutputLimit, jurorFailureCourtSubmissions} {
		t.Run(reason, func(t *testing.T) {
			testCandidateJurorLauncherFailureReplacesJuror(t, reason)
		})
	}
}

func testCandidateJurorLauncherFailureReplacesJuror(t *testing.T, reason string) {
	r := newEngineTestRunner(t)
	caseObj := r.state["case"].(map[string]any)
	caseObj["status"] = "trial"
	caseObj["trial_mode"] = "jury"
	caseObj["phase"] = "voir_dire"
	caseObj["jury_configuration"] = map[string]any{
		"juror_count":        6,
		"unanimous_required": true,
		"minimum_concurring": 6,
	}
	caseObj["jurors"] = []any{
		map[string]any{"juror_id": "J1", "name": "Juror 1", "status": "candidate", "note": "", "model": "", "persona_filename": ""},
	}
	opportunity := leanOpportunity{
		OpportunityID: "opp-1",
		Phase:         "voir_dire",
		Objective:     "Answer the juror questionnaire.",
		AllowedTools:  []string{"answer_juror_questionnaire"},
		Constraints: map[string]any{
			"required_payload": map[string]any{"juror_id": "J1"},
		},
	}
	log, handled, err := r.handleJurorFailure(context.Background(), 24, spec.RoleSpec{Name: "juror"}, opportunity, "openrouter://model", reason, assertionError(reason))
	if !handled || err != nil {
		t.Fatalf("handleJurorFailure handled = %t, error = %v", handled, err)
	}
	if log.Steps != 2 {
		t.Fatalf("Steps = %d, want 2", log.Steps)
	}
	caseObj = r.state["case"].(map[string]any)
	jurors := caseObj["jurors"].([]any)
	first := jurors[0].(map[string]any)
	second := jurors[1].(map[string]any)
	if first["juror_id"] != "J1" || first["status"] != "failed" {
		t.Fatalf("first juror = %#v", first)
	}
	if second["juror_id"] != "J2" || second["status"] != "candidate" {
		t.Fatalf("replacement juror = %#v", second)
	}
	assertJurorFailureRecorded(t, r, "candidate:J1:"+reason)
}

func TestDeliberatingJurorAttemptsExhaustedAllowsVerdictFromRemainingJurors(t *testing.T) {
	r := newEngineTestRunner(t)
	caseObj := r.state["case"].(map[string]any)
	caseObj["status"] = "trial"
	caseObj["trial_mode"] = "jury"
	caseObj["phase"] = "deliberation"
	caseObj["jury_configuration"] = map[string]any{
		"juror_count":        6,
		"unanimous_required": true,
		"minimum_concurring": 6,
	}
	caseObj["jurors"] = []any{
		map[string]any{"juror_id": "J1", "name": "Juror 1", "status": "sworn", "note": "", "model": "", "persona_filename": ""},
		map[string]any{"juror_id": "J2", "name": "Juror 2", "status": "sworn", "note": "", "model": "", "persona_filename": ""},
		map[string]any{"juror_id": "J3", "name": "Juror 3", "status": "sworn", "note": "", "model": "", "persona_filename": ""},
		map[string]any{"juror_id": "J4", "name": "Juror 4", "status": "sworn", "note": "", "model": "", "persona_filename": ""},
		map[string]any{"juror_id": "J5", "name": "Juror 5", "status": "sworn", "note": "", "model": "", "persona_filename": ""},
		map[string]any{"juror_id": "J6", "name": "Juror 6", "status": "sworn", "note": "", "model": "", "persona_filename": ""},
	}
	caseObj["juror_votes"] = []any{
		map[string]any{"juror_id": "J2", "round": 1, "vote": "plaintiff", "damages": 100.0, "confidence": "high", "explanation": "e2", "submitted_at": "2026-06-06"},
		map[string]any{"juror_id": "J3", "round": 1, "vote": "plaintiff", "damages": 100.0, "confidence": "high", "explanation": "e3", "submitted_at": "2026-06-06"},
		map[string]any{"juror_id": "J4", "round": 1, "vote": "plaintiff", "damages": 100.0, "confidence": "high", "explanation": "e4", "submitted_at": "2026-06-06"},
		map[string]any{"juror_id": "J5", "round": 1, "vote": "plaintiff", "damages": 100.0, "confidence": "high", "explanation": "e5", "submitted_at": "2026-06-06"},
		map[string]any{"juror_id": "J6", "round": 1, "vote": "plaintiff", "damages": 100.0, "confidence": "high", "explanation": "e6", "submitted_at": "2026-06-06"},
	}
	opportunity := leanOpportunity{
		OpportunityID: "opp-2",
		Phase:         "deliberation",
		Objective:     "Submit the juror vote.",
		AllowedTools:  []string{"submit_juror_vote"},
		Constraints: map[string]any{
			"required_payload": map[string]any{"juror_id": "J1"},
		},
	}
	log, handled, err := r.handleJurorFailure(context.Background(), 69, spec.RoleSpec{Name: "juror"}, opportunity, "openrouter://model", jurorFailureAttemptsExhausted, assertionError("attempts exhausted"))
	if !handled || err != nil {
		t.Fatalf("handleJurorFailure handled = %t, error = %v", handled, err)
	}
	if log.Steps != 1 {
		t.Fatalf("Steps = %d, want 1", log.Steps)
	}
	caseObj = r.state["case"].(map[string]any)
	jurors := caseObj["jurors"].([]any)
	first := jurors[0].(map[string]any)
	if first["status"] != "failed" {
		t.Fatalf("failed juror = %#v", first)
	}
	assertJurorFailureRecorded(t, r, "sworn:J1:attempts_exhausted")
	if hung, _ := caseObj["hung_jury"].(map[string]any); hung != nil {
		t.Fatalf("hung_jury = %#v, want nil", hung)
	}
	verdict, _ := caseObj["jury_verdict"].(map[string]any)
	if verdict == nil {
		t.Fatalf("jury_verdict = nil, want verdict")
	}
	if verdict["verdict_for"] != "plaintiff" {
		t.Fatalf("verdict_for = %#v", verdict["verdict_for"])
	}
	if toInt(verdict["votes_for_verdict"]) != 5 || toInt(verdict["required_votes"]) != 5 {
		t.Fatalf("verdict counts = %#v", verdict)
	}
}

func assertJurorFailureRecorded(t *testing.T, r *Runner, outcome string) {
	t.Helper()
	caseObj := r.state["case"].(map[string]any)
	traces, _ := caseObj["decision_traces"].([]any)
	for _, raw := range traces {
		trace, _ := raw.(map[string]any)
		if trace["action"] == "process_juror_failure" && trace["outcome"] == outcome {
			return
		}
	}
	t.Fatalf("decision_traces = %#v, want process_juror_failure %s", traces, outcome)
}

func TestJurorFailureRejectsUnknownReason(t *testing.T) {
	r := newEngineTestRunner(t)
	caseObj := r.state["case"].(map[string]any)
	caseObj["status"] = "trial"
	caseObj["trial_mode"] = "jury"
	caseObj["phase"] = "voir_dire"
	caseObj["jurors"] = []any{
		map[string]any{"juror_id": "J1", "name": "Juror 1", "status": "candidate", "note": "", "model": "", "persona_filename": ""},
	}
	opportunity := leanOpportunity{
		OpportunityID: "opp-1",
		Phase:         "voir_dire",
		AllowedTools:  []string{"answer_juror_questionnaire"},
		Constraints: map[string]any{
			"required_payload": map[string]any{"juror_id": "J1"},
		},
	}
	_, handled, err := r.handleJurorFailure(context.Background(), 24, spec.RoleSpec{Name: "juror"}, opportunity, "", "timed_out", assertionError("failure"))
	if !handled || err == nil || !strings.Contains(err.Error(), "unknown juror failure reason") {
		t.Fatalf("handled = %t, error = %v, want unknown reason", handled, err)
	}
}
