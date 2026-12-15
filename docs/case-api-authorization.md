# Case API Authorization

Status: draft for review, 2026-12-14.

The private case APIs of ADC, AAR, and AARD accept any caller and take the caller's identity from a request field.  A lawyer agent with shell access can reach those APIs on the host's loopback interface and act or read as another role.  This design proposes one bearer token per run that only the MCP servers and the run's own processes hold, which Quick already uses for its case API.

## Current Behavior

Each procedure runs its case API as an HTTP server and an MCP server in front of it.  Agents receive only the MCP URL and a signed per-assignment capability (`internal/mcpcap`).  The MCP server verifies the capability's HMAC, derives `role_id` or `member_id` from its principal, and forwards the request to the case API (`common/mcpbridge/capability.go`, `common/mcpbridge/arbitration.go`, `adc/runtime/mcp/adapter.go`).

| Procedure | Case API authentication | Caller identity | Checks on identity |
| --- | --- | --- | --- |
| ADC (`adc/runtime/runner/roleapi.go`) | None | `role_id`, `principal_id` from the query or body | `/do` and `/fail` require the active turn's role and principal.  Reads accept any nonblank role.  `observer` sees any active turn.  `/result` returns the unredacted final state to any caller with the case ID. |
| AAR (`arb/runtime/proceeding/lawyerapi.go`, `councilapi.go`) | None | `role_id` or `member_id` from the query or body | Lawyer role must be plaintiff, defendant, or observer.  Mutations require the active turn's role or seat. |
| AARD (`arbd/runtime/proceeding/`) | None | Same as AAR | Same as AAR. |
| Quick (`quick/lawyerapi.go`) | Run-wide bearer token, constant-time compare | `role_id` | Role must be plaintiff, defendant, or observer.  The token grants every role. |

The case APIs bind `127.0.0.1` on a random port by default (`runtime/localrun/*/localrun.go`, `resolveListenAddr`).  Pi lawyers, Pi jurors, and Pi council members run with `--network host` (`internal/lawyer/launcher.go`, `runtime/localrun/*/localrun.go`), so they share the host's loopback interface.  The code never gives an agent the case API port, but an agent with a shell can find it by scanning loopback ports.  OpenClaw containers started by `adjudicate` for ADC, AAR, and AARD get no `--network` flag and reach the host through `host.docker.internal`.  I have not tested whether they can reach a service bound to the host's loopback address.

A Pi lawyer that finds the ADC port can read the opposing lawyer's active turn and prompt through `/roleapi/v1/get?role_id=defendant`, submit that lawyer's decision when the opponent holds the turn, and read the unredacted final state.  The AAR and AARD lawyer and council APIs allow the same substitution for lawyer roles and council seats.  No run has shown an agent doing this; the exposure follows from the code.

The run commands accept `--caseapi-addr` with no loopback check (`cmd/adc-run`, `cmd/aar-run`, `cmd/aard-run`, `aar case`, `aard case`, `adc run`, `quick case`).  Only the model gateway rejects a non-loopback address (`common/modelgateway/server.go`).

## Options

| Option | Effect | Cost |
| --- | --- | --- |
| (a) Run-wide case API token held by the MCP servers | Each case API requires `Authorization: Bearer` with a token generated per run.  The token reaches the case core and the MCP child through files that are deleted after startup, as in Quick (`runtime/adjudicate/quick_runner.go`, `internal/mcpchild`).  Agents never receive it, so every agent request passes through capability verification.  Identity still comes from `role_id`, which only the MCP server sets. | About one day: middleware in three APIs (Quick's `authorized` function), token generation in three local runners, the existing `--api-bearer-token` flag in `aar-mcp`, `aard-mcp`, and `adc-mcp`, host-side status and failure calls, standalone `case` commands, and tests. |
| (b) Case API verifies the agent's capability | The MCP server forwards the agent's signed capability, and the case API verifies it with the same key and takes the role from its claims.  The `role_id` field is removed. | About two days.  The case core needs the signing key, and every host-side caller (local runner status checks, failure reports, observers) needs its own capability.  It protects against a faulty MCP server, which runs as a trusted host process. |
| (c) Container network isolation | Pi containers use rootless Podman's `pasta` network without host loopback access, with only the MCP port reachable. | Does not protect against other local processes.  Changes networking for the browser, search, and model gateway access, which need separate testing. |

## Recommendation

I recommend (a), with a loopback check on `--caseapi-addr` in the same change.  Option (a) closes the path an agent can use today, reuses Quick's code and the existing MCP flags, and keeps one identity rule: the MCP server derives the role from a verified capability.  Option (b) adds key distribution to defend against a host process the run already trusts.  Option (c) can follow later if agents must not reach other loopback services, such as the model gateway.

## Questions for Review

1. Should the ADC `/result` response and the observer's `get_case_result` keep returning the unredacted final state, including jurors' votes and private role data, once the case ends?
2. Should `--caseapi-addr` reject a non-loopback address, or accept one only when the token is set?
3. Does any external client outside adj call these case APIs directly?  Such a client would need the token.
