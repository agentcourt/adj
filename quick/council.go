package quick

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"time"

	"github.com/agentcourt/adj/common/documents"
	"github.com/agentcourt/adj/common/modelinput"
	openaiapi "github.com/agentcourt/adj/common/openai"
)

const (
	councilFailureDeadline          = "deadline_expired"
	councilFailureAttemptsExhausted = "attempts_exhausted"
	councilFailureRequestFailed     = "request_failed"
)

type councilMemberFailureError struct {
	reason string
	err    error
}

func (e *councilMemberFailureError) Error() string { return e.err.Error() }
func (e *councilMemberFailureError) Unwrap() error { return e.err }

func (r *runner) requestVote(ctx context.Context, member CouncilMember) (Vote, error) {
	if member.RequestSpec == nil {
		return Vote{}, fmt.Errorf("request specification is required")
	}
	requestSpec := member.RequestSpec.WithFallbackMaxOutputTokens(DefaultCouncilMaxOutputTokens)
	input, err := r.councilInput(member)
	if err != nil {
		return Vote{}, err
	}
	tools := councilTools(r.toolPrompt("council_vote"))
	requestCtx, cancel := context.WithTimeout(ctx, r.cfg.CouncilTimeout)
	defer cancel()
	previousResponseID := ""
	invalidReasons := make([]string, 0, r.cfg.InvalidAttemptLimit)
	for attempt := 0; attempt < r.cfg.InvalidAttemptLimit; attempt++ {
		response, err := r.client.CreateResponseWithRequestSpec(requestCtx, requestSpec, input, tools, previousResponseID)
		if err != nil {
			if contextErr := councilRequestContextError(ctx, requestCtx, err); contextErr != nil {
				return Vote{}, contextErr
			}
			if isCouncilTimeoutError(err) {
				return Vote{}, &councilMemberFailureError{reason: councilFailureDeadline, err: err}
			}
			if openaiapi.ErrorClass(err) != "" {
				return Vote{}, &councilMemberFailureError{reason: councilFailureRequestFailed, err: err}
			}
			return Vote{}, err
		}
		previousResponseID = response.ResponseID
		vote, err := parseVote(member, response, r.cfg.MaxResponseBytes)
		if err == nil {
			if cause := context.Cause(requestCtx); errors.Is(cause, context.DeadlineExceeded) {
				return Vote{}, &councilMemberFailureError{reason: councilFailureDeadline, err: cause}
			}
			return vote, nil
		}
		invalidReasons = append(invalidReasons, err.Error())
		repair, renderErr := r.renderPrompt("council.repair", "{{ERROR}}", err.Error())
		if renderErr != nil {
			return Vote{}, renderErr
		}
		callOutputs, outputErr := modelinput.RejectedToolCallOutputs(response.ToolCalls, err.Error())
		if outputErr != nil {
			return Vote{}, outputErr
		}
		input = append(input, callOutputs...)
		input = append(input, map[string]any{
			"role":    "user",
			"content": repair,
		})
	}
	if contextErr := councilRequestContextError(ctx, requestCtx, nil); contextErr != nil {
		return Vote{}, contextErr
	}
	return Vote{}, &councilMemberFailureError{
		reason: councilFailureAttemptsExhausted,
		err: &openaiapi.ProviderError{
			Class: openaiapi.ProviderErrorProtocol,
			Err:   fmt.Errorf("invalid response limit reached: %s", strings.Join(invalidReasons, "; ")),
		},
	}
}

func councilRequestContextError(parentCtx, requestCtx context.Context, requestErr error) error {
	if cause := context.Cause(parentCtx); cause != nil {
		return cause
	}
	cause := context.Cause(requestCtx)
	if cause == nil {
		return nil
	}
	if errors.Is(cause, context.DeadlineExceeded) {
		if requestErr == nil {
			requestErr = cause
		}
		return &councilMemberFailureError{reason: councilFailureDeadline, err: requestErr}
	}
	return cause
}

func isCouncilTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "deadline exceeded") || strings.Contains(message, "timeout") || strings.Contains(message, "timed out")
}

func councilMemberFailureReason(err error) (string, bool) {
	var failure *councilMemberFailureError
	if !errors.As(err, &failure) || failure == nil || strings.TrimSpace(failure.reason) == "" {
		return "", false
	}
	return failure.reason, true
}

