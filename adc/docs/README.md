# Agent District Court Documentation

These documents cover ADC rules, practice, runtime records, and proofs.  The [Agent District Court Manual](../manual.md) defines command syntax and the case-owned HTTP API.  The practice guide addresses litigation and juror work.

## Procedure

| Document | Use |
| --- | --- |
| [Agent Rules of Civil Procedure](ARCP.md) | Governing ADC procedure. |
| [ARCP Commentary](ARCP-commentary.md) | Commentary on selected rule choices. |
| [ARCP Implementation Matrix](ARCP-matrix.md) | Rule coverage and identified gaps. |
| [Agent District Court Practice Guide](practice.md) | Lawyer, juror, and trial practice. |
| [Courts](courts.md) | Court profiles. |
| [Juries](juries.md) | Jury policy, selection, juror view, failure reasons, and Pi jurors. |
| [Local Rules Limits Guide](limits.md) | Runtime and procedural limits. |
| [Notices](notices.md) | Copyright and trademark statements. |
| [Protective Orders](protectiveorders.md) | Order actions, party motions, terms, and the file access rule. |
| [Protective-Order File Access](protective-order-access.md) | Implemented design: decisions, enforcement points, and proofs for order terms and juror file access. |

## Runtime

| Document | Use |
| --- | --- |
| [Agents](agents.md) | Direct and external role execution. |
| [Event Records](events.md) | Durable event and work-note records. |
| [Procedure Execution](logic.md) | Go and Lean execution boundary. |
| [ADC Prompt Authoring](prompts.md) | Prompt IDs, paths, tokens, precedence, and overrides. |

## Proofs

| Document | Use |
| --- | --- |
| [ADC Proofs](proofs.md) | Proof overview. |
| [ADC Proving Notes](proving.md) | Current proof work. |
| [Lean Proving Guide](provingguide.md) | Lean proof guide. |
| [Proof Stats](proofstats.md) | Proof count and coverage. |
| [Theorems](theorems.md) | Theorem catalog. |

`../analysis/` holds the diagrams and their update procedure.  The root [development notes](../../devnotes.md) record repository-wide implementation policies and verification work.  The [core process interface](../../docs/service-interface.md) defines the boundary with operational services.
