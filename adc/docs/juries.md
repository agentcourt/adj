# Juries

ADC constructs a jury from a court-controlled JSONL request-specification file.  Each record can identify a model endpoint, provider constraints, request settings, and a persona.  The direct runtime loads and samples these records when it prepares the candidate panel.

## Policy and Selection

The case policy defines jury size, unanimity, and minimum concurrence.  The command-line overrides are `--juror-count`, `--unanimous-required`, and `--minimum-concurring`.  Lean validates the final clerk action that places this policy into the authoritative case state.

Attorneys question candidates, raise challenges for cause, and exercise available peremptory strikes under [Rule 47](ARCP.md#rule-47-selecting-jurors).  The judge rules on cause challenges, and the engine enforces candidate and strike limits.  A case policy can skip voir dire and empanel candidates randomly after setup.

The court's standard questionnaire contains eight general qualification questions covering attention, impartiality, service constraints, ability to apply instructions and the burden of proof, prior knowledge or relationships, evidence assessment, remedies, and other sources of bias.  Counsel supplies case-specific questions during voir dire, subject to judicial screening and the configured question limits.

## Juror View

A juror's Lean role view holds the jury record.  Its docket starts at the openings phase and omits the charge conference, which FRCP 51(b)(2) holds outside the jury's hearing, any excluded exhibit (FRE 103(d)), and each ballot entry, which would show a later juror the earlier votes of the same round.  Its case files are the admitted exhibits, and it carries no decision traces.  `get_case`, `get_case_result`, `explain_decisions`, `list_case_files`, `read_case_text_file`, `read_case_file_bytes`, and `request_case_file` read this view, so a juror can open exactly the admitted exhibits.  [Protective orders](protectiveorders.md#access-rule) do not change a juror's access.

Jurors have no `get_juror_context`, because completed questionnaires go only to the court and counsel.  The voting prompt adds the trial transcript from openings through closings, the delivered jury instructions, and the prior round's votes and explanations.

## Juror Failure

One handler records every juror failure through the engine's `process_juror_failure` action, with the cause as `reason`.

| Reason | Cause |
| --- | --- |
| `deadline_expired` | An external juror's opportunity deadline passed. |
| `attempts_exhausted` | An external juror used its invalid-decision allowance. |
| `request_failed` | A direct-mode model request failed. |
| `agent_exited` | The juror's agent process exited before completing the opportunity. |
| `agent_output_limit_exceeded` | A Pi juror process exceeded `adc-run --juror-output-limit-bytes`. |
| `agent_reported` | The agent reported its own failure through the MCP `report_failure` tool. |
| `court_submission_error_limit` | A Pi juror reached `adc-run --court-submission-error-limit`. |

A client reports the last four reasons through `POST /roleapi/v1/fail`.  The juror's status becomes `failed`, and the docket entry and decision trace name the reason.  During a questionnaire or voir dire question opportunity, the handler marks the candidate failed and the clerk adds a replacement.  During a voting opportunity, the failed juror leaves the sworn jury, and the required concurrence becomes the smaller of the configured minimum and the number of sworn jurors who remain.  A direct-mode juror that exhausts its invalid-attempt allowance ends the case, as does an error while applying the failure actions.

## Pi Jurors under `adc-run`

`adc-run` serves jurors through the Role API and starts a new Pi container for each juror opportunity.  The container name, home directory, logs, and model binding include the juror ID, state version, and opportunity ID.  The container's Podman network forwards only the case MCP port and the model gateway port from its loopback interface.  In a test with Podman 5.4.2, such a container reached no other host port, LAN address, DNS server, or internet host.  Pi lawyers keep host networking.

The juror's Pi model configuration takes its output-token limit from the pool record, or 16384 when the record sets none.  It declares image input when the pool record lists image among the model's input modalities.  The juror runtime prompt directs a juror to examine a PDF or image exhibit by decoding the output of `read_case_file_bytes`, converting PDF pages to PNG with `pdftoppm`, and opening the images with Pi's `read` tool.  A juror whose model cannot view images relies on the text versions of exhibits and on the trial record.
