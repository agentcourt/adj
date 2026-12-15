# Open Items

This file lists approved work that is not done in `adj`.  The decisions came from the `adjudication` repository, where the work was planned before `adj` became its successor.  Each remaining item is a design to draft for review.

## Designs to draft

| Design | Scope |
| --- | --- |
| Authorization for the private case APIs | Draft: [Case API Authorization](docs/case-api-authorization.md).  `adj` gives each assignment a signed MCP capability (`internal/mcpcap`), so the MCP servers already limit case, role, and member.  The private case APIs behind them still take the role from the `role_id` query parameter (`adc/runtime/runner/roleapi.go`, `arb/runtime/proceeding/lawyerapi.go`). |
| Protective-order file access | Draft: [Protective-Order File Access](adc/docs/protective-order-access.md).  Define how an order's scope and target restrict file lists, text reads, byte reads, attachments, artifacts, and record views. |
