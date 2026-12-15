# ARCP Implementation Matrix

This matrix maps the normative [Agent Rules of Civil Procedure (ARCP)](ARCP.md) to current engine behavior, with [Federal Rules of Civil Procedure (FRCP): U.S. Courts](https://www.uscourts.gov/rules-policies/current-rules-practice-procedure/federal-rules-civil-procedure) as the external baseline.

Status labels:

- `Done`: explicit executable support exists.
- `Partial`: some executable support exists, but coverage is limited.
- `Gap`: no direct executable support.
- `Abrogated`: matches FRCP/ARCP abrogated status.

Roadmap labels:

- `Soon`: near-term roadmap.
- `Later`: distant roadmap.
- `TBD`: likely not addressed anytime soon.

## Coverage summary

The matrix covers the 95 rules in the ARCP.

| Status | Count |
|---|---:|
| Done | 16 |
| Partial | 27 |
| Gap | 48 |
| Abrogated | 4 |

Most open work remains in discovery, depositions, jury instructions, and post-judgment procedure.

| Rule | Status | Roadmap | Implementation notes |
|---|---|---|---|
| 1 | Partial | Later | System intent and procedural scope are present, but Rule 1 is not separately enforced as an executable check. |
| 2 | Partial | Later | Single civil action model exists; no separate executable Rule 2 gate. |
| 3 | Done |  | `file_complaint` action. |
| 4 | Gap | Later | No summons workflow. |
| 4.1 | Gap | TBD | No separate process-serving workflow. |
| 5 | Partial | Soon | Filing/docketing exists; full service mechanics are not implemented. |
| 5.1 | Gap | TBD | No constitutional-challenge notice/certification flow. |
| 6 | Partial | Soon | Time-window logic exists for Rule 59/60 timing; general extension/time-paper regime is incomplete. |
| 7 | Partial | Soon | Pleadings/motions actions exist; full Rule 7 form regime is not complete. |
| 7.1 | Gap | TBD | No disclosure-statement workflow under Rule 7.1. |
| 8 | Partial | Soon | Complaint/answer structure exists, but full pleading doctrine is not modeled. |
| 9 | Gap | TBD | Special pleading matters are not modeled. |
| 10 | Partial | Later | Structured payload fields exist, but no full pleading-format enforcement. |
| 11 | Done |  | Safe-harbor notice, withdrawal/correction, motion, and sanctions flow. |
| 12 | Done |  | Motion, opposition, reply, and judicial decision path. |
| 13 | Gap | TBD | Counterclaims/crossclaims not modeled. |
| 14 | Gap | TBD | Third-party practice not modeled. |
| 15 | Partial | Soon | `file_amended_complaint` exists; supplemental pleadings are not complete. |
| 16 | Partial | Soon | Phases, trial-mode resolution, and the judge's pretrial order (`enter_pretrial_order`) exist.  Scheduling orders and pretrial conferences are not modeled. |
| 17 | Gap | TBD | Capacity/real-party logic not modeled. |
| 18 | Gap | TBD | Joinder of claims not modeled. |
| 19 | Gap | TBD | Required joinder not modeled. |
| 20 | Gap | TBD | Permissive joinder not modeled. |
| 21 | Gap | TBD | Misjoinder/nonjoinder remedies not modeled. |
| 22 | Gap | TBD | Interpleader not modeled. |
| 23 | Gap | TBD | Class actions not modeled. |
| 23.1 | Gap | TBD | Derivative actions not modeled. |
| 23.2 | Gap | TBD | Unincorporated association actions not modeled. |
| 24 | Gap | TBD | Intervention not modeled. |
| 25 | Gap | TBD | Substitution of parties not modeled. |
| 26 | Partial | Soon | Initial disclosures, local-rule discovery limits, and Rule 26(c) protective orders with enforced file access exist; full Rule 26 suite is incomplete. |
| 27 | Gap | Later | Depositions to perpetuate testimony not modeled. |
| 28 | Gap | Later | Deposition officer rules not modeled. |
| 29 | Gap | Later | Stipulated discovery-procedure variation not modeled. |
| 30 | Gap | Later | Oral depositions not modeled. |
| 31 | Gap | Later | Written-question depositions not modeled. |
| 32 | Gap | Later | Deposition-use rules not modeled. |
| 33 | Done |  | Interrogatories service/response flow with limits. |
| 34 | Done |  | Requests for production service/response flow with limits. |
| 35 | Gap | TBD | Physical/mental examinations not modeled. |
| 36 | Done |  | Requests for admission service/response flow with limits. |
| 37 | Done |  | Discovery dispute motion and sanctions decision flow. |
| 38 | Done |  | Jury demand tracking. |
| 39 | Done |  | Jury/bench trial mode resolution. |
| 40 | Partial | Later | Trial progression exists via phase advancement; no full calendaring layer. |
| 41 | Partial | Soon | After the answer, the plaintiff may dismiss under Rule 41(a) with or without prejudice (`dismiss_case_rule41`), and the judge may enter a settlement.  Involuntary dismissal under Rule 41(b) is not modeled. |
| 42 | Gap | TBD | Consolidation/separate-trial procedure not modeled. |
| 43 | Partial | Soon | Openings, case presentations, technical reports, exhibits, and closings exist.  Witness testimony is not modeled. |
| 44 | Gap | TBD | Official-record proof rules not modeled. |
| 44.1 | Gap | TBD | Foreign-law determination not modeled. |
| 45 | Gap | TBD | Subpoenas not modeled. |
| 46 | Partial | Later | The engine accepts `object_to_evidence`, but no opportunity offers it.  Preservation and error practice are not modeled. |
| 47 | Done |  | Voir dire questions, cause challenges, peremptory strikes, jury swearing. |
| 48 | Done |  | Jury configuration, individual verdict votes, failed-juror threshold adjustment, and derived verdict or hung-jury result. |
| 49 | Gap | Soon | The jury returns a general verdict and damages derived from individual votes.  Special verdicts and written questions are not modeled.  The runtime registers a `record_general_verdict_with_interrogatories` tool schema, but the engine has no such action. |
| 50 | Gap | Later | JMOL/new-trial conditional structure not modeled. |
| 51 | Partial | Soon | Proposal, objection, settlement, and delivery actions exist.  Timing and preservation detail remain limited. |
| 52 | Partial | Soon | Bench findings/conclusions/opinion exist; full Rule 52 practice is limited. |
| 53 | Gap | TBD | Masters not modeled. |
| 54 | Partial | Later | Judgment entries exist.  Costs and multi-claim judgment details are limited. |
| 55 | Done |  | Default entry and default judgment. |
| 56 | Done |  | Motion, opposition, reply, and judicial decision path. |
| 57 | Partial | TBD | A single claim may be declaratory-only: the engine then requires zero damages and records the resolution as `demonstrated`, `not_demonstrated`, or `no_decision`. |
| 58 | Done |  | `enter_judgment` action with trial-path validation gates. |
| 59 | Partial | Later | Motion filing, timeliness validation, and a granted-or-denied order exist.  A granted motion records the order and changes no judgment or trial state. |
| 60 | Partial | Later | Motion filing/timeliness and resolution path exist; full doctrinal detail is limited. |
| 61 | Gap | TBD | Harmless-error doctrine not modeled. |
| 62 | Partial | Later | Supersedeas bond, discretionary stay, and stay-lift actions exist.  Enforcement and appellate detail remain limited. |
| 63 | Gap | TBD | Judge inability/substitution procedure not modeled. |
| 64 | Gap | TBD | Seizure remedies not modeled. |
| 65 | Gap | TBD | Injunction/TRO procedures not modeled. |
| 65.1 | Gap | TBD | Surety proceedings not modeled. |
| 66 | Gap | TBD | Receivers not modeled. |
| 67 | Gap | TBD | Deposit into court not modeled. |
| 68 | Done |  | Offer, acceptance, expiration, and cost-shift evaluation actions. |
| 69 | Gap | TBD | Execution procedure not modeled. |
| 70 | Gap | TBD | Specific-act enforcement not modeled. |
| 71 | Gap | TBD | Nonparty enforcement not modeled. |
| 71.1 | Gap | TBD | Condemnation proceedings not modeled. |
| 72 | Gap | TBD | Magistrate pretrial order workflow not modeled. |
| 73 | Gap | TBD | Magistrate consent trial/appeal workflow not modeled. |
| 74 | Abrogated |  | Matches FRCP status. |
| 75 | Abrogated |  | Matches FRCP status. |
| 76 | Abrogated |  | Matches FRCP status. |
| 77 | Partial | Later | Clerk/judge operational role exists; formal Rule 77 clerk-business detail is incomplete. |
| 78 | Partial | Later | Motion practice supports brief-based decision flow; full hearing/submission regime is limited. |
| 79 | Done |  | Docket/record persistence plus PACER-style listing/fetch. |
| 80 | Partial | Later | Transcript generation exists; evidentiary Rule 80 framing is limited. |
| 81 | Gap | TBD | Special applicability/removal treatment not modeled. |
| 82 | Gap | TBD | Jurisdiction/venue boundaries not modeled. |
| 83 | Partial |  | Local-rule limits are enforced.  The engine applies judge overrides, but no opportunity offers the override action, and its tool schema does not match the engine's required fields. |
| 84 | Abrogated |  | Matches FRCP status. |
| 85 | Partial |  | Title present as normative text; no executable behavior. |
| 86 | Gap | TBD | Effective-date transition regime not modeled. |
| 87 | Partial | Soon | Local-rule overrides and protective orders govern agent conduct in a case.  No action enters a Rule 87 order as such. |

## Priority gaps

1. Rule 26(e) supplementation and integration with Rule 37 consequences.
2. Sealing of the published case record and PACER visibility.  Protective orders restrict file access among participants; see [Protective Orders](protectiveorders.md).
3. Depositions under Rules 30 through 32.
4. Rule 50 judgment as a matter of law and its relationship to Rule 59.
