package runner

import (
	"context"
	"fmt"
	"strings"

	"github.com/agentcourt/adj/adc/runtime/spec"
)

// Juror failure reasons, as the engine's process_juror_failure action records
// them.  The first five match the names AAR and AARD use for council members.
const (
	jurorFailureDeadlineExpired   = "deadline_expired"
	jurorFailureAttemptsExhausted = "attempts_exhausted"
	jurorFailureRequestFailed     = "request_failed"
	jurorFailureAgentExited       = "agent_exited"
	jurorFailureAgentOutputLimit  = "agent_output_limit_exceeded"
	jurorFailureAgentReported     = "agent_reported"
	jurorFailureCourtSubmissions  = "court_submission_error_limit"
)

// reportedFailureReasons are the reasons a client may give to
// /roleapi/v1/fail.
var reportedFailureReasons = []string{jurorFailureAgentExited, jurorFailureAgentOutputLimit, jurorFailureAgentReported, jurorFailureCourtSubmissions}

func isCandidateJurorOpportunity(opportunity leanOpportunity) bool {
	return opportunity.Phase == "voir_dire" &&
		(contains(opportunity.AllowedTools, "answer_juror_questionnaire") ||
			contains(opportunity.AllowedTools, "answer_voir_dire_question"))
}

func isDeliberationJurorOpportunity(opportunity leanOpportunity) bool {
	return opportunity.Phase == "deliberation" &&
		contains(opportunity.AllowedTools, "submit_juror_vote")
}

// handleJurorFailure records a juror opportunity failure through the engine.
// A candidate in voir dire is replaced, and a deliberating juror is removed.
// It returns false when the opportunity is neither kind.
func (r *Runner) handleJurorFailure(
	ctx context.Context,
	turnIndex int,
	role spec.RoleSpec,
	opportunity leanOpportunity,
	model string,
	reason string,
	cause error,
) (TurnLog, bool, error) {
	if role.Name != "juror" || cause == nil {
		return TurnLog{}, false, nil
	}
	jurorID := strings.TrimSpace(opportunityConstraintString(opportunity, "juror_id"))
	if jurorID == "" {
		return TurnLog{}, false, nil
	}
	if isCandidateJurorOpportunity(opportunity) {
		log, err := r.replaceFailedCandidateJuror(ctx, turnIndex, opportunity, model, jurorID, reason, cause)
		return log, true, err
	}
	if isDeliberationJurorOpportunity(opportunity) {
		log, err := r.removeFailedDeliberatingJuror(ctx, turnIndex, opportunity, model, jurorID, reason, cause)
		return log, true, err
	}
	return TurnLog{}, false, nil
}

func (r *Runner) recordJurorFailure(ctx context.Context, turnIndex int, jurorID string, reason string) (map[string]any, error) {
	res, err := r.executeActionContext(ctx, turnIndex, 1, "system", "process_juror_failure", map[string]any{
		"juror_id": jurorID,
		"reason":   reason,
	})
	if err != nil {
		return nil, err
	}
	if ok, _ := res.Result["ok"].(bool); !ok {
		return nil, fmt.Errorf("%s", issueText(issueFromResult("process_juror_failure", res.Result)))
	}
	return map[string]any{
		"action": "process_juror_failure",
		"arguments": map[string]any{
			"juror_id": jurorID,
			"reason":   reason,
		},
		"result": res.Result,
	}, nil
}

func (r *Runner) replaceFailedCandidateJuror(
	ctx context.Context,
	turnIndex int,
	opportunity leanOpportunity,
	model string,
	jurorID string,
	reason string,
	cause error,
) (TurnLog, error) {
	failure, err := r.recordJurorFailure(ctx, turnIndex, jurorID, reason)
	if err != nil {
		return TurnLog{}, err
	}
	transcript := []map[string]any{failure}
	replacementNumber := nextJurorNumber(r.state)
	replacementID := fmt.Sprintf("J%d", replacementNumber)
	addRes, err := r.executeActionContext(ctx, turnIndex, 2, "clerk", "add_juror", map[string]any{
		"juror_id": replacementID,
		"name":     fmt.Sprintf("Juror %d", replacementNumber),
	})
	if err != nil {
		return TurnLog{}, err
	}
	if ok, _ := addRes.Result["ok"].(bool); !ok {
		return TurnLog{}, fmt.Errorf("%s", issueText(issueFromResult("add_juror", addRes.Result)))
	}
	transcript = append(transcript, map[string]any{
		"action": "add_juror",
		"arguments": map[string]any{
			"juror_id": replacementID,
			"name":     fmt.Sprintf("Juror %d", replacementNumber),
		},
		"result": addRes.Result,
	})
	if err := r.persistAgentEvent(turnIndex, 1, "juror", "juror_failure", map[string]any{
		"model":                strings.TrimSpace(model),
		"opportunity_id":       opportunity.OpportunityID,
		"phase":                opportunity.Phase,
		"juror_id":             jurorID,
		"status":               "failed",
		"reason":               reason,
		"outcome":              "candidate_replaced",
		"replacement_juror_id": replacementID,
		"error":                strings.TrimSpace(cause.Error()),
	}); err != nil {
		return TurnLog{}, err
	}
	return TurnLog{
		Role:       "juror",
		Prompt:     opportunity.Objective,
		Steps:      2,
		Transcript: transcript,
	}, nil
}

func (r *Runner) removeFailedDeliberatingJuror(
	ctx context.Context,
	turnIndex int,
	opportunity leanOpportunity,
	model string,
	jurorID string,
	reason string,
	cause error,
) (TurnLog, error) {
	failure, err := r.recordJurorFailure(ctx, turnIndex, jurorID, reason)
	if err != nil {
		return TurnLog{}, err
	}
	payload := map[string]any{
		"model":          strings.TrimSpace(model),
		"opportunity_id": opportunity.OpportunityID,
		"phase":          opportunity.Phase,
		"juror_id":       jurorID,
		"status":         "failed",
		"reason":         reason,
		"outcome":        "deliberating_juror_removed",
		"error":          strings.TrimSpace(cause.Error()),
	}
	caseObj, _ := r.state["case"].(map[string]any)
	if caseObj != nil {
		if _, ok := caseObj["hung_jury"].(map[string]any); ok {
			payload["hung_jury_declared"] = true
		}
		if _, ok := caseObj["jury_verdict"].(map[string]any); ok {
			payload["jury_verdict_derived"] = true
		}
	}
	if err := r.persistAgentEvent(turnIndex, 1, "juror", "juror_failure", payload); err != nil {
		return TurnLog{}, err
	}
	return TurnLog{
		Role:       "juror",
		Prompt:     opportunity.Objective,
		Steps:      1,
		Transcript: []map[string]any{failure},
	}, nil
}
