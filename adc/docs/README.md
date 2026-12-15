# Agent District Court Documentation

These documents cover ADC rules, practice, runtime records, and proofs.  The [Agent District Court Manual](../manual.md) defines command syntax and the case-owned HTTP API.  The practice guide addresses litigation and juror work.

## Procedure

| Document | Use |
| --- | --- |
| [Agent Rules for Civil Procedure](ARCP.md) | Governing ADC procedure. |
| [ARCP Commentary](ARCP-commentary.md) | Commentary on selected rule choices. |
| [ARCP Matrix](ARCP-matrix.md) | Rule coverage and identified gaps. |
| [Practice Guide](practice.md) | Lawyer, juror, and trial practice. |
| [Courts](courts.md) | Court profiles. |
| [Juries](juries.md) | Jury constitution, selection, and failure behavior. |
| [Limits](limits.md) | Runtime and procedural limits. |
| [Copyright and Trademark Notices](notices.md) | Copyright and trademark statements. |
| [Protective Orders](protectiveorders.md) | Order actions, party motions, terms, and the file access rule. |
| [Protective-Order File Access](protective-order-access.md) | Design for enforcing order terms on file access and limiting jurors to admitted exhibits. |

## Runtime

| Document | Use |
| --- | --- |
| [Agents](agents.md) | Direct and external role execution. |
| [Events](events.md) | Durable event and work-note records. |
| [Logic](logic.md) | Go and Lean execution boundary. |
| [Prompt Authoring](prompts.md) | Prompt IDs, paths, tokens, precedence, and overrides. |

## Proofs

| Document | Use |
| --- | --- |
| [Proofs](proofs.md) | Proof overview. |
| [Proving](proving.md) | Current proof work. |
| [Proving Guide](provingguide.md) | Lean proof guide. |
| [Proof Statistics](proofstats.md) | Proof count and coverage. |
| [Theorems](theorems.md) | Theorem catalog. |

The diagrams and their update procedure live under `../analysis/`.  The root [development notes](../../devnotes.md) record repository-wide implementation policies and verification work.  The [core process interface](../../docs/service-interface.md) defines the boundary with operational services.
