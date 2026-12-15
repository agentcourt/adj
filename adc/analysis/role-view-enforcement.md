# Role-view enforcement

Mermaid source: [`role-view-enforcement.mmd`](role-view-enforcement.mmd).

This diagram describes how the runner keeps a direct or external role inside its view of the case.  The runner asks Lean for `role_view(state, role)` and builds the prompt from the returned view, the role preamble, the tool cards, and the current opportunity.  External roles receive the same information through the Role API, which the `adc-mcp` MCP server exposes to agents.

Inside the loop, the agent may call support operations before it submits a decision.  Every role may call `get_case`, `explain_decisions`, `list_case_files`, `read_case_text_file`, and `request_case_file`, every role except a juror may call `get_juror_context`, and Role API clients may also call `read_case_file_bytes`.  `get_case` and the case-file operations read the Lean role view, so a role reaches only the files and docket entries that view allows.  `explain_decisions` and `get_juror_context` read the runner's authoritative state.  `explain_decisions` returns every decision trace, including to a juror, whose role view has none, and `get_juror_context` returns one juror's questionnaire and voir dire answers.

When the agent submits a pass or a legal tool call, through `submit_decision` for an external role, the runner asks Lean to apply the decision to the current opportunity.  If Lean rejects the decision, the runner returns the `StepErr` correction message to the same agent, and the opportunity remains open.  If Lean accepts a pass, `apply_decision` returns the updated state.  If Lean accepts a tool decision, the runner executes the action with `step` and receives the updated state.

The Mermaid source lists `get_juror_context` among the support operations of every role and omits `explain_decisions` and `read_case_file_bytes`.  It also routes every support call through Lean visibility checks.  The two operations that read the runner's state bypass those checks.
