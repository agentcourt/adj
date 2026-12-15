# Iran airspace May 24 condition

This example runs an open-record arbitration of the factual condition behind Polymarket's May 24 market in the "Iran closes its airspace by...?" event.

The directory holds only the proposition in `situation.md` and the market-rule record in `market-page.txt`.  `aar complain` generates the complaint from `situation.md`, and `aar-run` enables lawyer web search by default so that the lawyers can search the public record.  `aar-run` starts the core, the MCP adapter, two Pi lawyers, and a Pi council, and [Agent Arbitration](../../arb/README.md#requirements) lists its requirements.

## Proposition

By May 24, 2026, 11:59 PM ET, Iran initiated a major non-weather closure of its airspace within the meaning of the market rule.

## Run

From `arb/`:

```bash
stamp="$(date -u +%Y%m%d-%H%M%S)"
work="out/iran-airspace-may24-complaint-$stamp"
out="out/iran-airspace-may24-$stamp"
mkdir -p "$work"

.bin/aar complain \
  --situation ../examples/iran-airspace-may-24-condition-open-record/situation.md \
  --out "$work/complaint.md"

.bin/aar-run \
  --aar-bin .bin/aar \
  --mcp-bin .bin/aar-mcp \
  --complaint "$work/complaint.md" \
  --file ../examples/iran-airspace-may-24-condition-open-record/market-page.txt \
  --invalid-attempt-limit 5 \
  --prompt-dir ../prompts/arb \
  --launcher-prompt-dir ../prompts/arb \
  --out-dir "$out"
```

The generated complaint lies outside the example directory, so the explicit `--file` argument supplies `market-page.txt` as the only initial evidence in place of directory scanning.