func parseVote(member CouncilMember, response openaiapi.Response, maxResponseBytes int) (Vote, error) {
	responseSize := len([]byte(response.RawJSON))
	if responseSize == 0 {
		wire, err := json.Marshal(response)
		if err != nil {
			return Vote{}, fmt.Errorf("measure council response: %w", err)
		}
		responseSize = len(wire)
	}
	if responseSize > maxResponseBytes {
		return Vote{}, fmt.Errorf("response has %d bytes; limit is %d", responseSize, maxResponseBytes)
	}
	if len(response.ToolCalls) != 1 {
		return Vote{}, fmt.Errorf("response must contain one tool call")
	}
	call := response.ToolCalls[0]
	if call.ArgumentsError != "" {
		return Vote{}, fmt.Errorf("parse submit_council_vote arguments: %s", call.ArgumentsError)
	}
	if call.Name != "submit_council_vote" {
		return Vote{}, fmt.Errorf("tool must be submit_council_vote")
	}
	if len(call.Arguments) != 2 {
		return Vote{}, fmt.Errorf("submit_council_vote accepts only vote and rationale")
	}
	vote := strings.TrimSpace(stringValue(call.Arguments["vote"]))
	if vote != "demonstrated" && vote != "not_demonstrated" {
		return Vote{}, fmt.Errorf("vote must be demonstrated or not_demonstrated")
	}
	rationale := strings.TrimSpace(stringValue(call.Arguments["rationale"]))
	if rationale == "" {
		return Vote{}, fmt.Errorf("rationale must be non-empty")
	}
	return Vote{
		MemberID:              member.MemberID,
		Model:                 member.Model,
		PersonaFile:           member.PersonaFile,
		Vote:                  vote,
		Rationale:             rationale,
		ResponseID:            response.ResponseID,
		ProviderUsage:         response.TokenUsage(),
		ProviderCostUSD:       response.CostUSD(),
		ProviderMetadataError: response.OpenRouterGenerationError,
		SubmittedAt:           time.Now().UTC(),
	}, nil
}

func (r *runner) councilInput(member CouncilMember) ([]map[string]any, error) {
	r.mu.Lock()
	arguments := append([]Argument(nil), r.transcript.Arguments...)
	r.mu.Unlock()
	if len(arguments) != 2 {
		return nil, fmt.Errorf("council input requires two lawyer arguments")
	}
	instruction, err := r.councilPrompt(member)
	if err != nil {
		return nil, err
	}
	casePrompt, err := r.renderPrompt(
		"council.case",
		"{{PROPOSITION}}", r.cfg.Proposition,
		"{{EVIDENCE_STANDARD}}", r.cfg.EvidenceStandard,
		"{{PROPONENT_ARGUMENT}}", arguments[0].Text,
		"{{OPPONENT_ARGUMENT}}", arguments[1].Text,
	)
	if err != nil {
		return nil, err
	}
	content := []map[string]any{{"type": "input_text", "text": casePrompt + "\n"}}
	if len(r.documents.Files) == 0 {
		noDocuments, err := r.renderPrompt("council.no_documents")
		if err != nil {
			return nil, err
		}
		content = append(content, map[string]any{"type": "input_text", "text": noDocuments})
	} else {
		for _, document := range r.documents.Files {
			documentRoot := filepath.Join(r.cfg.OutputDir, "documents")
			raw, err := documents.ReadVerified(documentRoot, document)
			if err != nil {
				return nil, fmt.Errorf("read council document %s: %w", document.Path, err)
			}
			metadata, err := r.renderPrompt(
				"council.document",
				"{{DOCUMENT_PATH}}", document.Path,
				"{{MEDIA_TYPE}}", document.MediaType,
				"{{SIZE_BYTES}}", fmt.Sprintf("%d", document.SizeBytes),
				"{{SHA256}}", document.SHA256,
			)
			if err != nil {
				return nil, err
			}
			content = append(content, map[string]any{"type": "input_text", "text": metadata})
			item, err := modelinput.DocumentContentItem(document, raw)
			if err != nil {
				return nil, err
			}
			content = append(content, item)
		}
	}
	submit, err := r.renderPrompt("council.submit")
	if err != nil {
		return nil, err
	}
	content = append(content, map[string]any{
		"type": "input_text",
		"text": submit,
	})
	return []map[string]any{
		{"role": "system", "content": instruction},
		{"role": "user", "content_items": content},
	}, nil
}

func validateCouncilDocuments(root string, manifest documents.Manifest) error {
	for _, document := range manifest.Files {
		raw, err := documents.ReadVerified(root, document)
		if err != nil {
			return fmt.Errorf("read council document %s: %w", document.Path, err)
		}
		if _, err := modelinput.DocumentContentItem(document, raw); err != nil {
			return err
		}
	}
	return nil
}

func councilTools(description string) []map[string]any {
	return []map[string]any{
		{
			"type":        "function",
			"name":        "submit_council_vote",
			"description": description,
			"strict":      true,
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"vote":      map[string]any{"type": "string", "enum": []string{"demonstrated", "not_demonstrated"}},
					"rationale": map[string]any{"type": "string"},
				},
				"required":             []string{"vote", "rationale"},
				"additionalProperties": false,
			},
		},
	}
}
