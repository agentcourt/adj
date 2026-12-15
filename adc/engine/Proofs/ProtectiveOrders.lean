import ADC.Core

namespace ADCProofs.ProtectiveOrders

def plaintiffFile : Lean.Json :=
  Lean.Json.mkObj
    [ ("file_id", Lean.Json.str "file-1")
    , ("imported_by", Lean.Json.str "plaintiff")
    ]

def baseCase : CaseState :=
  { (default : CaseState) with
    case_id := "case-1",
    filed_on := "2026-01-01",
    status := "pretrial",
    phase := "discovery",
    case_files := [plaintiffFile]
  }

def stateOf (c : CaseState := baseCase) : CourtState :=
  { (default : CourtState) with
    schema_version := "v1",
    case := c
  }

def strs (values : List String) : Lean.Json :=
  Lean.Json.arr (values.map Lean.Json.str).toArray

def termsPayload (target scope allowed : List String) : List (String × Lean.Json) :=
  [ ("target", strs target)
  , ("scope", strs scope)
  , ("allowed_roles", strs allowed)
  ]

def enterProtectiveOrderAction
    (target : List String := ["file-1"])
    (scope : List String := ["content", "exhibit"])
    (allowed : List String := ["plaintiff"]) : CourtAction :=
  { action_type := "enter_protective_order"
  , actor_role := "judge"
  , payload := Lean.Json.mkObj (termsPayload target scope allowed ++ [("note", Lean.Json.str "Confidential business records")])
  }

def liftProtectiveOrderAction (orderId : String) : CourtAction :=
  { action_type := "lift_protective_order"
  , actor_role := "judge"
  , payload := Lean.Json.mkObj
      [ ("order_id", Lean.Json.str orderId)
      , ("note", Lean.Json.str "No longer needed")
      ]
  }

def moveAction (movant : String := "plaintiff") : CourtAction :=
  { action_type := "move_for_protective_order"
  , actor_role := movant
  , payload := Lean.Json.mkObj (termsPayload ["file-1"] ["content"] ["plaintiff"] ++
      [("movant", Lean.Json.str movant), ("reason", Lean.Json.str "Trade secret pricing data")])
  }

def decideAction (disposition : String) : CourtAction :=
  { action_type := "decide_protective_order_motion"
  , actor_role := "judge"
  , payload := Lean.Json.mkObj (termsPayload ["file-1"] ["content"] ["plaintiff"] ++
      [ ("motion_index", Lean.Json.num 0)
      , ("disposition", Lean.Json.str disposition)
      , ("reasoning", Lean.Json.str "Good cause shown")
      ])
  }

def activeOrder : ProtectiveOrder :=
  { entered_at := "2026-01-01", order_id := "po-1", scope := ["content", "exhibit"], target := ["file-1"],
    allowed_roles := ["plaintiff"], note := "", active := true, lifted_at := none }

def orderedCase : CaseState := { baseCase with protective_orders := [activeOrder] }

def stepErrorMessage (r : Except String CourtState) : String :=
  match r with
  | .error msg => msg
  | .ok _ => ""

def stepCase (s : CourtState) (action : CourtAction) : Option CaseState :=
  match step s action with
  | .ok s' => some s'.case
  | .error _ => none

theorem step_enter_protective_order_requires_nonempty_allowed_roles :
    stepErrorMessage (step stateOf (enterProtectiveOrderAction (allowed := []))) =
      "allowed_roles must contain at least one role" := by
  native_decide

theorem step_enter_protective_order_requires_known_file :
    stepErrorMessage (step stateOf (enterProtectiveOrderAction (target := ["file-9"]))) =
      "unknown case file: file-9" := by
  native_decide

theorem step_enter_protective_order_requires_known_use :
    stepErrorMessage (step stateOf (enterProtectiveOrderAction (scope := ["publication"]))) =
      "unknown protective order use: publication; expected content or exhibit" := by
  native_decide

theorem step_enter_protective_order_records_docket :
    ((stepCase stateOf (enterProtectiveOrderAction)).map
      (fun c => hasDocketTitle c "Protective Order po-1")) = some true := by
  native_decide

theorem step_lift_protective_order_requires_order_id :
    stepErrorMessage (step stateOf (liftProtectiveOrderAction "")) =
      "order_id is required" := by
  native_decide

theorem step_lift_protective_order_requires_existing_order :
    stepErrorMessage (step stateOf (liftProtectiveOrderAction "po-missing")) =
      "unknown protective order: po-missing" := by
  native_decide

theorem step_lift_protective_order_records_docket :
    ((stepCase (stateOf orderedCase) (liftProtectiveOrderAction "po-1")).map
      (fun c => hasDocketTitle c "Protective Order po-1 lifted")) = some true := by
  native_decide

theorem step_move_for_protective_order_requires_pretrial :
    stepErrorMessage (step (stateOf { baseCase with status := "filed" }) (moveAction)) =
      "protective order motion requires pretrial status" := by
  native_decide

theorem step_decide_protective_order_motion_grant_enters_order :
    ((stepCase stateOf (moveAction)).bind (fun c =>
      (stepCase (stateOf c) (decideAction "granted")).map
        (fun c' => c'.protective_orders.map (fun o => (o.order_id, o.active))))) =
      some [("po-1", true)] := by
  native_decide

