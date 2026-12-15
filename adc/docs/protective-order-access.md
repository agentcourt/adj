# Protective-Order File Access

Status: implemented 2026-12-14.

ADC enforces protective-order terms on case-file access in Lean, through the role view and the engine's exhibit check, and the same view limits jurors to admitted exhibits.  A party may move for an order, and the judge grants or denies the motion.  This document records the decisions behind the implementation, the enforcement points, and the proofs.  The [Protective Orders](protectiveorders.md) guide describes the order terms and actions for case participants.

## Previous Behavior

Before 2026-12-14 the engine stored an order with free-text `scope` and `target` and enforced none of its terms.  Every role could list, read, and offer every case file while an order was active, and jurors could read every imported file, including discovery productions never offered.  Only the judge could enter or lift an order, and generated cases gave the judge no protective-order tools, so no generated case entered one.  `get_case_result` returned the unredacted final state to every ADC assignment, and any role could call `get_juror_context`.

## Decisions

The implementation follows these decisions, made on 2026-12-14.

| Question | Decision |
| --- | --- |
| Enforcement | In Lean, through the role view and the exhibit check |
| Juror file access | Admitted exhibits only |
| Party motion | A party may move for an order, and the judge grants or denies it and sets the terms |
| Importing party | The role that imported or produced a file always keeps access |
| Docket and traces | Unchanged by an order, which protects file content and exhibit use |
| Exhibit admitted before an order | Jurors keep access and deliberate on the full admitted record |
| Free-text fields | `scope` and `target` become structured lists, and `note` keeps the description |
| Publication | No publication class.  A protective order governs access among case participants.  Sealing the public record takes a separate motion under local rules (for example, N.D. Cal. Civil L.R. 79-5), which ADC does not implement.  `adjudicate case-record --publish-dir` therefore publishes protected files. |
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
| Role view `case_files` | `viewForRole` keeps only files the role has `content` access to.  `list_case_files`, `read_case_text_file`, `read_case_file_bytes`, `request_case_file`, and `get_case` read this view. |
| `offer_exhibit` | The engine rejects an offer without `exhibit` access, and exhibit opportunities list only files the party may offer. |
| Exhibit admission | The exhibit file event records `admitted` as a field, from which the engine derives the admitted exhibits. |
| `get_case_result` | The Role API returns the caller's role view of the final state.  The run result and certificate keep the full state. |
| `get_juror_context` | Absent from the juror's tool list and refused for the juror role. |
| Docket, traces, run record | Unchanged by an order.  A juror's view separately omits decision traces and docket entries outside the jury record. |

## Party Motion

`move_for_protective_order` lets the plaintiff or the defendant ask for an order with `target`, `scope`, `allowed_roles`, and a `reason`.  The scheduler offers each party one motion opportunity during pretrial once the case has at least one case file, and a pass closes that party's opportunity.  No motion opportunity opens while another motion is pending.  `decide_protective_order_motion` lets the judge grant or deny the pending motion with reasoning, and a grant carries the order terms, which may differ from the motion's.  The judge also has an opportunity to enter an order without a motion until any order is entered, when the scenario's judge role lists `enter_protective_order`.  After the responses to requests for production and requests for admission, the judge receives one lift opportunity for each active order, which a pass closes.  Generated cases give each party the motion tool and the judge the ruling and lift tools.

## Proofs

`engine/Proofs/ProtectiveOrders.lean` proves general theorems about the access rule and the view.  Every file in a role's view has `content` access for that role, a juror's view holds only admitted exhibits, and a juror can never offer an exhibit.  A party excluded by an active order never sees a protected file it did not import or produce, and a non-juror role whose access no active order restricts has that access.  The same module checks fixed example cases by evaluation: the engine rejects an order with no allowed role, an unknown file, or an unknown use, a motion outside pretrial, and a second motion by the same party.  The examples also show that a grant enters an order, a denial enters none, and lifting an order restores the excluded party's access.  No theorem covers the rejection of an exhibit offer without `exhibit` access in `offer_exhibit`.
