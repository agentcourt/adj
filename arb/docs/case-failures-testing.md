# AAR Case-Failure Testing

## Scope

These tests cover the failure behavior specified in [AAR Process and HTTP Specification](aar-spec.md) and [AAR Case Failures](case-failures.md).  Black-box tests run `aar case`, interact through its private Lawyer API, inspect its output, and check its result.  Handler and proceeding tests exercise council-member failure directly.

The tests distinguish participant failure from process failure and verify that output artifacts preserve the same facts reported through HTTP and stdout.  Lawyer failure ends the case while `aar case` still returns success.  Council-member failure records the member failure and lets the proceeding continue.

## Test Setup

The black-box fixture in `runtime/cmd/aar/blackbox_test.go` requires `.bin/aar` and `.bin/aarengine` under `arb/` and skips when either is missing.  The lawyer-failure tests call the `aar case` command function in the test process with `--caseapi-addr 127.0.0.1:0`, poll `case-manifest.json` until `case_api_base` is set, and append `/lawyerapi/v1` for Lawyer API calls.  The runtime-failure test starts `.bin/aar` as a child process.

The fixture writes a small complaint, a three-member policy with one deliberation round, and a three-record pool in a temporary directory, which it keeps and logs when a test fails.  A local fake of the OpenAI Responses API answers the council availability checks, so the tests make no external network request.  The handler tests call the Council API handlers through `httptest` and inspect the resulting case state and events.

## Test Matrix

| ID | Test | Case | Required result |
| --- | --- | --- | --- |
| LF-1 | `TestBlackBoxLawyerAttemptFailureDirectCase` | Lawyer exhausts a one-attempt budget | `aar case` returns no error; the stdout summary reports `status: "failed"` with role `plaintiff` and reason `attempts_exhausted`; `run.json` reports a failed case; events contain `opportunity_failed`. |
| LF-2 | `TestBlackBoxLawyerDeadlineFailureDirectCase` | Lawyer deadline expires | `aar case` returns no error; the stdout summary reports `status: "failed"` with role `plaintiff` and reason `deadline_expired`; `run.json` reports a failed case; events contain `opportunity_failed`. |
| CF-1 | `TestCouncilFailRecordsMemberFailure`, `TestCouncilFailRecordsOutputLimitReason` | Supervisor reports `agent_exited` or `agent_output_limit_exceeded` | The active turn completes; the member records `status: "failed"` and the reason; the response identifies the member and reason. |
| CF-2 | `TestCouncilWaitReturnsFailedForFailedMember` | Failed member waits again | The response has `status: "failed"`, `failure_scope: "member"`, no tools, and the stored failure object. |
| CF-3 | `TestExecuteCouncilOpportunityFailsMemberAfterRepeatedOversizeResponses` | Direct council member exhausts response attempts | The member records `attempts_exhausted`; events preserve the invalid-response cause. |
| CF-4 | `TestRemoveTimedOutCouncilMemberRecordsEvent` | Direct council member deadline expires | The member records `deadline_expired`; events contain `opportunity_failed` and `council_member_removed`. |
| CF-5 | `TestRemoveRequestFailedCouncilMemberRecordsEvent` | Direct council provider request fails | The member records `request_failed`; the removal event carries `error_class: "provider_request"`, and the run keeps that class as its last provider error class. |
| RF-1 | `TestBlackBoxRuntimeFailureUsesNonzeroExit` | Complaint path is missing | The child exits nonzero; stdout reports `status: "error"`; stderr has no case API listener line. |

## Lawyer Failure Tests

LF-1 runs `aar case` with `--invalid-attempt-limit 1` and waits for the plaintiff turn through `GET /lawyerapi/v1/wait`.  It submits `submit_decision` with the active opportunity id and an empty opening-statement payload.  The Lawyer API returns `ok: false`, and the case reaches terminal failed status because the invalid-attempt budget is exhausted.

LF-2 runs the same command with `--lawyer-timeout-seconds 1`, observes an active plaintiff turn, and submits no decision.  The command must return after the deadline without error.  Both tests check the stdout summary's `failure.role` and `failure.reason`, the `status` in `run.json` and its final case state, and the `opportunity_failed` event.

## Council-Member Failure Tests

CF-1 calls `POST /councilapi/v1/fail` for the active member and opportunity.  The handler must complete the turn, mark that member failed, and return a structured failure with the recorded reason.  `TestCouncilFailRejectsWrongCurrentTurn` and `TestCouncilFailRejectsStaleOpportunity` require that a report from another member or for a stale opportunity leaves the active turn open, and `TestCouncilFailAfterDeadlineRecordsDeadlineExpiration` requires that a report after the deadline records `deadline_expired` without charging an attempt.

CF-2 asks the Council API to wait after case state records a failed member.  The response must report failed status, identify the member and reason, and expose no tools.  This response lets an external council client stop without interpreting the event stream.

CF-3 drives the direct council executor with repeated oversized responses until it exhausts the invalid-attempt budget.  The executor must mark the member failed and record the cause in the failure events.  CF-4 and CF-5 invoke the timeout and provider-request removal paths and require the same state and event structure with their reasons.

## Runtime-Failure Test

RF-1 starts `.bin/aar case` with a missing complaint path.  The process must exit nonzero and write a stdout summary with `status: "error"`.  Stderr must not announce a case API listener because startup failed before the process could accept API calls.

## Running the Tests

`make build` under `arb/` creates the binaries that the black-box fixture requires, and `go test ./runtime/...` from `arb/` then runs every test named above.  The root `make test` runs `go test ./...`, which includes them.  All inputs are local and deterministic, and no test uses live model credentials.
