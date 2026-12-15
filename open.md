# Open Items

This file lists approved work that is not done in `adj`.  The decisions came from the `adjudication` repository, where the work was planned before `adj` became its successor, and from design reviews in `adj`.

## Approved work

| Item | Scope |
| --- | --- |
| Protective-order file access | [Protective-Order File Access](adc/docs/protective-order-access.md): structured order terms, a party motion, enforcement in the Lean role view and exhibit check, juror access limited to admitted exhibits, the role view in `get_case_result`, and `get_juror_context` removed from jurors. |

## Decided without change

| Item | Record |
| --- | --- |
| Authorization for the private case APIs | [Case API Authorization](docs/case-api-authorization.md): the ADC, AAR, and AARD case APIs stay unauthenticated, and `--caseapi-addr` keeps accepting any address. |
