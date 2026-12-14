package report

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/agentcourt/adj/adc/runtime/runner"
	"github.com/agentcourt/adj/common/openai"
)

func TestSideArgumentSummary(t *testing.T) {
	for _, tc := range []struct {
		name, source, summary, want, wantError string
	}{
		{name: "absent", want: noSideArguments},
		{name: "absent with model text", source: " \n", summary: "An unsupported account [Closing argument - defendant]", want: noSideArguments},
		{name: "cited", source: "Recorded argument", summary: " Supported account [Closing argument - defendant] ", want: "Supported account [Closing argument - defendant]"},
		{name: "empty", source: "Recorded argument", wantError: "defendant summary is empty"},
		{name: "uncited", source: "Recorded argument", summary: "An account without a citation", wantError: "defendant summary missing citation anchors"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sideArgumentSummary("defendant", tc.source, tc.summary)
			if tc.wantError != "" {
				if err == nil || err.Error() != tc.wantError {
					t.Fatalf("error = %v, want %q", err, tc.wantError)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("summary = %q, error = %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestDigestReasoningReachesInitialAndRepairRequests(t *testing.T) {
	t.Setenv("OPENAI_TEMPERATURE", "")
	for _, effort := range []string{"", "high"} {
		t.Run("effort="+effort, func(t *testing.T) {
			model := "gpt-4.1-mini"
			if effort != "" {
				model = "gpt-6-astra"
			}
			var requests []map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request map[string]any
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				requests = append(requests, request)
				content := "invalid summary"
				if len(requests) == 2 {
					content = `{"plaintiff_summary":"Proponent cites [P-1].","defendant_summary":"Opponent cites [D-1]."}`
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]any{
					"id": fmt.Sprintf("resp_%d", len(requests)), "object": "response", "status": "completed",
					"output": []any{map[string]any{"type": "message", "role": "assistant", "status": "completed",
						"content": []any{map[string]any{"type": "output_text", "text": content}}}},
				}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			client, err := openai.New("test-key", server.URL, false, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			result := runner.Result{FinalState: map[string]any{"case": map[string]any{
				"docket": []any{map[string]any{"title": "Closing argument - plaintiff", "description": "The image supports the proposition [P-1]."}},
			}}}
			path := filepath.Join(t.TempDir(), "digest.md")
			if err := WriteDigestWithOptions(path, result, DigestOptions{Model: model, ReasoningEffort: effort, Client: client}); err != nil {
				t.Fatal(err)
			}
			if len(requests) != 2 {
				t.Fatalf("requests = %d, want initial and repair", len(requests))
			}
			for _, request := range requests {
				if request["model"] != model {
					t.Fatalf("model = %v", request["model"])
				}
				if effort == "" {
					if request["reasoning"] != nil || request["temperature"] != nil {
						t.Fatalf("default digest parameters = %#v", request)
					}
				} else {
					reasoning, _ := request["reasoning"].(map[string]any)
					if reasoning["effort"] != effort || request["temperature"] != nil {
						t.Fatalf("reasoning digest parameters = %#v", request)
					}
				}
			}
		})
	}
}

func TestCollectEvidenceContextDistinguishesFilesAndExhibits(t *testing.T) {
	caseObj := map[string]any{
		"case_files": []any{map[string]any{"file_id": "file-0001", "original_name": "source.txt"}},
		"file_events": []any{
			map[string]any{"action": "import_case_file", "file_id": "file-0001"},
			map[string]any{"action": "produce_case_file", "file_id": "file-0001", "actor": "plaintiff", "details": "to=defendant request_ref=rfp:0"},
		},
	}
	context := collectEvidenceContext(caseObj, nil)
	for _, want := range []string{
		"Registered case files: 1. Exhibit entries: 0. Admitted exhibits: 0.",
		"case_file file-0001:  (source.txt); status=imported",
		"production file-0001: by=plaintiff to=defendant request_ref=rfp:0",
	} {
		if !strings.Contains(context, want) {
			t.Fatalf("context missing %q: %s", want, context)
		}
	}
	docket := []any{
		map[string]any{"title": "Exhibit PX-1 - excluded", "description": "First offer excluded."},
		map[string]any{"title": "Exhibit PX-2 - admitted", "description": "Second offer admitted."},
	}
	context = collectEvidenceContext(caseObj, docket)
	for _, want := range []string{"Exhibit entries: 2. Admitted exhibits: 1.", "Exhibit PX-1 - excluded: First offer excluded.", "Exhibit PX-2 - admitted: Second offer admitted."} {
		if !strings.Contains(context, want) {
			t.Fatalf("context missing %q: %s", want, context)
		}
	}
}

func TestDigestRejectsInvalidReasoningBeforeWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "digest.md")
	err := WriteDigestWithOptions(path, runner.Result{}, DigestOptions{ReasoningEffort: "invalid"})
	if err == nil || !strings.Contains(err.Error(), "reasoning effort") {
		t.Fatalf("error = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("digest file stat = %v", err)
	}
}

func TestRenderJurorRoundsIncludesRoundSummaries(t *testing.T) {
	t.Parallel()

	caseObj := map[string]any{
		"jurors": []any{
			map[string]any{"juror_id": "J1", "status": "sworn", "model": "openai://gpt-5-mini", "persona_filename": "personas/persons/a.txt"},
			map[string]any{"juror_id": "J2", "status": "sworn", "model": "openai://gpt-5-mini", "persona_filename": "personas/persons/b.txt"},
		},
		"jury_configuration": map[string]any{"minimum_concurring": 2},
		"juror_votes": []any{
			map[string]any{"juror_id": "J1", "round": 1, "vote": "plaintiff", "damages": 10000.0, "confidence": "medium", "explanation": "first round"},
			map[string]any{"juror_id": "J2", "round": 1, "vote": "defendant", "damages": 0.0, "confidence": "medium", "explanation": "first round"},
			map[string]any{"juror_id": "J1", "round": 2, "vote": "plaintiff", "damages": 12000.0, "confidence": "medium", "explanation": "second round"},
			map[string]any{"juror_id": "J2", "round": 2, "vote": "plaintiff", "damages": 12000.0, "confidence": "medium", "explanation": "second round"},
		},
		"docket": []any{
			map[string]any{"title": "Jury supplemental instruction", "description": "Review the evidence and the instructions again."},
		},
		"jury_verdict": map[string]any{
			"verdict_for":       "plaintiff",
			"required_votes":    2,
			"votes_for_verdict": 2,
			"damages":           12000.0,
		},
	}

	rendered := renderJurorRounds(caseObj)
	want := []string{
		"### Round 1",
		"Summary: 1 for plaintiff, 1 for defendant. Configured minimum concurrence: 2. No verdict was reached in this round. Deliberation continued.",
		"### Round 2",
		"Supplemental instruction:",
		"Changes from round 1: 1 vote changes, 1 damages changes.",
		"This round produced a verdict for plaintiff with derived damages 12000.",
	}
	for _, needle := range want {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("rendered digest missing %q\n%s", needle, rendered)
		}
	}
}

func TestRenderJurorRoundsPreservesVotesBeforeJurorFailure(t *testing.T) {
	caseObj := map[string]any{
		"jurors": []any{
			map[string]any{"juror_id": "J1", "status": "sworn"},
			map[string]any{"juror_id": "J2", "status": "timed_out"},
		},
		"jury_configuration": map[string]any{"minimum_concurring": 2},
		"juror_votes": []any{
			map[string]any{"juror_id": "J1", "round": 1, "vote": "plaintiff"},
			map[string]any{"juror_id": "J2", "round": 1, "vote": "defendant"},
			map[string]any{"juror_id": "J1", "round": 2, "vote": "plaintiff"},
		},
		"jury_verdict": map[string]any{"verdict_for": "plaintiff", "required_votes": 1, "votes_for_verdict": 1, "damages": 0},
	}
	rendered := renderJurorRounds(caseObj)
	for _, want := range []string{
		"Final status",
		"| J2 | timed_out | n/a | n/a | defendant |",
		"Configured minimum concurrence: 2.",
		"Recorded verdict concurrence: 1, required: 1.",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("missing %q in %s", want, rendered)
		}
	}
	if strings.Contains(strings.Split(rendered, "### Round 2")[1], "| J2 |") {
		t.Fatal("juror without a round-two vote appeared in that round")
	}
}

func TestRenderVoirDireSectionIncludesRulings(t *testing.T) {
	t.Parallel()

	caseObj := map[string]any{
		"jurors": []any{
			map[string]any{"juror_id": "J1", "status": "candidate", "model": "openai://gpt-5-mini", "persona_filename": "personas/persons/a.txt"},
		},
		"juror_questionnaire":           []any{},
		"juror_questionnaire_responses": []any{},
		"voir_dire_exchanges": []any{
			map[string]any{
				"juror_id":      "J1",
				"asked_by":      "plaintiff",
				"question":      "Could you follow the preponderance standard?",
				"judge_allowed": false,
				"ruling_reason": "This asks the juror to precommit on evidentiary sufficiency.",
				"response":      "",
			},
			map[string]any{
				"juror_id":      "J1",
				"asked_by":      "plaintiff",
				"question":      "Do you distrust authenticated digital business records as a category?",
				"judge_allowed": true,
				"ruling_reason": "This tests bias toward documentary evidence without arguing the merits.",
				"response":      "No.",
			},
		},
		"for_cause_challenges": []any{},
	}

	rendered := renderVoirDireSection(map[string]any{"policy": map[string]any{"skip_voir_dire": 0}}, caseObj, nil)
	want := []string{
		"| # | Juror ID | Asked by | Ruling | Question | Judge reason | Answer |",
		"| 1 | J1 | plaintiff | disallowed | Could you follow the preponderance standard? | This asks the juror to precommit on evidentiary sufficiency. | n/a |",
		"| 2 | J1 | plaintiff | allowed | Do you distrust authenticated digital business records as a category? | This tests bias toward documentary evidence without arguing the merits. | No. |",
	}
	for _, needle := range want {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("rendered voir dire section missing %q\n%s", needle, rendered)
		}
	}
}

func TestRenderImportantAgentBashExecutionsIncludesOpenSSL(t *testing.T) {
	t.Parallel()

	turnLogs := []runner.TurnLog{
		{
			Role:             "plaintiff",
			OpportunityPhase: "pretrial",
			Transcript: []map[string]any{
				{
					"agent_tool_call": map[string]any{
						"tool_call_id": "call-1",
						"title":        "bash",
						"status":       "in_progress",
						"raw_input":    map[string]any{"cmd": "openssl dgst -sha256 -verify samantha_public.pem -signature confession.sig confession.txt"},
					},
				},
				{
					"agent_tool_update": map[string]any{
						"tool_call_id": "call-1",
						"status":       "completed",
						"raw_output": map[string]any{
							"details": map[string]any{
								"stdout":   "Verified OK\n",
								"exitCode": 0,
							},
						},
					},
				},
			},
		},
	}

	rendered := renderImportantAgentBashExecutions(turnLogs)
	want := []string{
		"| Turn | Role | Phase | Status | Command | Output |",
		"openssl dgst -sha256 -verify samantha_public.pem -signature confession.sig confession.txt",
		"Verified OK",
		"exit code: 0",
	}
	for _, needle := range want {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("rendered bash section missing %q\n%s", needle, rendered)
		}
	}
}

func TestRenderImportantAgentBashExecutionsUsesUpdateRawInput(t *testing.T) {
	t.Parallel()

	turnLogs := []runner.TurnLog{
		{
			Role:             "plaintiff",
			OpportunityPhase: "pretrial",
			Transcript: []map[string]any{
				{
					"agent_tool_call": map[string]any{
						"tool_call_id": "call-1",
						"title":        "bash",
						"status":       "pending",
						"raw_input":    map[string]any{},
					},
				},
				{
					"agent_tool_update": map[string]any{
						"tool_call_id": "call-1",
						"status":       "in_progress",
						"raw_input":    map[string]any{"cmd": "openssl dgst -sha256 -verify samantha_public.pem -signature confession.sig confession.txt"},
					},
				},
				{
					"agent_tool_update": map[string]any{
						"tool_call_id": "call-1",
						"status":       "completed",
						"raw_output": map[string]any{
							"details": map[string]any{
								"stdout":   "Verified OK\n",
								"exitCode": 0,
							},
						},
					},
				},
			},
		},
	}

	rendered := renderImportantAgentBashExecutions(turnLogs)
	for _, needle := range []string{
		"openssl dgst -sha256 -verify samantha_public.pem -signature confession.sig confession.txt",
		"Verified OK",
	} {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("rendered bash section missing %q\n%s", needle, rendered)
		}
	}
}

