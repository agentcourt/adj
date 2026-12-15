# Open Items

This file lists approved work that is not done in `adj` and decisions to leave a known problem unchanged.  [Protective-Order File Access](adc/docs/protective-order-access.md) records the last completed design.

## Deferred work

| Item | Record |
| --- | --- |
| Pool identifier format | The installed `common/data/personas/pool.jsonl` came from the `adjudication` repository, whose `endpoint_variant_id` values are 24-character hex strings and whose `variant.endpoint_variant_key` has eight fields.  The `adj` pool tools write `openrouter:` identifiers and seven-field keys (`model-pool/tools/model_inventory.py`).  Decided 2026-12-15: regenerate the pool with the `adj` tools together with the long-context check, which needs a new pool. |

## Decided without change

| Item | Record |
| --- | --- |
| Authorization for the private case APIs | [Case API Authorization](docs/case-api-authorization.md): the ADC, AAR, and AARD case APIs stay unauthenticated, and `--caseapi-addr` keeps accepting any address. |
