# Council Constitution

`aar case` constitutes the council that decides the case.  Council constitution begins after the complaint has been parsed, the case policy has been loaded, and the initial evidence has been captured.  It finishes before the Lean engine accepts the case and opens the first attorney turn.

The runtime draws council members from a pool file, converts the draw into Lean input, and then asks the Lean engine to initialize the case with that exact list.  The engine performs a second set of checks on the incoming council and rewrites each member into a seated state before the case becomes active.  Once initialization succeeds, the constituted council is recorded immediately in the event stream and later in the final evidence.

| Stage | Code path | Effect |
|---|---|---|
| CLI configuration | [case command](../runtime/cmd/aar/case.go) | Loads policy, applies the council-size, required-vote, and pool overrides, and builds proceeding options. |
| Pool loading | [persona loader](../../common/persona/persona.go) | Reads the pool file, validates model ids, resolves persona files, and loads persona text. |
| Sampling and preflight | [council preflight](../runtime/proceeding/council_preflight.go) and [shared selector](../../common/councilsample/selector.go) | Balances endpoints and configurations, checks availability, and assigns seat ids. |
| Engine initialization | [Lean engine](../engine/Main.lean) | Requires exact council length, requires unique member ids, rewrites all members to `seated`, and opens the case. |
| Recording | [main proceeding](../runtime/proceeding/run.go) and [renderer](../runtime/proceeding/render.go) | Writes the constituted council into the initialization event and the final run evidence. |
| Deliberation order | [Lean engine](../engine/Main.lean) | Selects the first seated member who has not yet voted in the current round. |

## Entry Point

`aar case` loads the complaint, resolves the shared `common` tree, loads the arbitration policy, and applies the explicit CLI overrides before it touches the council pool.  The policy controls council size and the decision threshold, so those values must be fixed before sampling begins.  The default policy in [the proceeding policy layer](../runtime/proceeding/policy.go) and [the repository policy file](../etc/policy.json) sets `council_size` to `5` and `required_votes_for_decision` to `3`.

The case command accepts `--council-size` and `--required-votes` as direct overrides, and then validates the resulting policy before it starts the run.  [Policy validation](../runtime/proceeding/policy.go) requires a positive council size, a positive threshold, a threshold no greater than the council size, and a strict-majority relation `2 * required_votes_for_decision > council_size`.  That validation determines the shape of the deciding body before the runtime reads a single council record from the pool.

## Pool File

The pool file comes from `--council-pool` when the caller supplies it.  Otherwise the CLI uses `./pool.jsonl` when that file exists, falling back to `<common-root>/data/personas/pool.jsonl`.  The file is newline-delimited JSON, and each usable line must be a request spec with `openrouter_model_id` or explicit `endpoint` and `model`, provider routing fields such as `endpoint_tag` and `quantization` when available, and a persona path.

Each usable line becomes one sampleable record.  The loader resolves the persona filename from the pool directory and then through the shared common tree, reads the persona text, and requires non-empty text.  Repeated lines remain separate entries.  A single entry can also occupy several seats.

The direct council request requires the `tools` parameter for `submit_council_vote`.  With the direct backend, preflight excludes a candidate whose pool record lists endpoint `supported_parameters` without `tools` and records the replacement cause.  A record without endpoint capability metadata, or any record under the `councilapi` backend, proceeds to the provider availability check.

## Sampling

[Council preflight](../runtime/proceeding/council_preflight.go) passes the pool endpoints, council size, allowed endpoints, and minimum distinct endpoint count to the shared selector.  For each seat, the selector chooses an eligible endpoint with the fewest assigned seats, then a record for that endpoint with the fewest assigned seats.  It breaks ties with cryptographic randomness.  Configurations remain eligible after acceptance, so a council can have more seats than the pool has records.

The runtime checks a selected record's availability before accepting it and caches success for later seats.  A failed record becomes ineligible.  A credential failure excludes its endpoint.  Selection fails if the remaining choices cannot fill the council or satisfy `--minimum-distinct-council-endpoints`.  Repeated `--council-endpoint` flags restrict eligible endpoints.  The [model-endpoint guide](../../docs/model-endpoints.md) defines the shared pool format and credential rules.

The accepted order determines the seat ids.  The first accepted record becomes `C1`, the second becomes `C2`, and the sequence continues until preflight seats `council_size` records.  Each seat carries the synthetic `member_id`, selected model id, request spec, persona filename, and loaded persona text.

The [council seat type](../runtime/proceeding/types.go) serializes the member id, model, persona filename, and request specification.  It keeps loaded persona text in memory for prompting.

## Lean Initialization

After sampling, the runtime converts the drawn seats into Lean input with [the council mapper](../runtime/proceeding/helpers.go).  Each mapped entry includes `member_id`, `model`, `persona_filename`, and `status`, with `status` set to `seated` before the request is sent.  The Go bridge in [the Lean engine wrapper](../runtime/lean/engine.go) packages that list into an `initialize_case` request together with the proposition and the current policy state.

