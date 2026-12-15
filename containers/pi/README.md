# Pi Container Image

`containers/pi/` builds the local Podman image used by the ADC, AAR, AARD, and unified Quick launchers.  The image installs [Pi 1.8.0](https://www.npmjs.com/package/@earendil-works/pi-coding-agent/v/1.8.0), Pi MCP Adapter 7.0.1, Pi Web Access 0.48.0, [Playwright MCP 0.0.87](https://www.npmjs.com/package/@playwright/mcp/v/0.0.87), and Debian's Chromium.  It also installs `poppler-utils`, `tesseract-ocr` with English, `exiftool`, ImageMagick, `ffmpeg`, `unzip`, `p7zip`, `jq`, `file`, `xmllint`, `gnupg`, `pip`, and `venv` for lawyers' investigations.  The image uses `agentcourt-pi-sandbox` as its default name.  Each launcher starts Pi containers directly, mounts a private agent home directory, writes the applicable Pi and extension configuration there, and supplies the current role instructions.

## Files

| Path | Purpose |
| --- | --- |
| `Dockerfile` | Builds a local image with upstream Pi, the pinned Pi MCP adapter, pinned Pi Web Access, pinned Playwright MCP, Chromium, and investigation programs. |
| `build-image.sh` | Runs `podman build` for the local image. |

## Build

The build requires rootless Podman and network access to the base image and package registries.  The repository's `make build` compiles the commands.  The image has a separate build script.  From the repository root:

```bash
containers/pi/build-image.sh
PI_CONTAINER_IMAGE=my-pi-agent containers/pi/build-image.sh
```

## Runtime Use

The formal local runners use the image for every council or juror process and for lawyers whose profiles select Pi.  Unified Quick uses it for Pi lawyers.  Each council or juror agent receives a private `/home/user` mount containing its Pi settings, model configuration, and MCP server configuration, and receives its role instructions as the Pi prompt argument.  A Pi lawyer receives its retained state at `/home/user/state`, its work directory at `/home/user/work`, and, when the procedure supplies evidence, its evidence read-only at `/home/user/evidence`.  The standalone `adc-run`, `aar-run`, and `aard-run` commands accept `--pi-image` to select another image.  Without that flag, every launcher, including unified Quick, uses `PI_CONTAINER_IMAGE` from the environment when it is set and `agentcourt-pi-sandbox` otherwise.

| Runtime | Agent role | Case adapter | Search extension |
| --- | --- | --- | --- |
| `adc-run` | Lawyers and jurors | `/opt/pi-extensions/pi-mcp-adapter/node_modules/pi-mcp-adapter` | Pi Web Access for lawyers when enabled |
| `aar-run` | Lawyers and council members | `/opt/pi-extensions/pi-mcp-adapter/node_modules/pi-mcp-adapter` | Pi Web Access for lawyers when enabled |
| `aard-run` | Lawyers and council members | `/opt/pi-extensions/pi-mcp-adapter/node_modules/pi-mcp-adapter` | Pi Web Access for lawyers when enabled |
| `adjudicate --proc quick` | Plaintiff and defendant lawyers | `/opt/pi-extensions/pi-mcp-adapter/node_modules/pi-mcp-adapter` | `/opt/pi-extensions/pi-web-access/node_modules/pi-web-access/index.ts` when enabled |

Each Pi agent reads its case server from `mcp-adapter.json` in its Pi agent directory, because adapter 7.0.1 skips an unapproved `.mcp.json` in the working directory in print mode.  The file registers the case tools as direct tools named `<server>_<tool>`, so the model passes arguments typed by each tool's input schema.  It sets `appendStructuredContent` to false, because the case servers already put the whole result in the text content, and it limits a tool result to 128 KiB and saves a larger result to a file the agent can read.  Pi lawyers use the server names `adc`, `aar`, `aard`, and `quick`, because the adapter cuts a direct tool name longer than 64 characters.  Pi `settings.json` lists `-builtin:mcp` in `extensions`, which turns off Pi's built-in MCP extension.

The installed default council and juror pool uses OpenRouter and requires `OPENROUTER_API_KEY`.  Custom pools can select Anthropic, DeepSeek, Google, Hugging Face, OpenAI, OpenRouter, or xAI.  The launcher holds the selected upstream credentials and runs the shared model executor behind a local API.  Each Pi council or juror process receives a model alias and a bearer token for its opportunity.  The launcher declares image input for that model in Pi's `models.json` when the pool record's `input_modalities` metadata lists `image`, and Pi otherwise treats the model as text-only and replaces images in read results with text.  A Pi council member or juror may write at most 16384 output tokens per response, Pi's documented `maxTokens` default, unless its pool record sets an output-token limit.  The launcher applies the limit at the local API and in Pi's `models.json`, and the council and juror prompts state it with the reply that is expected.  The [model-endpoint guide](../../docs/model-endpoints.md) defines pool records, credentials, endpoint selection, and request accounting.

Council and juror containers run on an isolated rootless-Podman `pasta` network (`internal/pinet`).  The network forwards only the case MCP port and the local model API port to the host's loopback interface, so these agents have no internet, DNS, LAN, or other host access.  Pi lawyer containers use host networking for search and browsing.

A Pi lawyer profile selects its own provider and authentication.  OpenAI lawyers can use Codex subscription credentials from `~/.codex/auth.json`.  The launcher gives Pi the access token with an empty refresh token, so Pi cannot rotate the operator's Codex login, and it requires at least 24 hours of remaining access-token lifetime.  API-key profiles name their source environment variable.  The launcher passes that lawyer's selected credential to its container.  The [participant profile reference](../../adjudication-cli.md#participant-profiles) defines these settings.

ADC observes Pi's streamed execution events to enforce its per-opportunity court-submission error limit.  The default is 10, configurable through `adc-run --court-submission-error-limit` or `procedures.adc.court_submission_error_limit`.  The [ADC manual](../../adc/manual.md#local-pi-submission-errors) defines which failures count.

Pi in JSON print mode ends its session and exits with status 0 when the model writes a reply without a tool call.  When a Pi lawyer started by `aar-run`, `aard-run`, or `adc-run` exits that way before the case ends, the launcher reads the stop reason of the last assistant message in the lawyer's output.  If the model stopped normally, the launcher starts Pi again with `--continue`, which resumes the session saved in the lawyer's state directory, and sends the `continue.pi` launcher prompt, which tells the lawyer to call the wait tool.  It continues a lawyer at most 3 times per case, records each continuation as a separate participant process, and writes its output to `logs/pi-ROLE-continue-N.stdout`.  A stop for an error, an abort, or the output limit, a nonzero exit, or a fourth normal stop fails the case.  In ADC, a continued session keeps the court-submission error count of the opportunity it continues.  Quick does not continue its Pi lawyers.

## Lawyer Web Search

Quick, AAR, AARD, and ADC enable lawyer search by default through their procedure settings.  For a Pi lawyer, the launcher loads the exact Pi Web Access entry point and preserves extension and skill discovery from the retained Pi state.  An explicit false setting omits Pi Web Access and records `enabled: false` for that participant.

The generated `searchRouting.providers` value is `["openai", "exa"]`.  Pi Web Access uses existing OpenAI authentication when available and advances to its key-free Exa MCP provider after transient, quota, network, or invalid-response failures.  Quick therefore requires no search-specific credential, and the participant record retains the ordered provider list beside `mechanism: "pi_web_access"`.

The Pi lawyer command sets `defaultTools` to `read`, `bash`, `edit`, `write`, `grep`, `find`, and `ls`, and loads the case tools as direct tools for every assignment.  Search-enabled assignments also load `web_search`, `source_check`, `fetch_content`, `get_search_content`, image handling, GitHub cloning, YouTube, video, and PDF analysis with workflow `none` and automatic browser opening disabled.  `toolActivation` is `eager`, so the search tools are available from the first request instead of after a `web_enable` call.  The launcher removes `EXA_API_KEY`, `PI_ALLOW_BROWSER_COOKIES`, and `FEYNMAN_ALLOW_BROWSER_COOKIES` from the child environment.

Pi runs as container root under rootless Podman so a lawyer can install a needed program during a turn.  The retained Pi home and case workspace preserve user-installed Pi packages, skills, downloads, programs, and analysis files across later invocations, while a system package installed into the temporary container filesystem lasts for that invocation.  Canonical evidence appears through a separate read-only mount at `/home/user/evidence`.

## Lawyer Browser

A Pi lawyer's `mcp-adapter.json` also names the server `browser`, which runs `playwright-mcp --headless --no-sandbox --isolated --caps pdf --executable-path /usr/bin/chromium`.  The adapter registers Playwright's tools under their own `browser_*` names (`toolPrefix` `none`), starts the server on the first browser call, and keeps it running until the session ends (`lazy-keep-alive`).  `inheritEnv` is false, so the server process does not receive the lawyer's provider credentials.  The browser keeps its profile in memory, and a file the lawyer names, such as a screenshot or a saved PDF, is written relative to the case workspace.  Chromium runs without its own sandbox, and the container is the isolation boundary.  Council members and jurors receive no browser server.  An image passed with `--pi-image` must provide `playwright-mcp` and `/usr/bin/chromium` for the browser tools to load.

[Pi Web Access](https://github.com/nicobailon/pi-web-access) is a third-party Pi extension and executes with the authority of the Pi process.  The Dockerfile pins its [0.48.0 npm release](https://www.npmjs.com/package/pi-web-access/v/0.48.0) by tarball URL and SHA-512 digest and disables lifecycle scripts during installation.  Pi's [package security guidance](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/README.md#pi-packages) describes the authority granted to an installed extension.
