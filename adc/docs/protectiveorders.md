# Protective Orders

ADC lets a party move for a protective order, lets the judge enter, grant, deny, and lift orders, and enforces an active order's terms on case-file access.  The [Lean core](../engine/ADC/Core.lean) implements the actions, the access rule, and the role view, and the [runtime tool schemas](../runtime/runner/tools.go) expose the arguments.  [Protective-Order File Access](protective-order-access.md) records the decisions behind the implementation, its enforcement points, and its proofs.

## Order Terms

An order names its terms in three lists.  The engine trims entries, removes empty and repeated entries, and requires each list to be nonempty.

| Field | Meaning |
| --- | --- |
| `target` | Protected case-file IDs.  Each must name an existing case file. |
| `scope` | Restricted uses: `content` (listing, text, bytes, and model attachments) and `exhibit` (offering the file as an exhibit). |
| `allowed_roles` | Roles that keep the restricted uses: `plaintiff`, `defendant`, `judge`, `clerk`, `juror`, or `observer`. |

The engine assigns order IDs in sequence (`po-1`, `po-2`, and so on) and records each order with `active: true`.  The recorded entry and lifting dates use the case's `filed_on` value.

## Actions

| Action | Role | Effect |
| --- | --- | --- |
| `move_for_protective_order` | Plaintiff or defendant, pretrial | Files a motion with `movant`, the order terms, and a `reason`.  One motion may be pending, and each party may move once. |
| `decide_protective_order_motion` | Judge | Grants or denies the pending motion, named by `motion_index`, with `disposition` (`granted` or `denied`) and `reasoning`.  A grant carries the order terms, which may differ from the motion's, and enters the order. |
| `enter_protective_order` | Judge | Enters an order with the terms and a `note`.  The engine accepts an order without a note, but the tool schema requires one. |
| `lift_protective_order` | Judge | Marks the named order inactive, with an optional `note`. |

Each action appends a docket entry and a decision trace, which cites FRCP 26(c)(1) for a motion or ruling and FRCP 26(c) for entry or lifting.  During pretrial, once the case has a case file, the scheduler offers each party one motion opportunity, and a pass closes it.  It offers the judge a ruling opportunity while a motion is pending and an opportunity to enter an order until an order has been entered.  After the responses to requests for production and requests for admission, it offers the judge one lift opportunity for each active order, which a pass closes.  Generated cases give each party `move_for_protective_order` and the judge `decide_protective_order_motion` and `lift_protective_order`.  The judge's own `enter_protective_order` is offered only in scenarios whose judge role lists it.  FRCP 26(c)(1) requires the movant to certify good-faith conferral.  ADC records no certification, because its lawyers have no channel outside court actions.

## Access Rule

`fileAccessAllowed` decides each use of a case file:

1. The judge and the clerk are always allowed.
2. A juror may read exactly the admitted exhibits and may offer none.  Orders do not change a juror's access, so jurors deliberate on the full admitted record.
3. The role that imported or produced the file is always allowed.
4. Any other role is denied a use when an active order lists the file in `target` and the use in `scope` and omits the role from `allowed_roles`.

The Lean role view keeps only the files the role may read, so `list_case_files`, `read_case_text_file`, `read_case_file_bytes`, `request_case_file`, and `get_case` follow the rule.  The engine rejects an exhibit offer without `exhibit` access, and exhibit opportunities list only files the party may offer.  The exhibit file event records `admitted`, from which the engine derives the admitted exhibits.

## Limits

An order protects file content and exhibit use only.  Docket entries and decision traces keep naming protected files.  The run record keeps every file's bytes, and `adjudicate case-record --publish-dir` publishes protected files, because sealing the public record takes a separate motion under local rules, which ADC does not implement.

The procedural references are [ARCP Rule 26](ARCP.md#rule-26-duty-to-disclose-general-provisions-governing-discovery) and [ARCP Rule 87](ARCP.md#rule-87-agent-assisted-litigation-orders).  [Theorems](theorems.md) lists the access-rule theorems in `Proofs/ProtectiveOrders.lean`.
