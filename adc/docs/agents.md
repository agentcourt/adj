# Agents

ADC can handle a procedural role through a direct model call or its case-owned HTTP Role API.  The case process owns Lean state, role-visible views, active opportunities, deadlines, invalid-attempt counts, file access, and final results.  A role receives the current opportunity and can propose one permitted legal act.

## Roles

Plaintiff, defendant, and juror roles can run internally or through the Role API.  Judge and clerk roles remain internal because they perform court-controlled procedural work in the current runtime.  `adc case` and `adc scenario` reject `--external-role judge` and `--external-role clerk`.  The observer role reads status and final results without receiving authority to act.

| Role | Procedural function |
| --- | --- |
| Plaintiff | Plead, conduct discovery, present evidence, argue, and request relief. |
| Defendant | Answer, raise defenses, conduct discovery, present evidence, and argue. |
| Juror | Answer selection questions and vote during deliberation. |
| Judge | Decide motions, control trial, instruct the jury, and enter judgment. |
| Clerk | Record administrative acts, configure the jury, and advance stages. |
| Observer | Read current status and terminal results. |

## Role API

The Role API serves `/roleapi/v1` on the address supplied through `--caseapi-addr`.  Every request identifies the case and role, while juror requests also identify the juror principal.  Repeated `--external-role` flags select the roles whose opportunities wait for API decisions.

| Endpoint | Purpose |
| --- | --- |
| `GET /health` | Report listener readiness. |
| `GET` or `POST /roleapi/v1/status` | Return case status and current-turn information. |
| `GET` or `POST /roleapi/v1/get` | Return the caller's opportunity without waiting. |
| `GET` or `POST /roleapi/v1/wait_for_opportunity` | Wait for an opportunity or terminal status. |
| `GET` or `POST /roleapi/v1/result` | Return the caller's Lean role view of the final state, a failure, or a pending status. |
| `POST /roleapi/v1/do` | Execute a support operation, submit work notes, or submit a decision. |
| `POST /roleapi/v1/fail` | Report failure for the active opportunity, with `reason` `agent_exited`, `agent_output_limit_exceeded`, `agent_reported`, or `court_submission_error_limit`. |

An active response includes the current prompt, opportunity identity, time remaining, attempts remaining, and support-operation budget.  It also reports the legal tools Lean permits for that turn and the schemas for legal and support operations.  The role-visible case view appears once: in the prompt's view section for a lawyer, and in the `view` field for a juror.  Support operations and work notes return a summary of the active opportunity, and `submit_decision` returns the engine's acceptance without the engine case state.  Opportunity IDs are local to a state and can recur.  The caller identifies a turn by its role, principal, `state_version`, and `opportunity_id`, returning both fields with work notes, decisions, or failures.  The MCP adapter supplies these fields.  The API rejects supplied fields that do not match the active turn.  Older clients can omit the state version, but then receive no protection against a reused opportunity ID.

The local launcher starts a separate Pi container for each juror turn, on a Podman network that reaches only the case MCP port and the model gateway port.  Its directory, process logs, and model binding include the principal, state version, and opportunity ID.  An early exit is recorded once for that turn.  A later turn with the same opportunity ID can start and fail independently.  The [jury guide](juries.md#pi-jurors-under-adc-run) describes the container's network and model configuration.

## Prompt construction

Direct and external roles use the same resolved system, opportunity, juror, deliberation, correction, tool-description, and tool-guidance prompts.  The external-role prompt adds the Role API deadline, budgets, and submission instructions around those shared components.  Scenario role instructions and preambles remain case data inserted into the resolved wrappers.

`adc case` and `adc scenario` accept a complete catalog through `--prompt-dir` or partial overrides through repeated `--prompt-file ID=PATH` flags.  The process resolves and validates the catalog before it serves or calls a role.  The [prompt authoring guide](prompts.md) defines the catalog IDs, paths, tokens, and precedence.

## Legal Decisions

Legal acts use the `submit_decision` operation.  A legal-tool decision supplies `kind=tool`, `tool_name`, and `payload`, while an allowed pass supplies `kind=pass` and `reason`.  Lean validates the state version, opportunity id, role, permitted tool set, and payload before accepting the transition.

An invalid decision leaves the same opportunity active while its attempt budget remains.  The response explains the failed validation so that the role can submit a corrected decision.  Exhausting the budget fails an external juror under the [juror-failure rules](juries.md#juror-failure) and ends the case for any other role.

## Record Access and Work Notes

Support operations include case reads, decision explanations, case-file listing, text and byte reads, and provider file attachments.  Lawyers, the judge, and the clerk also receive `get_juror_context`, which returns one juror's questionnaire, voir dire exchanges, and for-cause challenges.  The case reads and file operations return only material in the role's Lean view, independently of prompt construction, and the [protective-order access rule](protectiveorders.md#access-rule) determines the case files in that view.

A lawyer's prompt includes the Lean role view once.  Outside the voir dire phase, the runtime omits the voir dire question, ruling, and answer entries from the docket in that prompt, because `get_juror_context` returns each juror's questionnaire and voir dire answers.  The case state, `get_case`, and the record keep every entry.

A juror's Lean role view holds only the jury record: the [jury guide](juries.md#juror-view) lists its docket entries and case files.  `get_case` returns the same view to a juror.  Jurors receive no `get_juror_context`.

`send_work_notes` stores private planning outside the adjudication record.  Each entry records the case, run, role, optional juror principal, opportunity, and note text in `work-notes.ndjson`.  Facts that affect an adjudicative result must enter the record through a permitted legal act rather than through private notes.

## Failures

Plaintiff or defendant failure ends the case because the active party opportunity cannot continue.  A failed juror candidate is replaced during selection, and a failed deliberating juror leaves the effective concurrence calculation while the nominal jury policy remains in the record.  The [jury guide](juries.md#juror-failure) lists the failure reasons and the cases that end the run.
