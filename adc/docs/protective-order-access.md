# Protective-Order File Access

Status: implemented 2026-12-14.

ADC recorded protective orders and enforced none of their terms: every role could list, read, and offer every case file while an order was active.  This design gives an order a list of protected files and a list of restricted uses, lets a party move for an order, and enforces the terms in the Lean role view and in the engine's exhibit check.  The same view limits jurors to admitted exhibits.

## Previous Behavior

The engine stored an order as `ProtectiveOrder` with free-text `scope` and `target`, a list of `allowed_roles`, a note, and `active` and `lifted_at` fields (`engine/ADC/Core.lean`).  Only the judge could enter or lift an order, and the scheduler offered entry during pretrial with the fixed ID `po-0001` and lifting after discovery responses.  A case file record carries `file_id`, `label`, `imported_by`, hash, size, and storage path, and no visibility field.  `viewForRole` gave the judge and clerk the full state and every other role `publicCaseJson`, which includes every case file, the docket, and the decision traces.

| Path | Previous check |
| --- | --- |
| `list_case_files`, `read_case_text_file`, `read_case_file_bytes`, `request_case_file` | File must be in the Lean role view |
| `get_case` | Returns the Lean role view |
| `offer_case_file_as_exhibit` | File exists in the raw state; the engine's `offer_exhibit` rejects an unknown file ID |
| `get_case_result` | Unredacted final state, for every ADC assignment |
| `get_juror_context` | Any role, any juror ID |
| Juror tools | Every imported file, including discovery productions never offered |

## Decisions

The user made these decisions on 2026-12-14.

| Question | Decision |
| --- | --- |
| Enforcement | In Lean, through the role view and the exhibit check |
| Juror file access | Admitted exhibits only |
| Party motion | A party may move for an order; the judge grants or denies it and sets the terms |
| Importing party | The role that imported or produced a file always keeps access |
| Docket and traces | Unchanged; an order protects file content and exhibit use |
| Exhibit admitted before an order | Jurors keep access; jurors deliberate on the full admitted record |
| Free-text fields | `scope` and `target` become structured lists; `note` keeps the description |
| Publication | No publication class.  A protective order governs access among case participants; sealing the public record takes a separate motion under local rules (for example, N.D. Cal. Civil L.R. 79-5), which ADC does not implement.  `adjudicate case-record --publish-dir` therefore publishes protected files. |
| `get_case_result` | Returns the caller's Lean role view of the final state |
| `get_juror_context` | Lawyers, judge, and clerk only |
| Earlier certificates | The new pretrial turns change the opportunity sequence, so earlier ADC certificates replay only with the engine from their own commit |

## Order Terms and Access Rule

An order's `target` lists the protected `file_id` values, and its `scope` lists the restricted uses: `content` (listing, text, bytes, and model attachments) and `exhibit` (offering the file as an exhibit).  `allowed_roles` lists the roles that keep the restricted uses.  The engine assigns order IDs in sequence (`po-1`, `po-2`, and so on).

The engine function `fileAccessAllowed c role fileId use` decides each access:

1. The judge and the clerk are always allowed.
2. A juror is allowed `content` access to a file exactly when the file is an admitted exhibit, and is never allowed `exhibit` use.  Orders do not change a juror's access.
3. The role that imported or produced the file is always allowed.
4. Any other role is denied when an active order lists the file in `target`, the use in `scope`, and omits the role from `allowed_roles`, and is allowed otherwise.

## Enforcement Points

| Path | Enforcement |
| --- | --- |
| Role view `case_files` | `viewForRole` keeps only files the role has `content` access to.  This covers `list_case_files`, `read_case_text_file`, `read_case_file_bytes`, `request_case_file`, and `get_case` with no runtime change. |
| `offer_exhibit` | The engine rejects an offer without `exhibit` access, and exhibit opportunities list only files the party may offer. |
| Exhibit admission | The exhibit file event records `admitted` as a field, from which the engine derives the admitted exhibits. |
| `get_case_result` | The role API returns the caller's role view of the final state.  The run result and certificate keep the full state. |
| `get_juror_context` | Removed from the juror tool list and refused for the juror role. |
| Docket, traces, run record | Unchanged. |

## Party Motion

`move_for_protective_order` lets the plaintiff or the defendant, during pretrial, ask for an order with `target`, `scope`, `allowed_roles`, and a `reason`.  The scheduler offers each party one motion opportunity, and a pass closes that party's opportunity.  Only one motion may be pending at a time.  `decide_protective_order_motion` lets the judge grant or deny the pending motion with reasoning.  A grant carries the order terms, which may differ from the motion's.  The judge keeps an opportunity to enter an order without a motion while no order exists, and receives one lift opportunity for each active order after discovery responses, which a pass closes.  Generated cases had given the judge no protective-order tools, so no generated case had entered an order.  They now give each party the motion tool and the judge the ruling and lift tools.

## Proofs

The proofs state that every file in a role's view has `content` access for that role, that a juror's view holds only admitted exhibits, that a party excluded by an active order never sees a protected file it did not import or produce, that a role regains access once no active order covers the file, and that the engine rejects an exhibit offer without `exhibit` access.

## Estimate

About three and a half days: Lean structures, access rule, view, actions, and scheduler (one and a half days); proofs (one day); runtime result view, juror tool removal, tool schemas, prompts, and tests (half a day); documents and a live ADC run (half a day).
