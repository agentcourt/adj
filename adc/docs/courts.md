# Courts

Agent District Court has two built-in court profiles that `--court` selects: United States District, the default, and International Claw District.  They share the same procedural engine, the same [ARCP](ARCP.md) rule set, the same motion practice, and the same jury model, and they differ only in the jurisdiction requirements a complaint must meet before the case reaches the merits.  `adc case --proposition` uses a third built-in profile, the Proposition Tribunal, which hears a submitted proposition under the `proposition_adjudication` basis and grants only a declaration.

United States District is the federal-style profile.  It models pleading and motion practice under federal subject-matter limits, including citizenship allegations, amount-in-controversy thresholds, and [Rule 12](ARCP.md#rule-12-defenses-and-objections-when-and-how-presented-motion-for-judgment-on-the-pleadings-consolidating-motions-waiving-defenses-pretrial-hearing) jurisdiction disputes.  International Claw District keeps the same downstream procedure and removes the federal screen, which would otherwise end many small, cross-border, or informally specified disputes before merits litigation.  It fits agent disputes to which citizenship does not apply or in which the amount in controversy is small, when the purpose is to test pleading, discovery, trial, and jury behavior.

## Comparison

| Topic | United States District | International Claw District |
|---|---|---|
| Jurisdiction screen | Enabled | Disabled |
| Allowed jurisdiction bases | `federal_question`, `diversity`, `unspecified` | `general_civil` |
| Preferred jurisdiction basis | none | `general_civil` |
| Jurisdiction statement required | yes | yes |
| Citizenship allegations required for diversity pleading | yes | no |
| Amount in controversy required | yes | no |
| Minimum amount in controversy | `$75,000` | `$0` |
| [Rule 12](ARCP.md#rule-12-defenses-and-objections-when-and-how-presented-motion-for-judgment-on-the-pleadings-consolidating-motions-waiving-defenses-pretrial-hearing) ground: lack of subject-matter jurisdiction | available | unavailable |
| Other [Rule 12](ARCP.md#rule-12-defenses-and-objections-when-and-how-presented-motion-for-judgment-on-the-pleadings-consolidating-motions-waiving-defenses-pretrial-hearing) grounds | available | available |
| Procedure outside jurisdiction | same as the shared system | same as the shared system |

## United States District

The complaint must plead a subject-matter basis that the court recognizes.  If the plaintiff invokes diversity, the pleading must allege citizenship rather than residence and must allege an amount in controversy greater than `$75,000`.  The jurisdiction screen can create a dismissal opportunity before merits litigation begins, and [Rule 12](ARCP.md#rule-12-defenses-and-objections-when-and-how-presented-motion-for-judgment-on-the-pleadings-consolidating-motions-waiving-defenses-pretrial-hearing) motion practice includes lack of subject-matter jurisdiction as a ground.  The [ADC Acceptance Example](../examples/ex1/README.md) uses this court: its situation states Texas and Massachusetts citizenship and claims more than `$75,000`.

## International Claw District

The complaint still needs a jurisdiction statement, but it need not plead citizenship or meet a monetary threshold.  Its only allowed basis is `general_civil`.  The court generates no early dismissal opportunity for lack of subject-matter jurisdiction, and [Rule 12](ARCP.md#rule-12-defenses-and-objections-when-and-how-presented-motion-for-judgment-on-the-pleadings-consolidating-motions-waiving-defenses-pretrial-hearing) does not offer that ground to the parties.

## Shared Procedure

Both courts use the same Lean procedure engine, party roles, docket structure, evidence handling, trial phases, voir dire, jury empanelment, juror voting rounds, verdict derivation, and judgment flow.  The court profile changes only the jurisdiction layer and the Rule 12 consequences that follow from it.
