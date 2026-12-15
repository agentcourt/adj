# Protective-Order File Access

Status: draft for review, 2026-12-14.

ADC records protective orders and enforces none of their terms: every role can list, read, and attach every case file while an order is active.  This design proposes structured order terms and enforcement in the Lean role view, which four of the runtime's file operations already consult.  The remaining paths that bypass the view need their own checks.

## Current Behavior

The engine stores an order as `ProtectiveOrder` with free-text `scope` and `target`, a list of `allowed_roles`, a note, and `active` and `lifted_at` fields (`engine/ADC/Core.lean`).  Only the judge may enter or lift an order, and the scheduler offers entry once during pretrial and lifting after discovery responses.  [Protective Orders](protectiveorders.md) states that the runtime's file-access and role-view checks ignore the orders, and the [ARCP matrix](ARCP-matrix.md) lists enforcement as a gap.  A case file record carries `file_id`, `label`, `imported_by`, hash, size, and storage path, and no visibility field.

`viewForRole` gives the judge and clerk the full state and gives every other role `publicCaseJson`, which includes every case file.  The runtime's file operations differ in how they check access:

| Operation | Current check | Effect of filtering the Lean view |
| --- | --- | --- |
| `list_case_files` | Files in the Lean role view | Enforced |
| `read_case_text_file` | File must be in the Lean role view | Enforced |
| `read_case_file_bytes` | File must be in the Lean role view | Enforced |
| `request_case_file` (attaches the file to the model input) | File must be in the Lean role view | Enforced |
| `get_case` | Returns the Lean role view | Enforced for `case_files`; docket text still names the file |
| `offer_case_file_as_exhibit` | File exists in the raw state | Not enforced |
| `get_juror_context` | No role check | Unrelated to files; any juror can read any other juror's questionnaire and voir dire answers |
| `get_case_result` and `/roleapi/v1/result` | Unredacted final state | Not enforced |
| Run artifacts (`submitted-evidence/`, reports) | Every file | Not enforced |
| Juror prompt | Raw-state docket | Docket entries only |

## Proposed Terms

An order's `target` and `scope` become structured fields that the engine can evaluate.  `target` lists the protected `file_id` values.  `scope` lists the restricted access classes: `content` (text, bytes, and model attachments), `exhibit` (offering the file as an exhibit), and `publication` (run artifacts and the final result).  `allowed_roles` keeps its meaning: roles outside the list lose the restricted access to the target files while the order is active.  The judge and clerk always keep access.

The engine adds one function, `fileAccessAllowed state role fileId accessClass : Bool`, and uses it in three places.  `viewForRole` omits protected files from `case_files` for a role without `content` access.  Validation of `offer_case_file_as_exhibit`, which moves into a Lean check, rejects an offer without `exhibit` access.  A new `role_file_access` engine request answers the runtime's question for the artifact writer and the result endpoint.  Proofs show that a role outside `allowed_roles` never receives a protected file in its view while the order is active, and that lifting the order restores access.

## Options

| Option | Effect | Cost |
| --- | --- | --- |
| (a) Structured terms, enforced in Lean | The four view-based operations enforce the order with no runtime change.  The exhibit offer, result, and artifacts call the engine.  Proofs cover the view rule. | About two and a half days: Lean structure, actions, view filter, and access request (one day); runtime exhibit, result, and artifact checks (one day); tool schemas, judge prompts, documents, and tests (half a day). |
| (b) Structured terms, enforced in Go | The same rules, written in the runtime only. | About one and a half days.  Enforcement sits outside the verified engine, while the documents describe visibility as Lean-backed. |
| (c) Record only | The current behavior, with the gap documented. | None. |

## Recommendation

I recommend (a).  The Lean role view already controls four of the file operations, so one engine rule covers most reads, and the proofs can state the guarantee.  The `get_juror_context` gap is separate from protective orders, and I recommend limiting that tool to the lawyers, judge, and clerk in the same change.

## Questions for Review

1. Which roles should an order be able to exclude: the opposing party, jurors, observers, or all of these?  In ADC a lawyer agent represents the party directly, so an "attorneys' eyes only" order has no separate client to exclude.
2. Should a `publication` restriction withhold the file bytes from `submitted-evidence/` and the reports, or also the file's metadata and docket text?
3. Should an exhibit admitted before an order remain visible to jurors after the order is entered?
4. Should the existing free-text `scope` and `target` fields be replaced, or kept as a description beside the new structured fields?
