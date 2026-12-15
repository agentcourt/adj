# AAR Acceptance Example

This directory contains a compact documentary arbitration.  The proposition concerns Samantha's representation about when an essay would be complete and the claimant's reliance on that representation.  The record includes the assignment, admission, messages, approvals, invoices, work orders, time records, damages, and detached-signature material.

Run these commands from `arb/`.  `aar validate` parses the complaint.  `aar-run` starts the core, the MCP adapter, two Pi lawyers, and a Pi council.  The lawyers read Codex subscription credentials from `~/.codex/auth.json`, and [Agent Arbitration](../../arb/README.md#requirements) lists the other requirements.

```bash
make build
make test
make prove
.bin/aar validate --complaint ../examples/ex01/complaint.md
.bin/aar-run \
  --aar-bin .bin/aar \
  --mcp-bin .bin/aar-mcp \
  --complaint ../examples/ex01/complaint.md \
  --council-pool ../common/data/personas/pool.jsonl \
  --prompt-dir ../prompts/arb \
  --launcher-prompt-dir ../prompts/arb \
  --out-dir out/ex01
```

`out/ex01/aar-output/` contains the complete arbitration record.  `run.json` and `state.json` preserve the terminal result, while `events.ndjson`, `work-notes.ndjson`, `transcript.md`, and `digest.md` provide event and written views.  Check `certificate.json` with `.bin/aar verify-certificate --dir out/ex01/aar-output`.
