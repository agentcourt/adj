# AAR Case Failures

## Ownership

The AAR process owns the case.  It owns the current opportunity, phase, deadline, remaining attempts, evidence state, filings, council state, votes, events, final result, and failure state.  External clients act through the case-owned HTTP APIs, while the case process determines every arbitration consequence.

An opportunity is the unit that can fail because a participant did not act correctly.  The case process detects deadline expiration and exhausted invalid-attempt budgets, while an external client can report its own failure through the applicable API.  AAR records these procedural facts in case state rather than treating them as process faults.

## Rules

A lawyer opportunity failure fails the case.  This applies to plaintiff and defendant opportunities.  When the lawyer misses the deadline or exhausts attempts, AAR records the failed opportunity and sets the case to a terminal failed state.

A council-member opportunity failure fails that member and leaves the case running.  AAR records the failed opportunity, marks the member `failed`, and continues deliberation with the remaining seated members.  If fewer seated members remain than `required_votes_for_decision`, the case closes with resolution `no_majority` once every remaining seated member has voted in that round.  The failed member's role API reports `status: "failed"` from then on.

| Council failure reason | Cause |
| --- | --- |
| `deadline_expired` | The opportunity deadline passed before a valid vote. |
| `attempts_exhausted` | Invalid responses or tool calls used the invalid-attempt budget. |
| `request_failed` | A direct-backend provider request ended in a classified provider error that was not a timeout.  The removal event records the class. |
| `agent_exited` | A supervising process reported through `/councilapi/v1/fail` that the member's agent exited before voting. |
| `agent_output_limit_exceeded` | A supervising process reported through `/councilapi/v1/fail` that the member's agent exceeded its output byte limit. |

A system failure is a fault in AAR rather than in a participant's input.  Storage failure, invalid internal state, Lean execution failure, API startup failure, and similar faults mean the process could not run AAR correctly.  Such a fault during startup, a participant operation, or a Lean call ends the process with a nonzero exit status, and AAR records no participant failure for it.

## Lean Engine

Go detects opportunity failure.  The role API owns deadlines, invalid-attempt counting, stale opportunity checks, role checks, request-size limits, and tool-argument validation.  When a deadline expires or attempts reach zero, Go sends a procedural transition to Lean with the opportunity id, role, phase, failure reason, and supporting details.  Every Lean call has the configured engine-call timeout.

An action call uses the earlier of the opportunity deadline and the engine-call timeout.  If the action reaches the opportunity deadline, AAR discards its response and sends one `deadline_expired` transition through a fresh engine call.  The deadline transition uses the case context and the full engine-call timeout.  An engine timeout before the opportunity deadline is a runtime failure.

Lean owns the case-state transition.  For a lawyer failure, Lean accepts a `fail_opportunity` action that records the failed opportunity and moves the case to `status: "failed"`.  For a council-member failure, the same action records the failure reason, opportunity, and message on the member, sets the member's status to `failed`, and returns the next state.

Lean rejection of a valid procedural failure request is a system error.  The Go process does not construct a fallback state after Lean rejects the transition.  It reports the engine rejection as a runtime failure because AAR could not advance the case under its rules.

## API Reporting

An invalid tool call that leaves attempts returns `ok: false`, a precise error object, and the active turn with its remaining time and remaining attempts.  The opportunity remains active.  The client can retry without asking any other endpoint what changed.

HTTP parsing, case and role identity, active-turn selection, stale opportunity ids, and deadline checks do not consume an invalid attempt.  After a valid `/do` request resolves to the active opportunity, an unknown tool or invalid tool argument is participant input and consumes one attempt.  The API reports those errors as `tool_failed`, and successful exhaustion completes the procedural failure transition without returning a runtime error through the turn.

The case context owns a parsed and identity-validated POST mutation.  A client disconnect suppresses its response while the mutation continues to completion.  Case cancellation stops an active Lean call and returns a runtime failure to a connected client.

An execution, storage, integrity, publication, manifest, event-recording, or internal-state error consumes no attempt and completes the active turn.  The API reports `runtime_failure`, and the same error passes through the turn result to the case runner.  A Lean execution error, a Lean rejection after Go has validated the action, or an accepted Lean response without a valid next state belongs to this class.

The direct council backend retries malformed provider responses and Go-invalid vote payloads within the member's invalid-attempt budget.  Once Go validates a vote, a Lean execution error or rejection stops the proceeding as a runtime error rather than consuming another provider attempt or failing the member.  This division keeps participant attribution at the input boundary and treats Go/Lean disagreement as a process fault.

Observer tools have no active turn or invalid-attempt budget.  Observer input validation returns `tool_failed`, while evidence storage, hash, or read failure returns `runtime_failure` to that HTTP request.  An Observer runtime failure does not terminate the case because the Observer API has no run-level fatal-error channel.

When a lawyer opportunity failure makes the case terminal, every role API reports the failed case.  `get`, `wait`, `status`, and `result` return `status: "failed"` and include the same structured failure object.  An external client can therefore stop without interpreting the event stream.

When a council member fails, that member's `get` and `wait` responses report `status: "failed"` and `failure_scope: "member"` with the failure object and no tools.  The MCP wait tool answers that response with the `mcp.wait.member_failed` text, which tells the member that its seat failed, that the case continues, and that it should stop acting.  Other council members and lawyers see the case as running unless AAR has reached a separate terminal rule, and the event log records `opportunity_failed` and `council_member_removed` for the member.

## Process Reporting

The `aar case` process reports a procedural case failure as a normal terminal case result on stdout and exits `0`.  The stdout object uses `status: "failed"` and includes an `error` string and a structured `failure` object.  A nonzero exit means the process could not run AAR correctly.

The `error` string repeats the failure message.  The runtime's default message names the role, opportunity id, and reason, while a lawyer deadline produces a message such as `plaintiff lawyer opportunity timed out after 15m0s`.  The `failure` object carries the same fact as machine-readable fields, as in this abbreviated summary.

```json
{
  "status": "failed",
  "run_id": "run-case-123",
  "error": "plaintiff lawyer opportunity timed out after 15m0s",
  "failure": {
    "type": "opportunity_failed",
    "role": "plaintiff",
    "phase": "arguments",
    "opportunity_id": "arguments:plaintiff",
    "reason": "deadline_expired",
    "message": "plaintiff lawyer opportunity timed out after 15m0s"
  }
}
```

`caseRunSummary` in `arb/runtime/cmd/aar/case.go` defines this object.  It also carries `out_dir`, `provider` accounting, `votes_for`, and `votes_against`, and it carries `result` and `error_class` when they are set.  The case ID, the phase, and the final state appear only in `run.json`, as `case_id`, `phase`, and `final_state`.

A council-member failure produces no terminal failed case result.  The process records the member failure in events and in the member's status in case state, then continues to the next opportunity.  When the case closes, the stdout object reports the arbitration result, and the events and final state retain the council-member failure.
