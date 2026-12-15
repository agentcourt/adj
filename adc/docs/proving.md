# ADC Proving Notes

## Maintained root

`engine/Proofs.lean` imports every maintained ADC proof module.  Each module reaches `ADC.Core` through its import graph and uses its own namespace below `ADCProofs`.  Building the root rejects duplicate declaration names, and no proof module imports the JSON executable in `Main.lean`.

The maintained tree contains symbolic results, finite computed checks, replay examples, and certificate consequences.  `make prove`, run from `adc/`, builds the root with `lake build Proofs`.

## Opportunity identity and passes

`availableOpportunities` constructs the complete agenda, finalizes its entries, and assigns the identifiers `o1`, `o2`, and so on before it removes passed opportunities.  The identifiers are distinct within one agenda.  Filtering a passed opportunity therefore preserves the identifiers of the remaining entries from that agenda.  `availableOpportunities` removes declined per-file productions after identifier assignment, and `openOpportunities` then removes the opportunities whose identifiers the state records as passed.

An opportunity declares its pass behavior through `pass_effect`.  A transient pass records the opportunity identifier, and `updateCase` clears the recorded identifiers at the next case change.  A Rule 37 pass records the party's current discovery generation, and a Rule 56 pass closes the party's Rule 56 window.  Protective-order motion, protective-order lift, voir dire question, for-cause challenge, and peremptory challenge passes append a pass trace.  These passes change the case through `updateCase`, which clears the recorded identifiers.  A `case_file_production` pass appends a `pass_case_file_production` trace and records the opportunity identifier without clearing the identifiers recorded earlier.  `recordOpportunityPassFor_case_file_production_keeps_passes` states that effect, and `availableOpportunities_excludes_declined_productions` states that no declined production reenters the agenda.  The pass proofs state these effects separately from executable tool decisions.

## Decision and replay authority

`applyDecision` validates the state version, current opportunity identifier, role, decision kind, allowed tool, and fixed payload constraints.  A pass may return an updated state.  A tool decision returns the exact authorized `CourtAction` without applying it.

Replay certificates use `adc.replay-certificate.v1`.  A recorded opportunity tool decision contains the decision request and the exact executed step.  Replay calls `applyDecision`, compares the authorized action with that step, and applies the step only when they are equal.  A recorded pass must omit an executed step and replays the state returned by `applyDecision`.  Deterministic runtime actions remain direct `step` transitions.

This certificate structure establishes that each recorded opportunity action came from the recorded current opportunity under the recorded role policy.  The certificate still relies on its supplied initial state, role policies, and transition data.  Cryptographic authentication and external evidence custody lie outside the Lean replay checker.

## Certificate proofs

`Reachability.lean`, `Replay.lean`, `CertificateFacts.lean`, and `CertificateOutcomeFacts.lean` derive reachability and terminal outcome facts from an accepted replay certificate, and `CertificateExamples.lean` and `CertificateOutcomeExamples.lean` check concrete certificates.  The other modules prove properties of component functions or concrete states.  New proofs should state precise initial-state assumptions and separate general implications from computed examples.

The [proof overview](proofs.md) defines the proof forms and maintenance commands.  The [theorem catalog](theorems.md) and [proof statistics](proofstats.md) describe the current tree.