func TestRenderImportantAgentBashExecutionsTracksLongestStreamedCommand(t *testing.T) {
	t.Parallel()

	turnLogs := []runner.TurnLog{
		{
			Role:             "plaintiff",
			OpportunityPhase: "pretrial",
			Transcript: []map[string]any{
				{
					"agent_tool_call": map[string]any{
						"tool_call_id": "call-1",
						"title":        "bash",
						"status":       "pending",
						"raw_input":    map[string]any{},
					},
				},
				{
					"agent_tool_update": map[string]any{
						"tool_call_id": "call-1",
						"status":       "pending",
						"raw_input":    map[string]any{"command": "set"},
					},
				},
				{
					"agent_tool_update": map[string]any{
						"tool_call_id": "call-1",
						"status":       "pending",
						"raw_input":    map[string]any{"command": "set -euo pipefail\ncd /home/user/case\nbase64 -d confession.sig.b64 > confession.sig"},
					},
				},
				{
					"agent_tool_update": map[string]any{
						"tool_call_id": "call-1",
						"status":       "completed",
						"raw_input": map[string]any{
							"command": "set -euo pipefail\ncd /home/user/case\nbase64 -d confession.sig.b64 > confession.sig\nopenssl dgst -sha256 -verify samantha_public.pem -signature confession.sig confession.txt",
						},
						"raw_output": map[string]any{
							"details": map[string]any{
								"stdout":   "Verified OK\n",
								"exitCode": 0,
							},
						},
					},
				},
			},
		},
	}

	executions := collectAgentBashExecutions(turnLogs)
	if len(executions) != 1 {
		t.Fatalf("got %d executions, want 1", len(executions))
	}
	if got := executions[0].Command; !strings.Contains(got, "base64 -d confession.sig.b64 > confession.sig") || !strings.Contains(got, "openssl dgst -sha256 -verify samantha_public.pem -signature confession.sig confession.txt") {
		t.Fatalf("collector kept wrong command:\n%s", got)
	}
	if got := executions[0].Output; !strings.Contains(got, "Verified OK") {
		t.Fatalf("collector kept wrong output:\n%s", got)
	}
}

