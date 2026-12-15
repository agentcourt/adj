import ADC.Core

namespace ADCProofs.JurorRecord

def entry (title : String) : DocketEntry :=
  { title := title, description := "" }

def sampleDocket : List DocketEntry :=
  [ entry "Complaint filed"
  , entry "Interrogatory Responses"
  , entry "Pretrial Order"
  , entry "Phase: voir_dire"
  , entry "Voir dire question proposed"
  , entry "Phase: openings"
  , entry "Opening statement - plaintiff"
  , entry "Exhibit 4 - excluded"
  , entry "Exhibit 1 - admitted"
  , entry "Phase: charge_conference"
  , entry "Proposed jury instruction - plaintiff"
  , entry "Phase: closings"
  , entry "Closing argument - plaintiff"
  , entry "Phase: deliberation"
  , entry "Juror vote filed"
  , entry "Jury ballot round completed"
  ]

example :
    (jurorDocket sampleDocket).map (·.title) =
      [ "Phase: openings"
      , "Opening statement - plaintiff"
      , "Exhibit 1 - admitted"
      , "Phase: closings"
      , "Closing argument - plaintiff"
      , "Phase: deliberation"
      , "Jury ballot round completed"
      ] := by
  native_decide

def juryCase : CaseState :=
  { (default : CaseState) with
    case_id := "case-1",
    status := "trial",
    phase := "deliberation",
    docket := sampleDocket,
    decision_traces := [{ action := "file_complaint", outcome := "filed", citations := ["FRCP 3"] }]
  }

def juryState : CourtState :=
  { (default : CourtState) with schema_version := "v1", case := juryCase }

def viewCase (role : String) : Option Lean.Json :=
  match viewForRole juryState role with
  | .ok view =>
      match view.getObjValD "state" |>.getObjVal? "case" with
      | .ok c => some c
      | .error _ => none
  | .error _ => none

def viewArrayLength (role key : String) : Nat :=
  match viewCase role with
  | some c =>
      match c.getObjValD key |>.getArr? with
      | .ok values => values.size
      | .error _ => 0
  | none => 0

example : viewArrayLength "juror" "docket" = 7 := by native_decide
example : viewArrayLength "juror" "decision_traces" = 0 := by native_decide
example : viewArrayLength "observer" "docket" = 16 := by native_decide
example : viewArrayLength "plaintiff" "decision_traces" = 1 := by native_decide

theorem jurorDocketFrom_sublist (inRecord : Bool) (docket : List DocketEntry) :
    (jurorDocketFrom inRecord docket).Sublist docket := by
  induction docket generalizing inRecord with
  | nil =>
      simp [jurorDocketFrom]
  | cons e rest ih =>
      dsimp only [jurorDocketFrom]
      split
      · exact (ih _).cons_cons e
      · exact (ih _).cons e

theorem jurorDocket_sublist (docket : List DocketEntry) :
    (jurorDocket docket).Sublist docket :=
  jurorDocketFrom_sublist false docket

theorem jurorDocketFrom_not_hidden (inRecord : Bool) (docket : List DocketEntry) (e : DocketEntry)
    (h : e ∈ jurorDocketFrom inRecord docket) : jurorHiddenDocketTitle e.title = false := by
  induction docket generalizing inRecord with
  | nil =>
      simp [jurorDocketFrom] at h
  | cons x rest ih =>
      dsimp only [jurorDocketFrom] at h
      split at h
      · rename_i hx
        rcases List.mem_cons.mp h with hex | hrest
        · subst hex
          simp only [Bool.and_eq_true, Bool.not_eq_eq_eq_not, Bool.not_true] at hx
          exact hx.2
        · exact ih _ hrest
      · exact ih _ h

/-- No docket entry a juror sees is a ballot of the current round or an
excluded exhibit. -/
theorem jurorDocket_not_hidden (docket : List DocketEntry) (e : DocketEntry)
    (h : e ∈ jurorDocket docket) : jurorHiddenDocketTitle e.title = false :=
  jurorDocketFrom_not_hidden false docket e h

/-- Entries recorded before the first jury-record phase, such as pleadings,
discovery, and the pretrial order, do not change what a juror sees. -/
theorem jurorDocket_drops_prefix (pre rest : List DocketEntry)
    (hpre : ∀ e ∈ pre, jurorRecordPhases.any (fun p => e.title = s!"Phase: {p}") = false) :
    jurorDocket (pre ++ rest) = jurorDocket rest := by
  unfold jurorDocket
  induction pre with
  | nil =>
      rfl
  | cons x xs ih =>
      have hx := hpre x (by simp)
      have hxs : ∀ e ∈ xs, jurorRecordPhases.any (fun p => e.title = s!"Phase: {p}") = false :=
        fun e he => hpre e (by simp [he])
      have hnext : jurorRecordAfter false x = false := by
        unfold jurorRecordAfter
        simp [hx]
      simp only [List.cons_append, jurorDocketFrom, hnext, Bool.false_and, Bool.false_eq_true, ite_false]
      exact ih hxs

end ADCProofs.JurorRecord
