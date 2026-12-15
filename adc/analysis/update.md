# Diagram maintenance

`analysis/` holds Mermaid source files and paired Markdown explanations.  The `.mmd` files are the diagram sources.  Rendered PNGs are local build products, and the repository does not track them.  The [procedure execution overview](../docs/logic.md) links to the Markdown explanations.

## Contents

| Source | Local render | Subject |
|---|---|---|
| `lean-simple-flow.mmd` | `lean-simple-flow.png` | Lean request loop: initialize, role view, next opportunity, apply decision, step |
| `lean-complete-flow.mmd` | `lean-complete-flow.png` | Lean control flow: request routing, filing, pretrial, trial, post-judgment, and guards |
| `formal-pipeline.mmd` | `formal-pipeline.png` | complaint-or-scenario entry path into the Go runner and Lean loop |
| `demo-lifecycle.mmd` | `demo-lifecycle.png` | end-to-end demo: complaint staging, strategies, scenario, direct or external turns, and final result |
| `role-view-enforcement.mmd` | `role-view-enforcement.png` | role visibility, support operations, and decision validation for direct and external agents |
| `state-phase-transitions.mmd` | `state-phase-transitions.png` | case-status and trial-phase transitions, plus Rule 56 and bench-only notes |

## Editing rules

Edit the Mermaid source for the concept you changed, and edit every diagram that the change affects.  A new opportunity-validation step, for example, can affect both `lean-complete-flow.mmd` and `role-view-enforcement.mmd`.  Do not edit rendered PNGs.  When a diagram changes, update its Markdown explanation, including the note on where the source differs from the code.

## Regeneration

The [diagram helper](../../common/tools/gendiagram.sh) takes one Mermaid file and one PNG output path.  It requires `mmdc` and Chromium or Chrome in `PATH`.  Run the commands in this section from the `adc/` directory.

Regenerate one diagram:

```bash
../common/tools/gendiagram.sh analysis/lean-simple-flow.mmd analysis/lean-simple-flow.png
```

Regenerate all diagrams in `analysis/`:

```bash
for f in analysis/*.mmd; do
  ../common/tools/gendiagram.sh "$f" "${f%.mmd}.png"
done
```

The helper renders at `MMDC_SCALE=4` by default, because the diagrams are dense and lower scales produce PNGs too small to read.  Set `MMDC_SCALE` to change the scale:

```bash
MMDC_SCALE=6 ../common/tools/gendiagram.sh analysis/lean-complete-flow.mmd analysis/lean-complete-flow.png
```

## Checks after regeneration

1. Open each PNG and check for clipped labels, overlapping edges, and unreadable text.
2. Check that every `.mmd` file has a matching `.png`.
3. If you changed a Lean control-flow diagram, compare its labels with the request names and actions in `engine/ADC/Core.lean` and `engine/Main.lean`.
4. If you changed an agent or visibility diagram, compare its labels with the Role API operations in `runtime/runner/roleapi.go`, the support operations in `runtime/runner/reference_tools.go`, and the MCP tools in `runtime/mcp/adapter.go`.
