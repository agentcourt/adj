package runner

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agentcourt/adj/adc/runtime/spec"
)

func TestRoleAPIResultReturnsRoleView(t *testing.T) {
	r := newEngineTestRunner(t)
	api := newRoleAPIServer(r)
	api.setTerminal(Result{Scenario: "engine-test", FinalState: r.state, TurnLogs: []TurnLog{{Role: "juror"}}}, nil)

	resultCase := func(role string) map[string]any {
		t.Helper()
		recorder := httptest.NewRecorder()
		api.handleResult(recorder, httptest.NewRequest(http.MethodGet, "/roleapi/v1/result?case_id=run-1&role_id="+role, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s result status = %d, body = %s", role, recorder.Code, recorder.Body.String())
		}
		var response map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		result, _ := response["result"].(map[string]any)
		if _, exists := result["turn_logs"]; exists {
			t.Fatalf("%s result includes turn logs", role)
		}
		view, _ := result["view"].(map[string]any)
		state, _ := view["state"].(map[string]any)
		caseObj, _ := state["case"].(map[string]any)
		if caseObj == nil {
			t.Fatalf("%s result has no case view: %#v", role, result)
		}
		return caseObj
	}

	for _, role := range []string{"plaintiff", "juror", "observer"} {
		if _, exists := resultCase(role)["jurors"]; exists {
			t.Fatalf("%s result includes the juror records", role)
		}
	}
	if _, exists := resultCase("judge")["jurors"]; !exists {
		t.Fatal("judge result omits the juror records")
	}
}

func TestJurorReferenceToolsOmitJurorContext(t *testing.T) {
	if contains(referenceToolsForRole(spec.RoleSpec{Name: "juror"}), "get_juror_context") {
		t.Fatal("juror reference tools include get_juror_context")
	}
	for _, role := range []string{"plaintiff", "defendant", "judge", "clerk"} {
		if !contains(referenceToolsForRole(spec.RoleSpec{Name: role}), "get_juror_context") {
			t.Fatalf("%s reference tools omit get_juror_context", role)
		}
	}
}
