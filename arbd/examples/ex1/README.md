# Example 1

This example asks an authorship-and-reuse question about two sonnets.  The first file states that its author wrote the first sonnet in 2024.  The second file states that its author wrote a very similar but not identical sonnet in 2025.

The case asks how much of the second sonnet was really the first sonnet.  The record is narrow on purpose, because the point of the example is to force the council to reason from the texts themselves rather than from side issues.  The run exercises the `Question` complaint format, the case-file scan, and the final `member_id -> answer` map.

Run these commands from `arbd/`.  `aard validate` parses the complaint.  `aard-run` starts the core, the MCP adapter, two Pi lawyers, and a Pi council, and the core admits both sonnets as initial evidence by scanning the complaint directory.  The [Agent Arbitration Degree Manual](../../manual.md#complete-local-run) lists the credential and container requirements.

```bash
make build
make test
make prove
.bin/aard validate --complaint examples/ex1/complaint.md
.bin/aard-run \
  --aard-bin .bin/aard \
  --mcp-bin .bin/aard-mcp \
  --complaint examples/ex1/complaint.md \
  --council-pool ../common/data/personas/pool.jsonl \
  --prompt-dir ../prompts/arbd \
  --launcher-prompt-dir ../prompts/arbd \
  --out-dir out/ex1
```

`out/ex1/aard-output/` contains the complete degree-adjudication record.  `run.json` and `state.json` preserve the terminal result, while `events.ndjson`, `work-notes.ndjson`, `transcript.md`, and `digest.md` provide event and written views.  Check `certificate.json` with `.bin/aard verify-certificate --dir out/ex1/aard-output`.