func TestRenderImportantAgentBashExecutionsReadsDirectTextOutputBlocks(t *testing.T) {
	t.Parallel()

	turnLogs := []runner.TurnLog{
		{
			Role:             "plaintiff",
			OpportunityPhase: "pretrial",
			Transcript: []map[string]any{
				{
					"agent_tool_call": map[string]any{
						"tool_call_id": "call-1",
						"title":        "bash",
						"status":       "pending",
						"raw_input":    map[string]any{"command": "openssl dgst -sha256 -verify samantha_public.pem -signature confession.sig confession.txt"},
					},
				},
				{
					"agent_tool_update": map[string]any{
						"tool_call_id": "call-1",
						"status":       "completed",
						"raw_output": map[string]any{
							"content": []any{
								map[string]any{"text": "Verified OK\nCommand exited with code 0", "type": "text"},
							},
							"details": map[string]any{},
						},
					},
				},
			},
		},
	}

	rendered := renderImportantAgentBashExecutions(turnLogs)
	for _, needle := range []string{
		"openssl dgst -sha256 -verify samantha_public.pem -signature confession.sig confession.txt",
		"Verified OK",
		"Command exited with code 0",
	} {
		if !strings.Contains(rendered, needle) {
			t.Fatalf("rendered bash section missing %q\n%s", needle, rendered)
		}
	}
}

