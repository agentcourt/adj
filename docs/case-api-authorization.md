# Case API Authorization

Status: decided 2026-12-14.

The private case APIs of ADC, AAR, and AARD accept any caller and take the caller's identity from a request field.  A lawyer agent with shell access can reach those APIs on the host's loopback interface and act or read as another role.  The decision on 2026-12-14 leaves the APIs and their listen address unchanged and limits what ADC's `get_case_result` returns to each role.

## Current Behavior

Each procedure runs its case API as an HTTP server and an MCP server in front of it.  Agents receive only the MCP URL and a signed per-assignment capability (`internal/mcpcap`).  The MCP server verifies the capability's HMAC, derives `role_id` or `member_id` from its principal, and forwards the request to the case API (`common/mcpbridge/capability.go`, `common/mcpbridge/arbitration.go`, `adc/runtime/mcp/adapter.go`).

| Procedure | Case API authentication | Caller identity | Checks on identity |
| --- | --- | --- | --- |
| ADC (`adc/runtime/runner/roleapi.go`) | None | `role_id`, `principal_id` from the query or body | `/do` and `/fail` require the active turn's role and principal.  Reads accept any nonblank role.  `observer` sees any active turn.  `/result` checks only the case ID. |
| AAR (`arb/runtime/proceeding/lawyerapi.go`, `councilapi.go`) | None | `role_id` or `member_id` from the query or body | Lawyer role must be plaintiff, defendant, or observer.  Mutations require the active turn's role or seat. |
| AARD (`arbd/runtime/proceeding/`) | None | Same as AAR | Same as AAR. |
| Quick (`quick/lawyerapi.go`) | Run-wide bearer token, constant-time compare | `role_id` | Role must be plaintiff, defendant, or observer.  The token grants every role. |

The case APIs bind `127.0.0.1` on a random port by default (`runtime/localrun/*/localrun.go`, `resolveListenAddr`).  Pi lawyers run with `--network host` (`internal/lawyer/launcher.go`), so they share the host's loopback interface.  The code never gives an agent the case API port, but an agent with a shell can find it by scanning loopback ports.  OpenClaw containers started by `adjudicate` for ADC, AAR, and AARD get no `--network` flag and reach the host through `host.docker.internal`.  Only Quick's OpenClaw lawyers use host networking (`runtime/adjudicate/agent_profile.go`).  I have not tested whether an OpenClaw container without host networking can reach a service bound to the host's loopback address.

Pi jurors and Pi council members run on an isolated network (`internal/pinet`): rootless Podman's pasta forwards only the case MCP port and the model gateway port from the container's loopback to the host's loopback, binds outbound sockets to 127.0.0.1, and turns off IPv6.  With Podman 5.4.2 a container with this setting reached the forwarded port and no other host loopback port, the host's own address, the LAN, DNS, or the internet.  They therefore cannot reach the case APIs or the internet.  Before this change they ran with host networking.  In the ADC run `case-499299b5edeb78d66507deacf10935dd` (2026-12-15), one juror installed Python packages with `pip`.  Another juror, whose model cannot view images, fetched `openrouter.ai`, sent its gateway token there, and sent its own chat request to the adj model gateway.  OpenRouter rejected the token, which is a gateway token rather than a provider key, and the gateway rejected the request because it dropped the session's prior messages.  No juror searched for information about the case.  The juror prompt now tells jurors not to research or investigate the case, use network access, or consult any other source, person, or model.  That instruction follows the Judicial Conference's "Proposed Model Jury Instructions: The Use of Electronic Technology to Learn or Communicate about a Case" (June 2020).  The isolated network now enforces that instruction, and the lawyer prompts tell lawyers to provide text or Markdown versions of evidence that jurors or council members should examine.

A Pi lawyer that finds the ADC port can read the opposing lawyer's active turn and prompt through `/roleapi/v1/get?role_id=defendant`, submit that lawyer's decision when the opponent holds the turn, and read the final state through `/roleapi/v1/result`.  The AAR and AARD lawyer and council APIs allow the same substitution for lawyer roles and council seats.  No run has shown an agent doing this.  The exposure follows from the code.

The run commands accept `--caseapi-addr` with no loopback check (`cmd/adc-run`, `cmd/aar-run`, `cmd/aard-run`, `adc case`, `adc scenario`, `aar case`, `aard case`, `quick case`).  Only the model gateway rejects a non-loopback address (`common/modelgateway/server.go`).

adjservices' ADC service forwards `/roleapi/v1/*` from its own clients to the case core and authenticates no one (`adjservices/service/adc/service.go`, `proxyRoleAPI`).  Its clients therefore choose `role_id` freely.  Any later authorization change in adj needs a matching change in that proxy.

## Options Considered

| Option | Effect | Cost |
| --- | --- | --- |
| (a) Run-wide case API token held by the MCP servers | Each case API requires `Authorization: Bearer` with a token generated per run.  `mcpchild` already writes the token to a private file and passes `--caseapi-bearer-token-file`, which `quick-mcp` accepts.  `aar-mcp`, `aard-mcp`, and `adc-mcp` would need the same flag in place of `--api-bearer-token`, which takes the token on the command line and has no caller in adj. | About one day, plus the adjservices proxy. |
| (b) Case API verifies the agent's capability | The case API verifies each agent's signed capability and takes the role from its claims. | About two days.  Every host-side caller needs its own capability. |
| (c) Container network isolation | Pi containers use rootless Podman's `pasta` network without host loopback access.  Done for Pi jurors and council members on 2026-12-15; Pi lawyers keep host networking for search and browsing. | Changes browser, search, and model gateway networking.  Other local processes still reach the APIs. |
| (d) Leave as is | The exposure stays recorded here. | None. |

## Decision

The user chose (d) for authorization and left `--caseapi-addr` without a loopback check.  The user also decided that ADC's `get_case_result`, which every ADC assignment has, returns the caller's Lean role view of the final state instead of the unredacted state.  The full final state stays in the run result and the certificate.