[The Lean initializer](../engine/Main.lean) requires a nonempty council, a list length matching `policy.council_size`, and nonempty, trimmed, unique `member_id` values.  It also validates the policy and the initial evidence catalog.  When those checks pass, it rewrites every incoming member to `status := "seated"`, resets `deliberation_round` to `1`, clears `council_votes`, sets case status to `active`, and moves case phase to `openings`.

That second initialization step fixes the authoritative council state inside the engine.  The Go runtime may have sampled and labeled the seats, but the Lean state becomes the source of truth for who is seated and which round is current.  From that point forward, attorney turns, council turns, vote recording, and removal all operate against the initialized Lean state rather than against the original pool file or the pre-init draw structure.

## Recording

The runtime records the constituted council as soon as initialization succeeds.  [The main proceeding](../runtime/proceeding/run.go) first appends one `council_member_replaced` event for each candidate that preflight replaced, naming the seat, the unavailable and replacement models, and the cause.  It then appends a `run_initialized` event that includes the complaint, the evidence standard, the council backend, the attorney configuration, the full council list, and the preflight replacements.

The [renderer](../runtime/proceeding/render.go) writes the council list to the top-level `council` field in `run.json` and to `council.json`.  Both files preserve the roster selected at initialization.

## Vote Order

When the case reaches deliberation, [the Lean selection function](../engine/Main.lean) chooses the first seated member in `council_members` who has yet to vote in the current round.  The first round therefore calls members in sampled seat order: `C1`, then `C2`, then `C3`, and so on.

The default council backend calls the selected provider directly and gives the model a rendered record plus one function, `submit_council_vote`.  With `--council-backend councilapi`, the runtime waits for an external council member to call the Council API.  The external path preserves the same Lean vote transition and gives the member the read-only tools `get_case`, `list_evidence`, `stat_evidence`, and `read_evidence_range`, plus `submit_council_vote`.  Council members do not receive upload or evidence-submission tools.  The procedural boundary is: lawyers build the record; council members decide from the admitted record.

The procedure waits for all seated members to vote in a round before resolving that round.  [The deliberation continuation rule](../engine/Main.lean) compares the current-round vote count to the number of seated members, and then resolves to `demonstrated`, `not_demonstrated`, or `no_majority`, or advances to the next round.  The strict-majority policy check keeps the two substantive outcomes mutually exclusive within a valid policy.

## Status Changes

The council can shrink during deliberation through explicit status change.  The runtime path for that change is council opportunity failure in [the direct council runtime](../runtime/proceeding/council.go) or [the Council API](../runtime/proceeding/councilapi.go), which calls Lean `fail_opportunity` and marks the member `failed`.  Lean permits that transition only during deliberation, only for a known seated member, and only before that member has cast a vote in the current round.

After failure, the member remains present in `council_members`, but the member no longer counts as seated.  Later calls to the next-member selector therefore skip that seat, and later rounds use the smaller seated body.  The runtime records that change as an `opportunity_failed` event and a `council_member_removed` event, so the event stream shows both the originally constituted council and the later status transition.

A member fails with `deadline_expired`, `attempts_exhausted`, or, under the direct backend, `request_failed`, and a supervising Council API client can report `agent_exited` or `agent_output_limit_exceeded`.  [AAR Case Failures](case-failures.md#rules) defines each reason.  When a failure leaves fewer seated members than `required_votes_for_decision`, the deliberation continuation rule closes the case with `no_majority` once every remaining seated member has voted in that round.

## Pi Council Under `aar-run`

`aar-run` starts the core with `--council-backend councilapi` and runs each council opportunity as one Pi process in a rootless Podman container.  The container's pasta network forwards only two ports to the host's loopback interface: the `aar-mcp` port, which the member reaches at `127.0.0.1`, and the port of the launcher's model gateway.  Outbound sockets bind to `127.0.0.1` and IPv6 is off, so a council member cannot reach the internet, DNS, the case API, or any other host port.  Pi lawyers keep host networking, and `--podman-mcp-host` applies to them only.  [`internal/pinet`](../../internal/pinet/pinet.go) builds the network setting, and `piRunArgs` in the [AAR local runner](../../runtime/localrun/arb/localrun.go) applies it.

The model gateway holds the provider credentials and gives each opportunity its own model alias and bearer token.  When the pool record's `input_modalities` metadata lists `image`, the member's Pi model entry declares text and image input with image-resize limits, so images in Pi `read` results reach the model.  Without that declaration Pi treats the model as text-only and replaces images with text.  Pi's `httpIdleTimeoutMs` equals the gateway's upstream request timeout, `aar-run --council-timeout-seconds` (default 900), because the gateway writes no response byte until the upstream request completes.  The same value sets the core's council turn deadline.

The launcher reports `agent_exited` through `/councilapi/v1/fail` when a Pi process exits before voting, and `agent_output_limit_exceeded` when its combined stdout and stderr exceed `--council-output-limit-bytes` (default 128 MiB).  A failed member's MCP wait tool returns the `mcp.wait.member_failed` text, which tells the member that its seat failed and the case continues without it.  The [AAR Local Runner](../../runtime/localrun/arb/README.md) guide describes the Pi homes, logs, token limits, and container cleanup.
