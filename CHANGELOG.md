# Changelog

Notable changes to `mcp-vmanomaly` are documented in this file. Release sections are also
published as the corresponding GitHub release notes.

## [Unreleased]

### Improvements

- Embed deployment manuals in documentation search: the `victoria-metrics-anomaly` and `victoria-metrics-anomaly-mcp` Helm chart pages and changelogs, and the VM Operator `VMAnomaly`, `VMAnomalyConfig` and license/ESA pages. Copilot can now answer chart version, values and ESA acceptance questions from the docs.

## [v0.7.3] - 2026-12-16

### Security

- Build with Go 1.27.5 to address [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052), [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051) and [GO-2026-7049](https://pkg.go.dev/vuln/GO-2026-7049) in the HTTP standard library and [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038) in `encoding/json`.

### Improvements

- `vmanomaly_generate_alert_rule` accepts `min_consecutive_points` to fire only on streaks of anomalous points. On vmanomaly v1.34.1+ the generated rule fires once a streak reaches that length; regenerate rules produced by older servers.
- Recommendation guidance keeps one timezone per multivariate model: vmanomaly v1.34.1+ warns when a multivariate model's queries use different `tz` values and learns their calendar patterns in UTC. For one series that mixes regions, split it by region or use the dominant region's timezone.
- Refresh embedded documentation for vmanomaly v1.34.1 from merged vmdocs: example vmalert rule timing, timezone guidance for mixed regions and multivariate models, UI v1.12.3 notes and v1.34.1 compatibility rows.
- Sync the embedded preset guide from [VictoriaMetrics/skills](https://github.com/VictoriaMetrics/skills): it states the ESA acceptance checks for vmanomaly v1.33.0+ itself (explicit user choice, verified image and chart/Operator support, `-eula` for Compose, `extraArgs.eula` for Helm, `spec.license.acceptEULA` for VM Operator v0.76.0+, no license Secret), and asks before replacing an ESA choice that cannot be verified.
- Run the integration environment on vmanomaly v1.34.1 DHI.

## [v0.7.2] - 2026-12-10

### Improvements

- Update `mark3labs/mcp-go` to v1.7.0. In stateless mode (`MCP_STATELESS=true`), `GET /mcp` opens a standalone notification stream again instead of answering `405`: Anonymous streams use independent keys, and stateless GETs ignore incoming session IDs so a shared gateway ID cannot cause one disconnect to stop another client's notifications. See [#49](https://github.com/VictoriaMetrics/mcp-vmanomaly/issues/49).
- Refresh embedded documentation and model guidance for vmanomaly v1.34.0: Holt-Winters and Isolation Forest are removed, with their replacements and a `--dryRun` check before upgrading, and STD guidance covers the new online OnlineSTL model (`period` lists, `seasonal_smoothing`).
- Run the integration environment on vmanomaly v1.34.0 DHI.

## [v0.7.1] - 2026-12-02

### Improvements

- Refresh embedded documentation for vmanomaly v1.33.2 from merged vmdocs, including Copilot authentication to token-protected MCP servers, current LLM model examples and v1.33.2 compatibility guidance.
- Documented connecting the vmanomaly UI Copilot to a token-protected server: vmanomaly v1.33.2 or later sends `MCP_AUTH_TOKEN` from `VMANOMALY_MCP_AUTH_TOKEN` or `VMANOMALY_MCP_AUTH_TOKEN_FILE`.

## [v0.7.0] - 2026-11-26

### Features

- Added `MCP_AUTH_TOKEN` and `MCP_AUTH_TOKEN_FILE` to require `Authorization: Bearer <token>` from MCP clients in `http` and `sse` modes. Health and metrics endpoints stay public.
- Added `MCP_PASSTHROUGH_HEADERS` to forward selected headers from each MCP request to vmanomaly in `http` and `sse` modes, for example for [vmauth header-based routing](https://docs.victoriametrics.com/victoriametrics/vmauth/#routing-by-header) between installations. Forwarded headers override `VMANOMALY_HEADERS` and `VMANOMALY_BEARER_TOKEN` on collision. Startup fails if the list includes headers the server sets itself, such as `Content-Type`, or `Authorization` while `MCP_AUTH_TOKEN` is set.
- Added `MCP_LOG_FORMAT=json` for structured logs, an HTTP access log for `http`/`sse` modes, and session-aware MCP request logging. `MCP_LOG_LEVEL=debug` additionally logs request and result payloads, raw errors and client names; at `info` the request and tool logs keep to IDs, method, tool name and error class, with client-chosen values truncated. Messages that mcp-go writes through the standard `log` package are now logged at `error` level instead of `info`.
- Added `MCP_INSTRUCTIONS_OVERRIDE` to replace the default MCP server instructions, which target VMUI Copilot.
- Added `MCP_STATELESS` to run the Streamable HTTP transport in stateless mode, so session IDs injected by MCP gateways are ignored instead of rejected. In this mode `GET /mcp` answers `405`, because standalone notification streams need sessions.
- Added `MCP_DISABLE_LOCALHOST_PROTECTION` to turn off the DNS-rebinding guard in `http` and `sse` modes when a same-host proxy forwards over loopback with the original `Host` header.

### Improvements

- Refresh embedded documentation for vmanomaly v1.33.1 and VMUI v1.12.1 from merged vmdocs, including certificate reload, reader recovery, timestamp alignment, deployment sizing and UI guidance.

- Updated `github.com/mark3labs/mcp-go` from v0.43.0 to v1.6.0, aligning with the VictoriaMetrics, VictoriaLogs and VictoriaTraces MCP servers. Tool input and output schemas keep their properties, constraints and descriptions; tools without arguments now advertise explicit empty `properties` and `required` fields.
- Updated the build toolchain to Go 1.27.4, aligning with the VictoriaMetrics, VictoriaLogs and VictoriaTraces MCP servers.
- Added annotation titles to all tools and marked `vmanomaly_validate_config` as read-only and non-destructive; it previously inherited the default destructive hint. Every tool that calls vmanomaly or a datasource now sets `openWorldHint: true`, as in the VictoriaMetrics, VictoriaLogs and VictoriaTraces MCP servers; only `vmanomaly_get_preset_guide`, `vmanomaly_search_docs` and `vmanomaly_read_doc_section`, which serve embedded content, stay closed-world. A test now requires every tool to set a title and explicit hints.
- Re-read `VMANOMALY_TLS_CA_CERT_FILE`, `VMANOMALY_TLS_CERT_FILE` and `VMANOMALY_TLS_KEY_FILE` at most once per second, so rotated CA and client certificates are used without a restart. An invalid or half-written rotation keeps the previous version and logs a warning.
- Renamed `VMANOMALY_TLS_CA_FILE` to `VMANOMALY_TLS_CA_CERT_FILE`, so it pairs with `VMANOMALY_TLS_CA_CERT` like the `*_CA_CERT` / `*_CA_CERT_FILE` settings of the VictoriaMetrics, VictoriaLogs and VictoriaTraces MCP servers. The old name still works and logs a deprecation warning; setting both names to different paths fails startup.

### Breaking changes

- With mcp-go v1, `http` and `sse` modes reject a request that arrives over a loopback connection with a non-localhost `Host` header (`403`). Set `MCP_DISABLE_LOCALHOST_PROTECTION=true` for same-host proxies that keep the original `Host` header.

## [v0.6.1] - 2026-11-20

### Security

- Build with Go 1.26.11 to address [GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859) in the HTTP standard library.

### Improvements

- Prepare the integration environment for vmanomaly v1.33.0 DHI with explicit ESA acceptance.
- Add schema-gated holiday-output guidance for service configurations, including Prophet calendar compatibility and Temporal Envelope v1/v2. Clarify that vmanomaly 1.33 deprecates Holt-Winters and Isolation Forest, with Temporal Envelope as the migration target; Prophet remains supported.

- Refresh embedded documentation for [vmanomaly v1.33.0](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1330) and UI v1.12.0, including holiday output, licensing, compatibility, deployment sizing and guided tours. The snapshot records the upstream vmdocs revision; the model-selection guide remains link-only.

## [v0.6.0] - 2026-11-04

### Features

- Added bounded metric and label discovery and schema-validated preset configuration/alert artifacts for [dynamic presets](https://docs.victoriametrics.com/anomaly-detection/presets/#dynamic-presets). Requires vmanomaly v1.32.0+.
- Added optional Compose, Helm and VM Operator deployment options to preset artifact generation, preserving complete backend-generated files and draft requirements. Requires vmanomaly v1.32.0+.
- Added a versioned preset workflow guide, available through a read-only tool and an optional MCP resource, with guidance for discovery, sizing, missing destinations and artifact generation.
- Added optional `required_inputs` forwarding for draft preset artifacts.
- Added optional deployment-schedule replay to [shared autotune requests](https://docs.victoriametrics.com/anomaly-detection/components/server/#time-series-analysis-and-autotune-api), with explicit evaluation windows and preserved fold-based defaults.
- Added optional `wait_seconds` (0–10) for autotune status retrieval; waits are cancellable and return the latest status without recreating tasks. Immediate retrieval remains the default.
- Added `VMANOMALY_TLS_CA_FILE`, `VMANOMALY_TLS_CA_CERT`, `VMANOMALY_TLS_CERT_FILE`, `VMANOMALY_TLS_KEY_FILE` and `VMANOMALY_TLS_INSECURE_SKIP_VERIFY` to verify vmanomaly against a private CA and to present a client certificate when vmanomaly requires mutual TLS. Skip-verify disables server certificate verification, is for development/testing only and cannot be combined with a custom CA.

### Improvements

- Refreshed embedded documentation for [vmanomaly v1.32.0](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1320) and UI v1.11.0, including dynamic presets, TLS/mTLS, Temporal Envelope v2 and state compatibility. The snapshot records its upstream revision; the model-selection guide remains link-only.
- Updated the integration environment to vmanomaly v1.32.0.

### Security

- Updated the Go build toolchain to 1.26.10 to address [GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809) in certificate verification.

## [v0.5.1] - 2026-10-15

### Improvements

- Refreshed embedded documentation for vmanomaly v1.31.1, including the periodic peer-model fix, current image examples, and state compatibility guidance.

### Security

- Updated `golang.org/x/text` to v0.41.0 for [GO-2026-6629 / CVE-2026-56851](https://pkg.go.dev/vuln/GO-2026-6629). The affected package is not imported by this server.

## [v0.5.0] - 2026-10-09

### Features

- Added deployment-resource, inference-capacity and profile-discovery tools for [vmanomaly v1.31.0+](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1310).
- Added rough sizing estimates for fixed, equal-size peer groups, including larger populations, with clear estimate limitations and distinct pool and peer-series counts.
- Preserved workload and sharding constraints, distinguished online bootstrap from periodic refits, and returned recoverable sizing errors with concise operational results.

### Improvements

- Refreshed embedded documentation for [vmanomaly v1.31.0](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1310) and UI v1.10.0, including peer-group models, deployment sizing, and supervised and unsupervised tuning.
- Updated the integration environment to vmanomaly v1.31.0.

### Security

- Updated the Go build toolchain to 1.26.9 to address standard-library vulnerabilities reported by `govulncheck`.

## [v0.4.2] - 2026-09-24

### Improvements

- Refreshed embedded documentation for [vmanomaly v1.30.7](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1307), including UI v1.9.2, incident investigation links, model choices and self-monitoring.
- Updated recommendation guidance for persisted incident results and presentation-only UI model choices.
- Updated the integration environment to vmanomaly v1.30.7 and the build toolchain to Go 1.26.8.

### Security

- Updated `golang.org/x/text` and `golang.org/x/sys` to fix [GO-2026-5970](https://pkg.go.dev/vuln/GO-2026-5970) and [GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024).

## [v0.4.1] - 2026-09-17

### Improvements

- Refreshed embedded documentation for [vmanomaly v1.30.6](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1306), including UI v1.9.1, experimental hardened images, scheduler timezone behavior, and migration guidance.
- Updated the integration environment to vmanomaly v1.30.6.

## [v0.4.0] - 2026-09-10

### Features

- Shared autotune accepts named queries with aliases and individual business policies. Tune aligned multivariate groups in one study with `frozen_params.groupby`, returning one shared model configuration; legacy single-expression requests remain supported.
- Added `vmanomaly_read_doc_section` to retrieve documentation beyond search excerpts.

### Improvements

- Updated Copilot guidance for complete named-query suggestions, policy inheritance, stale-state checks, joint multivariate tuning, and online-model scheduling.
- Reduced repeated prompt content while retaining anomaly-type and model-selection decision rules. Compact tool results and focused documentation excerpts reduce context use; the default search limit is now 5 instead of 30, with explicit limits up to 100 supported.
- At identical requested top-k=30, measured serialized search responses were 40–69% smaller across four benchmark searches, preserving ranking and returned counts. These are payload measurements, not token or billing guarantees; exact sizes depend on documentation content.
- Refreshed embedded documentation for [vmanomaly v1.30.5](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1305), including VMUI v1.9.0, experimental multivariate investigation, named-query workflows, Copilot usage monitoring, and migration guidance.
- Updated the integration environment to vmanomaly v1.30.5 and pinned the vulnerability scanner to a version compatible with the repository's Go toolchain.

### Compatibility

- Named-query shared autotune and the corresponding UI suggestion workflow require vmanomaly v1.30.5 or newer. Older servers retain their existing capabilities; clients should inspect available tool schemas.
- Search results can contain excerpts. Follow continuation metadata with `vmanomaly_read_doc_section` when more context is needed, and specify `limit` explicitly when more than five results are required.

## [v0.3.4] - 2026-08-28

### Improvements

- Refreshed embedded documentation for [`vmanomaly` v1.30.4](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1304), including idle-shard hot-reload behavior and directional Temporal Envelope migration guidance.
- Updated the integration environment to use vmanomaly v1.30.4.

### Compatibility

- Existing MCP tools remain compatible with vmanomaly v1.28.3 and newer; this release has no breaking MCP tool changes.

## [v0.3.3] - 2026-08-27

### Improvements

- Refreshed embedded documentation for [`vmanomaly` v1.30.3](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1303).
- Added model recommendation guidance for bounded writer batches, metric-prefix caching, opt-in rendezvous sharding, and multivariate per-channel diagnostics.
- Aligned the internal anomaly-detection task client with vmanomaly v1.30.3 by requiring `datasource_url`; exposed MCP tool schemas remain unchanged.

### Security

- Updated the Go toolchain and release builder from 1.25.12 to 1.25.13 to include standard-library vulnerability fixes.

### Compatibility

- Existing MCP tools remain compatible with vmanomaly v1.28.3 and newer; this release has no breaking MCP tool changes.

## [v0.3.2] - 2026-08-13

### Improvements

- Refreshed embedded documentation for [`vmanomaly` v1.30.2](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1302).
- Updated configuration guidance for query-level business policies and bounded `reader.workers` concurrency.

### Compatibility

- Existing MCP tools remain compatible with `vmanomaly` v1.28.3 and newer; this release has no breaking MCP tool changes.

## [v0.3.1] - 2026-08-06

### Highlights

- Hardened MCP tool discovery, execution, logging, secret loading, containers, and release
  artifacts for safer production deployments.
- Refreshed the embedded documentation for
  [`vmanomaly` v1.30.1](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1301)
  and aligned recommendations with its online-first model guidance.
- Improved startup and failure behavior with version reporting, accurate exit codes, and
  consistent resource capability advertisement.

### Security

- Added a positive tool allowlist and enforced both allow- and denylists during tool
  discovery and execution, preventing a client from directly invoking a hidden tool.
- Added file-based bearer-token loading for container and orchestrator secret mounts.
- Removed tool arguments, results, raw errors, client metadata, and resource URIs from logs
  and metric labels where they could expose sensitive data or create unbounded cardinality.
- Required GitHub-verified cryptographically signed release tags and published GitHub
  build-provenance attestations for release archives.

### Improvements

- Refreshed the embedded documentation for
  [`vmanomaly` v1.30.1](https://docs.victoriametrics.com/anomaly-detection/changelog/#v1301).
- Updated model-selection guidance to prefer online models and present Temporal Envelope as the
  migration target for supported offline models planned for future deprecation.
- Deferred documentation indexing until the first search and excluded non-served documentation
  images from binaries.
- Stripped release and container binaries, removed local build paths, and ran source-built
  containers as an unprivileged user.
- Added `--version` and non-zero exit codes for invalid configuration and runtime failures.
- Fixed resource capability advertisement when resources are disabled; documentation search
  remains available independently.

### Compatibility

- Existing MCP tools remain compatible with `vmanomaly` v1.28.3 and newer.
- Time-series characteristics and shared autotune require `vmanomaly` v1.30.0 or newer.
- This release contains no breaking MCP tool changes.

## [v0.3.0] - 2026-07-24

### Highlights

- Added aggregate time-series characteristics for inspecting real queries and making
  data-driven model recommendations.
- Added asynchronous shared autotune tools to create, inspect, and cancel tuning tasks for
  one validated configuration across a bounded sample of time series.
- Improved the guided workflow to reuse a user-provided query, request one when missing,
  prefer efficient online models, and validate the final configuration before applying it.

### Improvements

- Aligned model guidance and embedded documentation with `vmanomaly` v1.30, including
  Temporal Envelope, causal online validation, frozen autotune parameters, and the latest
  query-server contracts.
- Added support for documented multivariate models in shared autotune outside VMUI while
  keeping them intentionally hidden from UI discovery and schema flows.
- Improved query sampling, task response handling, validation bounds, compatibility
  reporting, and integration coverage.

### Compatibility

- Existing MCP tools remain compatible with `vmanomaly` v1.28.3 and newer.
- Time-series characteristics and shared autotune require `vmanomaly` v1.30.0 or newer.
- This release contains no breaking MCP tool changes.

[Unreleased]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.7.3...HEAD
[v0.7.3]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.7.2...v0.7.3
[v0.7.2]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.7.1...v0.7.2
[v0.7.1]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.7.0...v0.7.1
[v0.7.0]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.6.1...v0.7.0
[v0.6.1]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.6.0...v0.6.1
[v0.6.0]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.5.1...v0.6.0
[v0.5.1]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.5.0...v0.5.1
[v0.5.0]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.4.2...v0.5.0
[v0.4.2]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.4.1...v0.4.2
[v0.4.1]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.4.0...v0.4.1
[v0.3.4]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.3.3...v0.3.4
[v0.3.3]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.3.2...v0.3.3
[v0.3.2]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.3.1...v0.3.2
[v0.3.1]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.3.0...v0.3.1
[v0.3.0]: https://github.com/VictoriaMetrics/mcp-vmanomaly/compare/v0.2.7...v0.3.0
