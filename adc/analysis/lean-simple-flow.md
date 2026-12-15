# Lean request loop

Mermaid source: [`lean-simple-flow.mmd`](lean-simple-flow.mmd).

This diagram summarizes the Lean request cycle.  The runner holds the authoritative `CourtState` and sends the Lean engine one request at a time.  `initialize_case` records the complaint, its attachments, and the jurisdictional allegations in the supplied initial state.  `role_view` returns the role-scoped view.  `next_opportunity` returns the current opportunity.  `apply_decision` validates a pass or a tool decision.  `step` applies an accepted action and returns the updated state.

The lower loop shows the execution cycle.  An agent sees its role view and one constrained opportunity and submits a pass or a tool decision.  An invalid submission returns an error with `actor_message` and leaves the state unchanged.  A valid pass returns the updated state from `apply_decision`.  A valid tool decision returns an accepted action, which the runner executes with `step` before it asks for the next opportunity.

The diagram omits action families, opportunity families, and support operations, which the [Lean control flow](lean-complete-flow.md) and [role-view enforcement](role-view-enforcement.md) diagrams show.  Its Mermaid source labels `initialize_case` as seeding the court profile, which the caller supplies in the initial state.  It also routes a recorded pass through `step`.
