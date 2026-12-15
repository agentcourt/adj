# Procedure Execution

ADC divides formal procedure from runtime work.  [`engine/ADC/Core.lean`](../engine/ADC/Core.lean) defines the court state, request and action types, validators, role views, opportunity generation, decision authorization, and state transitions.  [`engine/Main.lean`](../engine/Main.lean) is the executable entry point: it reads one JSON request from standard input, dispatches on `request_type`, and writes one JSON response line, and the Go runtime starts one engine process per request.  The Go runtime owns model and Role API interaction, support operations, deadlines, attempt limits, file storage, event recording, and output publication.

## Lean requests

| Request | Result |
| --- | --- |
| `initialize_case` | Validates the complaint summary and attachments, then records the complaint, its attachments, and the jurisdictional allegations in the supplied initial state. |
| `role_view` | Returns the portion of the state visible to one role. |
| `next_opportunity` | Returns the lowest-priority open opportunity or a terminal result. |
| `agenda` | Returns every open opportunity after pass filtering. |
| `apply_decision` | Validates one pass or legal-tool decision against the current opportunity. |
| `step` | Applies one authorized or deterministic `CourtAction` to the supplied state.  The engine treats a request with an absent or unrecognized `request_type` as a `step` request. |

Opportunity generation constructs the complete agenda, assigns the positional identifiers `o1`, `o2`, and so on, and then removes passed opportunities.  Each opportunity states its role, phase, priority, pass behavior, allowed tools, payload constraints, and optional deterministic action.  The identifiers remain stable when pass filtering removes an earlier entry from the same agenda.

A transient pass records the opportunity identifier in `passed_opportunities`, and the next case change clears that list.  After a production request, each unproduced case file has its own production opportunity with the pass effect `case_file_production`.  A pass on that opportunity appends a `pass_case_file_production` trace citing FRCP 34.  Its outcome names the producing party, receiving party, file, and request, as in `plaintiff:defendant:file-0002:rfp:1`.  The decline records the opportunity identifier and advances `state_version` without clearing the passes recorded earlier.  `availableOpportunities` omits the declined file's production opportunity for the rest of the case and applies that omission after identifier assignment, so the decline renumbers no other opportunity.  A file imported later receives its own production opportunity.

Lawyer opportunities include file import as an additional choice when the role permits it.  Importing leaves the pending legal action available.  `constraints.by_tool` supplies payload constraints for named tools, replacing the opportunity-level constraints for those tools.  Import uses an empty entry so fixed fields for the pending filing apply only to that filing.

`apply_decision` checks the supplied state version, opportunity identifier, role, decision kind, tool name, and fixed payload constraints.  A pass changes state according to the opportunity's `pass_effect`.  A tool decision returns the exact `CourtAction` that the runtime may execute.  `step` checks that action against the state and returns either an updated state or a structured rejection.  A docket entry separates its display description from typed fields.  Procedural matching and limits use the typed fields for parties, discovery generations, and motion indexes.

## Runtime execution

The runner retains the authoritative state and requests one opportunity at a time.  For a direct role, it builds the role prompt and accepts support-tool calls until the role submits a decision.  For an external role, the Role API exposes the same visible state, opportunity, support operations, and legal-tool schemas.  The runner sends each submitted decision to `apply_decision` before changing state.

Support operations read case data, store work notes, or manage case files.  The case and case-file reads use the Lean role view, while `explain_decisions` and `get_juror_context` read the runner's authoritative state.  Legal actions enter the Lean transition path.  An invalid legal decision leaves the opportunity open while its attempt allowance remains.  An accepted pass updates the state returned by `apply_decision`.  An accepted tool decision produces a `CourtAction`, which the runner executes through `step`.

## Replay

The `adc.replay-certificate.v1` record distinguishes deterministic steps from opportunity decisions.  A deterministic transition stores its `CourtAction`.  An opportunity pass stores the complete `apply_decision` request and no executed step.  An opportunity tool transition stores that request and the exact executed step.  Replay calls `apply_decision`, requires the returned action to equal the recorded step, and then applies the step.  The verifier compares the replayed state with the certificate claim and `state.json`.

The maintained proof tree imports `ADC.Core` rather than the JSON executable.  Its theorems cover validation, opportunity and role authority, state preservation, replay reachability, and selected terminal consequences.  Evidence truth, legal reasoning quality, external execution attestation, and file-byte custody require evidence outside the Lean transition proof.

The [short request-loop diagram](../analysis/lean-simple-flow.md) and [complete control-flow diagram](../analysis/lean-complete-flow.md) show these boundaries.
