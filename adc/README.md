# Agent District Court

Agent District Court (ADC) implements civil adjudication with a Lean rule engine and a Go runtime.  The engine validates procedural state transitions under the Agent Rules of Civil Procedure.  The runtime prepares cases, obtains role decisions, stores the record, and writes replay material.

ADC accepts either a complaint or a scenario JSON file.  Complaint intake produces a normalized one-claim case, private party strategies, and a generated scenario before adjudication begins.  A scenario can instead define deterministic turns or model-driven roles directly.

Generated cases use the `autopilot_trial` opportunity loop.  Assigned actors provide the substance of pleadings, discovery, motions, rulings, trial presentations, and post-judgment requests.  The Lean engine supplies state-derived procedural actions such as phase transitions, jury setup, and judgment entry.

The command can handle roles through direct model calls or expose plaintiff, defendant, and juror opportunities through its HTTP Role API.  The process retains ownership of the Lean state, deadlines, validation, case-file visibility, and final record in both modes.  This repository owns `adc-mcp`, `adc-run`, the participant launchers, and the runtime components required for standalone ADC operation.  The `adjservices` repository supplies optional Clerk services, attestation, deployment, reporting, and web programs.

## Documentation

| Document | Use |
| --- | --- |
| [Agent District Court Manual](manual.md) | Commands, Role API, records, verification, and failure diagnosis. |
| [ADC Documentation Index](docs/README.md) | Rules, runtime references, diagrams, and proof documents. |
| [Agent District Court Practice Guide](docs/practice.md) | Pleadings, discovery, evidence, trial, and deliberation. |
| [ADC Prompt Authoring](docs/prompts.md) | Prompt IDs, paths, replacement tokens, and overrides. |
| [Agent Rules of Civil Procedure](docs/ARCP.md) | Governing ADC procedure. |

## Requirements

ADC builds with Go 1.25 and Lean 4.36.0.  The Lean build uses `lake`.  The Makefile supplies the standard build, test, proof, and example targets.  The `ex1` acceptance fixture also requires OpenSSL to generate its linked signature inputs.

`adc-run` and jury ADC through `adjudicate` require rootless Podman and the [Pi container image](../containers/pi/README.md) for jurors.  A Pi lawyer uses the same image.  Each Pi juror container reaches only the case MCP port and the model gateway port, as the [jury guide](docs/juries.md#pi-jurors-under-adc-run) describes.  The [unified command reference](../adjudication-cli.md) describes complete-case setup, participant profiles, and credentials.

## Build

Run the build from `adc/`.  It writes the core command to `.bin/adc`, the participant adapter to `.bin/adc-mcp`, the local launcher to `.bin/adc-run`, and the Lean engine to `.bin/adcengine`.  `adc-mcp` exposes a running case to caller-owned lawyers and jurors.  The [prompt-authoring guide](../docs/prompt-authoring.md#mcp-capabilities) documents MCP key creation, assignment capabilities, and server startup.  The test and proof targets check the Go runtime and Lean proof tree separately.

```bash
make build
make test
make prove
```

## Command-Line Use

The complaint path uses model calls for complaint drafting, intake, strategy preparation, and procedural roles.  It therefore requires the OpenAI-compatible credentials accepted by the shared model client.  Use `adc help` or `adc help COMMAND` for the complete current flag set.

```bash
examples/ex1/sign.sh
.bin/adc complain \
  --situation examples/ex1/situation.md \
  --out examples/ex1/complaint.md

.bin/adc case \
  --complaint examples/ex1/complaint.md \
  --out-dir out/ex1
```

A deterministic scenario can run without model access when every turn specifies its action.  The `--offline` flag enforces that condition.  The command writes each requested record to the supplied path.

```bash
.bin/adc scenario \
  --scenario PATH/TO/scenario.json \
  --offline \
  --output out/scenario/run.json \
  --runtime out/scenario/runtime.json \
  --events out/scenario/events.ndjson \
  --db out/scenario/run.db
```

## Role API

`adc case` and `adc scenario` can expose selected roles with repeated `--external-role` flags and `--caseapi-addr`.  External clients wait for an opportunity, inspect the role-visible record, submit work notes, and submit one permitted legal decision through `/roleapi/v1`.  The [manual](manual.md#role-api) defines the endpoints and request shapes.

## Repository Layout

The `adc/` directory holds the Lean engine, the core runtime, and the procedure documents.  The local launcher and shared model, record, and diagram code are under the repository root.

| Path | Purpose |
| --- | --- |
| `engine/ADC/Core.lean` | Reusable Lean state, validation, opportunity, decision, and transition definitions. |
| `engine/Main.lean` | JSON executable protocol for the Lean engine. |
| `engine/Proofs/` and `engine/Proofs.lean` | Namespaced proof modules and their complete build root. |
| `runtime/` | Go command, case preparation, runner, Role API, MCP adapter, reports, and storage. |
| `../cmd/adc-run/` and `../runtime/localrun/adc/` | Local launcher for lawyers and Pi jurors. |
| `../common/` | Shared model, record, and diagram code. |
| `etc/` | Court profiles. |
| `examples/` | Example case inputs. |
| `docs/` | Rules, practice material, proof notes, and procedure analysis. |
| `analysis/` | Procedure and state diagrams. |
| `../prompts/adc/` | Complete author-editable ADC prompt catalog. |

## Records

A complaint-driven run writes `normalized-case.json`, party strategies, and `generated-scenario.json` before adjudication.  The adjudication record includes `case-manifest.json`, `run.json`, `state.json`, `certificate.json`, `runtime.json`, `events.ndjson`, `run.db`, `transcript.md`, `digest.md`, and `work-notes.ndjson`.  `run.json` includes logical provider requests and observed usage and cost totals, including digest generation.  The SQLite database stores the case state and action events.  `adc verify-certificate` replays the accepted Lean transitions and compares the result with the recorded terminal state.

## License

The repository-level [MIT License](../LICENSE) covers the software.  [Notices](../NOTICES.md) contain the trademark and related terms.  Those files govern the ADC sources in this directory.
