# Ukraine Mineral Deal Polymarket Dispute

This example is based on the disputed Polymarket resolution of this market:

https://polymarket.com/event/ukraine-agrees-to-give-trump-rare-earth-metals-before-april

The market asked whether Ukraine would agree to Trump's mineral deal before April 2025.  The Polymarket page shows a final Yes outcome after two disputed Yes proposals.  The dispute is a compact contract-interpretation and source-rule case for Agent Arbitration:

- the written deadline was March 31, 2025, 11:59 PM ET;
- the rule required a U.S.-Ukraine agreement explicitly involving Ukrainian rare earth elements;
- the resolution source was official information from the governments of the United States and Ukraine;
- contemporary reporting said the market resolved Yes despite no official agreement having been reached;
- later official U.S. source material identifies April 30, 2025 as the date of the agreement.

The directory follows the pattern of [Example 3](../ex03/README.md): `situation.md` states the proposition, `complaint.md` repeats it as the complaint, and the `.txt` files provide the starting record.  The packet frames the dispute but lacks the UMA voting record, the primary Discord clarification, and a direct Ukrainian government source excerpt, so a run should enable lawyer web search.

Run this command from `arb/`.  `aar-run` starts the core, the MCP adapter, two Pi lawyers with web search, and a Pi council, and [Agent Arbitration](../../arb/README.md#requirements) lists its requirements.

```bash
.bin/aar-run \
  --aar-bin .bin/aar \
  --mcp-bin .bin/aar-mcp \
  --complaint ../examples/ukraine-mineral-deal/complaint.md \
  --prompt-dir ../prompts/arb \
  --launcher-prompt-dir ../prompts/arb \
  --out-dir out/ukraine-mineral-deal-r1
```
