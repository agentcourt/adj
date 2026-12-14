package runner

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	adcprompts "github.com/agentcourt/adj/adc/runtime/prompts"
	"github.com/agentcourt/adj/adc/runtime/spec"
)

func TestDeclinedProductionStaysDeclined(t *testing.T) {
	r := newTimeoutTestRunner(t)
	r.cfg.OutputPath = filepath.Join(t.TempDir(), "run.json")
	var err error
	r.prompts, err = adcprompts.Load(adcprompts.Options{})
	if err != nil {
		t.Fatal(err)
	}
	caseObj := r.state["case"].(map[string]any)
	caseObj["status"] = "pretrial"
	caseObj["phase"] = "discovery"
	res, err := r.executeAction(0, 0, "defendant", "serve_request_for_production", map[string]any{
		"served_by": "defendant", "served_on": "plaintiff", "requests": []string{"Produce the source records."},
	})
	if err != nil || res.Result["ok"] != true {
		t.Fatalf("serve production request: %v, %v", res.Result, err)
	}
	roles := []map[string]any{{"role": "plaintiff", "allowed_tools": []string{"submit_technical_report", "import_case_file", "produce_case_file"}}}
	api := newRoleAPIServer(r)
	start := cloneJSONMap(r.state)
	firstTransition := len(r.certificateTransitions)

	agenda := func() []string {
		t.Helper()
		resp, err := r.lean.Call(map[string]any{
			"request_type": "agenda", "state": r.state, "roles": roles, "max_steps_per_turn": 8,
		})
		if err != nil || resp["ok"] != true {
			t.Fatalf("agenda: %v, %v", resp, err)
		}
		var out []string
		for _, item := range resp["opportunities"].([]any) {
			opportunity := mapFromAny(item)
			allowed := opportunity["allowed_tools"].([]any)
			label := fmt.Sprint(allowed[0])
			if label == "produce_case_file" {
				label = fmt.Sprint(mapFromAny(mapFromAny(opportunity["constraints"])["required_payload"])["file_id"])
			}
			out = append(out, fmt.Sprintf("%s:%s", opportunity["opportunity_id"], label))
		}
		return out
	}
	decide := func(args map[string]any) (leanOpportunity, map[string]any) {
		t.Helper()
		before := cloneJSONMap(r.state)
		next, err := r.lean.NextOpportunity(r.state, roles, 8)
		if err != nil {
			t.Fatal(err)
		}
		opportunity, err := parseLeanOpportunity(mapFromAny(next["opportunity"]))
		if err != nil {
			t.Fatalf("next opportunity: %v: %v", next, err)
		}
		turn := &externalOpportunityTurn{
			role: spec.RoleSpec{Name: "plaintiff"}, opportunity: opportunity,
			stateVersion: int(next["state_version"].(float64)), rolesPayload: roles,
			attemptsMax: 3, attemptsRemaining: 3, done: make(chan externalOpportunityResult, 1),
		}
		response, failure := api.submitDecisionLocked(turn, args)
		if failure != nil {
			t.Fatalf("%v at %s: %v", args, opportunity.OpportunityID, failure)
		}
		transition := r.certificateTransitions[len(r.certificateTransitions)-1]
		replayed, err := replayApplyDecisionTransition(r.lean, before, 1, *transition.ApplyDecision)
		if err != nil || !reflect.DeepEqual(replayed, r.state) {
			t.Fatalf("replay %v: %v; states equal=%v", args, err, reflect.DeepEqual(replayed, r.state))
		}
		return opportunity, response
	}
	importFile := func(name string) {
		t.Helper()
		decide(map[string]any{"kind": "tool", "tool_name": "import_case_file", "payload": map[string]any{
			"original_name": name, "content_base64": base64.StdEncoding.EncodeToString([]byte(name + "\n")),
		}})
	}
	pass := map[string]any{"kind": "pass", "reason": "Not responsive."}

	importFile("source-1.txt")
	importFile("source-2.txt")
	report, _ := decide(pass)
	if !contains(report.AllowedTools, "submit_technical_report") {
		t.Fatalf("expected the technical report opportunity first: %v", report.AllowedTools)
	}
	beforeDecline := agenda()
	declined, _ := decide(pass)
	if mapFromAny(declined.Constraints["required_payload"])["file_id"] != "file-0001" {
		t.Fatalf("expected the file-0001 production opportunity: %v", declined.Constraints)
	}
	afterDecline := agenda()
	if len(beforeDecline) != 2 || beforeDecline[0] != declined.OpportunityID+":file-0001" || !reflect.DeepEqual(afterDecline, beforeDecline[1:]) {
		t.Fatalf("decline changed other opportunities: before %v, after %v", beforeDecline, afterDecline)
	}
	if passed := r.state["passed_opportunities"]; !reflect.DeepEqual(passed, []any{report.OpportunityID, declined.OpportunityID}) {
		t.Fatalf("decline did not keep the earlier pass: %v", passed)
	}
	traces := r.state["case"].(map[string]any)["decision_traces"].([]any)
	last := mapFromAny(traces[len(traces)-1])
	if last["action"] != "pass_case_file_production" || last["outcome"] != "plaintiff:defendant:file-0001:rfp:0" {
		t.Fatalf("decline trace: %v", last)
	}

	produced, _ := decide(map[string]any{"kind": "tool", "tool_name": "produce_case_file", "payload": map[string]any{}})
	if mapFromAny(produced.Constraints["required_payload"])["file_id"] != "file-0002" {
		t.Fatalf("expected the file-0002 production opportunity: %v", produced.Constraints)
	}
	reportOnly := []string{report.OpportunityID + ":submit_technical_report"}
	if got := agenda(); !reflect.DeepEqual(got, reportOnly) {
		t.Fatalf("case change reopened a declined production: %v", got)
	}
	importFile("source-3.txt")
	if got := agenda(); len(got) != 2 || got[0] != reportOnly[0] || !strings.HasSuffix(got[1], ":file-0003") {
		t.Fatalf("new file production opportunity: %v", got)
	}

	replayed, err := replayCertificateTransitions(r.lean, ReplayCertificate{
		InitializeRequest: ReplayInitializeRequest{State: start},
		Transitions:       r.certificateTransitions[firstTransition:],
	})
	if err != nil || !reflect.DeepEqual(replayed, r.state) {
		t.Fatalf("exact replay: %v; states equal=%v", err, reflect.DeepEqual(replayed, r.state))
	}
}