func TestWriteTranscriptIncludesDeliberationAndJudgment(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "transcript.md")
	result := runner.Result{
		FinalState: map[string]any{
			"court_name": "United States District",
			"case": map[string]any{
				"caption":           "Peter v. Samantha",
				"status":            "judgment_entered",
				"monetary_judgment": 0.0,
				"docket": []any{
					map[string]any{
						"title":       "Technical report - plaintiff",
						"description": "Verified the detached signature with OpenSSL.",
					},
					map[string]any{
						"title":       "Jury instructions delivered",
						"description": "Plaintiff bears the burden to prove each element by a preponderance of the evidence.",
					},
				},
				"jury_configuration": map[string]any{"minimum_concurring": 2},
				"jurors": []any{
					map[string]any{"juror_id": "J1", "status": "sworn", "model": "openai://gpt-5-mini", "persona_filename": "personas/persons/a.txt"},
					map[string]any{"juror_id": "J2", "status": "sworn", "model": "openai://gpt-5-mini", "persona_filename": "personas/persons/b.txt"},
				},
				"juror_votes": []any{
					map[string]any{"juror_id": "J1", "round": 1, "vote": "defendant", "damages": 0.0, "confidence": "high", "explanation": "plaintiff did not prove assent"},
					map[string]any{"juror_id": "J2", "round": 1, "vote": "defendant", "damages": 0.0, "confidence": "high", "explanation": "plaintiff did not prove causation"},
				},
				"jury_verdict": map[string]any{
					"verdict_for":       "defendant",
					"required_votes":    2,
					"votes_for_verdict": 2,
					"damages":           0.0,
				},
			},
		},
	}

	if err := WriteTranscript(path, result); err != nil {
		t.Fatalf("WriteTranscript returned error: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read transcript: %v", err)
	}
	text := string(raw)
	for _, needle := range []string{
		"### Technical report - plaintiff",
		"### Jury instructions delivered",
		"## Deliberation",
		"### Round 1",
		"## Judgment",
		"| Verdict | defendant |",
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("transcript missing %q\n%s", needle, text)
		}
	}
}

func TestShortenPreservesUTF8(t *testing.T) {
	t.Parallel()

	got := shorten("Samantha’s account of the reading-before-drafting condition", 12)
	if !utf8.ValidString(got) {
		t.Fatalf("shorten returned invalid UTF-8: %q", got)
	}
	if got != "Samantha’..." {
		t.Fatalf("got %q, want %q", got, "Samantha’...")
	}
}

func TestShortenAtWordPreservesUTF8(t *testing.T) {
	t.Parallel()

	got := shortenAtWord("and Samantha’s-insistence-on-timing-and-order", 18)
	if !utf8.ValidString(got) {
		t.Fatalf("shortenAtWord returned invalid UTF-8: %q", got)
	}
	if got != "and Samantha’s-..." {
		t.Fatalf("got %q, want %q", got, "and Samantha’s-...")
	}
}
