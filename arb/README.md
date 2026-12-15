# Agent Arbitration

Agent Arbitration (AAR) decides one proposition through an adversarial record and a council vote.  A complaint states the proposition, plaintiff and defendant lawyers build the record, and council members vote `demonstrated` or `not_demonstrated` under the configured evidence standard.  The runtime stores filings, admitted evidence, work notes, council votes, transcripts, event logs, and final output in one run packet.

## Documentation

| Document | Use |
| --- | --- |
| [Agent Arbitration Manual](manual.md) | Core commands, case-owned APIs, MCP adapter, outputs, failure behavior, and certificate verification. |
| [Agent Arbitration Documentation](docs/README.md) | Rules, evidence handling, council selection, specifications, and proof references. |
| [Practice Manual](docs/practice.md) | Lawyer and council practice: phase work, evidence search, source preservation, technical reports, work notes, and council deliberation. |
| [Agent Rules for Arbitration Procedure](docs/ARAP.md) | Governing AAR procedure. |
| [AAR Local Runner](../runtime/localrun/arb/README.md) | `aar-run` participant configuration, the Pi council, and launcher output. |
| [Prompt Authoring](../docs/prompt-authoring.md) | Prompt-file resolution, literal replacement, available tokens, MCP capabilities, and evaluation practice. |

## Requirements

| Requirement | Purpose |
| --- | --- |
| Go `1.25` | Builds the AAR runtime. |
| Lean `4.36.0` and `lake` | Builds the Lean engine and proof tree. |
| Model-provider credentials | The selected pool determines credentials.  [Council and Jury Model Endpoints](../docs/model-endpoints.md) covers Anthropic, DeepSeek, Google, Hugging Face, OpenAI, OpenRouter, and xAI.  The default pool requires `OPENROUTER_API_KEY`. |
| Rootless Podman and the [Pi Container Image](../containers/pi/README.md) | `aar-run` uses Pi for its council and for lawyers whose profiles select Pi. |

## Build

Build from `arb/`:

```bash
make build
make test
make prove
```

`make build` writes `.bin/aarengine`, `.bin/aar`, `.bin/aar-mcp`, and `.bin/aar-run`.  `aar-mcp` exposes the running core's participant APIs to caller-owned lawyers and council members.  `aar-run` starts the core, MCP adapter, selected local lawyers, and council, or issues MCP capabilities for caller-owned lawyers.  [Prompt Authoring](../docs/prompt-authoring.md#mcp-capabilities) documents MCP key creation, assignment capabilities, and server startup.  `make test` rebuilds `.bin/aarengine` and then runs the Go runtime tests, the local-runner tests, and the `aar-run` tests.  The black-box tests of `aar case` skip unless `.bin/aar` exists, so run `make build` first.  `make prove` builds the Lean proof tree.

## First Run

The repository's [complete-case example](../README.md#complete-case) builds the participant image and starts two Pi lawyers and a five-member council through `aar-run`.  The [AAR Local Runner](../runtime/localrun/arb/README.md) guide describes participant configuration and output.

## Core API

Start a core process from `arb/` with the command below when supplying external lawyer clients.  It writes the private Case API address to stderr and waits for those clients to act.  The Lawyer and Council APIs accept clients from any harness, including MCP clients through `aar-mcp`.  The output directory contains the durable case record and replay certificate.

```bash
export OPENROUTER_API_KEY=REPLACE_WITH_KEY

.bin/aar case \
  --complaint ../examples/ex01/complaint.md \
  --council-pool ../common/data/personas/pool.jsonl \
  --prompt-dir ../prompts/arb \
  --out-dir out/ex01
```

## Prompt Configuration

AAR owns the complete prompt catalog used by its lawyers, council members, preflight checks, observer, repair turns, and tool descriptions.  A repeatable `--prompt-file ID=PATH` option replaces individual catalog entries, while `--prompt-dir DIR` supplies a complete prompt set.  The [manual](manual.md#prompt-configuration) lists every identifier, filename, and replacement token.

## Layout

| Path | Purpose |
| --- | --- |
| `docs/` | Rules, practice guide, process and failure specifications, evidence handling, council notes, and proof references. |
| `engine/` | Lean arbitration engine and proofs. |
| `runtime/` | Go CLI, case runtime, case-owned HTTP APIs, and MCP adapter. |
| `../runtime/localrun/arb/` | `aar-run` launcher. |
| `../examples/` | Shared example complaints and case files. |
| `../prompts/arb/` | Complete editable AAR prompt set. |

## Output

The [manual](manual.md#output-packet) lists the files in a run packet, including `run.json`, `state.json`, `certificate.json`, `transcript.md`, `events.ndjson`, `evidence-manifest.json`, and `evidence-store/`.  `aar-run` directs the core packet to `OUT/aar-output/` and keeps its own logs and participant state beside it.  Keep the packet files together as the durable record of one case.

## License

The software is released under the repository-level MIT License in [../LICENSE](../LICENSE).  Trademark and related notice terms are in [../NOTICES.md](../NOTICES.md).
