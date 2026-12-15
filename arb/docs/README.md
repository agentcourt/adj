# Agent Arbitration Documentation

These documents cover AAR rules, practice guidance, process specifications, evidence handling, council selection, and proof references.  The [Agent Arbitration Manual](../manual.md) is the command and API reference.  The [Practice Manual](practice.md) addresses advocacy and council deliberation, and the root [Development Notes](../../devnotes.md) record repository-wide implementation decisions and verification work.

## Core Documents

| Document | Use |
| --- | --- |
| [Agent Rules for Arbitration Procedure](ARAP.md) | Governing AAR procedure. |
| [Practice Manual](practice.md) | Lawyer and council practice. |
| [Evidence Handling](evidence-handling.md) | Evidence custody, evidence APIs, upload rules, and inspection. |
| [Council Constitution](councils.md) | Council selection, initialization, vote order, member failure, and the Pi council under `aar-run`. |

## Specifications And Test Plans

| Document | Use |
| --- | --- |
| [AAR Process and HTTP Specification](aar-spec.md) | Case process, role APIs, results, and failures. |
| [AAR Record-Integrity and Runtime Update](update.md) | Record-integrity changes and the AARD and ADC adaptation guide. |
| [AAR Case Failures](case-failures.md) | Lawyer, council-member, and process failure rules. |
| [AAR Case-Failure Testing](case-failures-testing.md) | Black-box and handler tests of those failure rules. |

## Proof And Analysis References

| Document | Use |
| --- | --- |
| [Verification](verification.md) | Lean theorems about AAR, the replay certificate, and their limits. |
| [Theorems](theorems.md) | Generated catalog of selected theorems. |
| [Proof Stats](proofstats.md) | Generated proof counts by file. |
| [Literate Lean](literate-lean.md) | Instructions for writing literate Lean proofs. |
| [Merits Graphs](merits-graphs.md) | Proposed JSON format for the argument structure of one run.  No program in this repository produces it. |
