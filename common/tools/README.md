# Common Tools

This directory contains shared documentation and proof-maintenance tools for the core procedures.  Each program reads procedure source or documentation and writes a derived document or diagram.  The runtime and command packages do not invoke these programs.

## Files

| File | Role |
| --- | --- |
| `gendiagram.sh` | Render one Mermaid file to PNG with `mmdc` and a local Chromium: `gendiagram.sh INPUT.mmd OUTPUT.png`. |
| `gentheorems.py` | Sort a theorem catalog and generate its Markdown table.  `--sync-proofs DIR` first replaces the catalog with the public theorem and lemma declarations under `DIR`, retaining annotations for declarations that remain. |
| `proofstats.sh` | Count proof files, `theorem` and `lemma` declarations, lines, and bytes under the current procedure directory's `engine/Proofs/`, and write `docs/proofstats.md` or the path given as its argument. |

## Theorem catalogs

Run `gentheorems.py` from a procedure directory.  With no positional paths, it reads and rewrites `theorems.tsv` and writes `docs/theorems.md`.  The synchronization form scans the direct `*.lean` children of the proof directory, requires a namespace in every file, records each declaration whose line begins with `theorem` or `lemma`, and retains importance and comment fields when the filename and local declaration name still match.

```bash
uv run python ../common/tools/gentheorems.py --sync-proofs engine/Proofs
```

Supplying `TSV MARKDOWN` selects other input and output paths.  Omitting `--sync-proofs` sorts the existing TSV and regenerates its Markdown table without scanning Lean source.