theorem step_decide_protective_order_motion_deny_enters_no_order :
    ((stepCase stateOf (moveAction)).bind (fun c =>
      (stepCase (stateOf c) (decideAction "denied")).map
        (fun c' => c'.protective_orders.length))) = some 0 := by
  native_decide

theorem step_move_for_protective_order_once_per_party :
    ((stepCase stateOf (moveAction)).bind (fun c =>
      (stepCase (stateOf c) (decideAction "denied")).map
        (fun c' => stepErrorMessage (step (stateOf c') (moveAction))))) =
      some "protective order motion already filed by plaintiff" := by
  native_decide

theorem visibleCaseFiles_have_content_access (c : CaseState) (role : String) (entry : Lean.Json)
    (h : entry ∈ visibleCaseFiles c role) :
    fileAccessAllowed c role (jsonStringFieldD entry "file_id" "") "content" = true :=
  (List.mem_filter.mp h).2

theorem normalizePartyToken_juror : normalizePartyToken "juror" = "juror" := by
  native_decide

theorem juror_access_is_admitted_exhibit (c : CaseState) (fileId : String) :
    fileAccessAllowed c "juror" fileId "content" = admittedExhibitFile c fileId := by
  simp [fileAccessAllowed, normalizePartyToken_juror]

theorem juror_cannot_offer_exhibit (c : CaseState) (fileId : String) :
    fileAccessAllowed c "juror" fileId "exhibit" = false := by
  simp [fileAccessAllowed, normalizePartyToken_juror]

theorem juror_visible_files_are_admitted_exhibits (c : CaseState) (entry : Lean.Json)
    (h : entry ∈ visibleCaseFiles c "juror") :
    admittedExhibitFile c (jsonStringFieldD entry "file_id" "") = true := by
  rw [← juror_access_is_admitted_exhibit]
  exact visibleCaseFiles_have_content_access c "juror" entry h

theorem fileAccessAllowed_false_of_restricting_order
    (c : CaseState) (role fileId use : String) (o : ProtectiveOrder)
    (hnorm : normalizePartyToken role = role)
    (hjudge : role ≠ "judge") (hclerk : role ≠ "clerk") (hjuror : role ≠ "juror")
    (himported : caseFileImportedBy c role fileId = false)
    (hproduced : caseFileProducedBy c role fileId = false)
    (ho : o ∈ c.protective_orders)
    (hrestricts : protectiveOrderRestricts o role fileId use = true) :
    fileAccessAllowed c role fileId use = false := by
  have hany : c.protective_orders.any (fun o => protectiveOrderRestricts o role fileId use) = true :=
    List.any_eq_true.mpr ⟨o, ho, hrestricts⟩
  simp [fileAccessAllowed, hnorm, hjudge, hclerk, hjuror, himported, hproduced, hany]

theorem excluded_role_never_sees_protected_file
    (c : CaseState) (role : String) (entry : Lean.Json) (o : ProtectiveOrder)
    (hnorm : normalizePartyToken role = role)
    (hjudge : role ≠ "judge") (hclerk : role ≠ "clerk") (hjuror : role ≠ "juror")
    (himported : caseFileImportedBy c role (jsonStringFieldD entry "file_id" "") = false)
    (hproduced : caseFileProducedBy c role (jsonStringFieldD entry "file_id" "") = false)
    (ho : o ∈ c.protective_orders)
    (hrestricts : protectiveOrderRestricts o role (jsonStringFieldD entry "file_id" "") "content" = true) :
    entry ∉ visibleCaseFiles c role := by
  intro h
  have hallowed := visibleCaseFiles_have_content_access c role entry h
  rw [fileAccessAllowed_false_of_restricting_order c role _ "content" o hnorm hjudge hclerk hjuror
    himported hproduced ho hrestricts] at hallowed
  contradiction

theorem protectiveOrderRestricts_inactive (o : ProtectiveOrder) (role fileId use : String)
    (h : o.active = false) :
    protectiveOrderRestricts o role fileId use = false := by
  simp [protectiveOrderRestricts, h]

theorem fileAccessAllowed_true_without_restricting_order
    (c : CaseState) (role fileId use : String)
    (hnorm : normalizePartyToken role = role) (hjuror : role ≠ "juror")
    (hnone : ∀ o ∈ c.protective_orders, protectiveOrderRestricts o role fileId use = false) :
    fileAccessAllowed c role fileId use = true := by
  have hany : c.protective_orders.any (fun o => protectiveOrderRestricts o role fileId use) = false := by
    rw [List.any_eq_false]
    intro o ho
    simp [hnone o ho]
  simp [fileAccessAllowed, hnorm, hjuror, hany]

theorem order_hides_file_from_excluded_party :
    (visibleCaseFiles orderedCase "defendant").length = 0 := by
  native_decide

theorem order_keeps_file_for_importing_party :
    (visibleCaseFiles orderedCase "plaintiff").length = 1 := by
  native_decide

theorem lift_restores_excluded_party_access :
    ((stepCase (stateOf orderedCase) (liftProtectiveOrderAction "po-1")).map
      (fun c => (visibleCaseFiles c "defendant").length)) = some 1 := by
  native_decide

theorem juror_sees_no_unadmitted_file :
    (visibleCaseFiles baseCase "juror").length = 0 := by
  native_decide

end ADCProofs.ProtectiveOrders
