# Open Items

This file lists approved work that is not done in `adj`.  The decisions came from the `adjudication` repository, where the work was planned before `adj` became its successor.  Each row gives the decision with its date and the state of the work in `adj`.

## Approved work

| Work | Decision | State in adj |
| --- | --- | --- |
| Juror failure action | A juror that uses up its three attempts is handled as other juror failures are, through a new engine action that records the real cause: a candidate is replaced and a deliberating juror is removed (2026-12-12). | The role API sends exhausted attempts to `handleOpportunityResponseError` (`adc/runtime/runner/roleapi.go`), which records `process_juror_timeout`.  The engine has no action for the real cause. |
| Docket view after jury selection | After the jury is sworn, the lawyer view omits voir dire docket entries.  The lawyer instructions state that `get_juror_context` returns each juror's questionnaire and voir dire answers (2026-12-12). | Not started. |
| OpenClaw Gateway test | One AAR run with an OpenClaw lawyer started through a Gateway, in a test copy of the AAR runner, checking case tools, search, and filings.  The change to all three runners then comes back for approval (2026-12-12). | Not started.  In `adjudication`, `openclaw agent --local` gave the model no hosted search, and a Gateway-backed turn did. |

## Designs to draft

| Design | Scope |
| --- | --- |
| Authorization for the private case APIs | `adj` gives each assignment a signed MCP capability (`internal/mcpcap`), so the MCP servers already limit case, role, and member.  The private case APIs behind them still take the role from the `role_id` query parameter (`adc/runtime/runner/roleapi.go`, `arb/runtime/proceeding/lawyerapi.go`). |
| Protective-order file access | Define how an order's scope and target restrict file lists, text reads, byte reads, attachments, artifacts, and record views. |
