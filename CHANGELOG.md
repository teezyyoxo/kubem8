# Changelog

## [v0.2.0](https://github.com/teezyyoxo/kubem8/releases/tag/v0.2.0) — 2026-12-31

### Builds

| Build | Availability | Changes |
| --- | --- | --- |
| Go | [Linux, macOS and Windows](https://github.com/teezyyoxo/kubem8/releases/tag/v0.2.0) on x64 and ARM64 | Updated dashboard. Existing subcommands and shortcut names still work. |
| Bash | [Standalone scripts](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-bash.tar.gz) | Unchanged. No upgrade needed for existing Bash installations. |
| Python | Under consideration | No package published. |

### Go dashboard

- **Namespace discovery** — Press **N** to fetch namespaces from the pinned cluster, including empty namespaces. Cycle with the arrow keys or type a name. If listing is unavailable, manual entry and known names still work.
- **Shared refresh rate** — Logs and pods update together every five seconds by default. Choose `--interval N` or use `-` and `+` while the dashboard is running.
- **Layout** — Added a framed header, placement counts, an issue breakdown and blank lines separating the summary, logs, pods and controls. Short terminals retain a compact view.

See the [updated screenshots and keyboard controls](https://github.com/teezyyoxo/kubem8/blob/v0.2.0/README.md#pod-dashboard). Both builds still support Zsh completion.

## [v0.1.0](https://github.com/teezyyoxo/kubem8/releases/tag/v0.1.0) — 2026-12-31

### Builds

| Build | Availability | Requirements and installation |
| --- | --- | --- |
| Go | [Prebuilt for Linux, macOS and Windows](README.md#download-the-go-binary) on x64 and ARM64 | Native CLI, optional shortcuts and the interactive dashboard. Only live queries require `kubectl`. Go 1.22+ is needed only to build from source. |
| Bash | [Standalone script archive](README.md#lightweight-bash-scripts) | Bash and a configured `kubectl`. Install all four shortcuts or copy one. The dashboard and unified CLI are Go-only. |
| Python | Under consideration | No package published. |

### Added

- **Release downloads** — Six native Go packages, a Bash archive with Zsh completion, and a [SHA-256 checksum file](https://github.com/teezyyoxo/kubem8/releases/download/v0.1.0/SHA256SUMS). The release workflow builds and checks the archives after the platform tests pass.
- **Namespace picker** — Press **N** in the dashboard to type a namespace or cycle through known names. Enter `*` for all namespaces. Switching keeps the dashboard filters and leaves your kubeconfig untouched.
- **Live log pane** — Select a pod with the arrow keys or a click to follow its logs above the table. Press **C** to change containers, **Space** to pause the display, or **L** to toggle logs. Start with `--no-logs` for a table-only view. The demo streams simulated logs, and text snapshots stay log-free.
- **Go dashboard** — `kubem8 dashboard` (also `kubem8 dash`) monitors pod readiness, restarts, and node assignments. Filter by name or namespace, press **U** to isolate problems, or add `--core` for node and system pod counts. A failed refresh marks the last successful snapshot as stale.
- **Offline demo** — Run `kubem8 dashboard --demo --core -A` without a cluster, or see the [full and filtered screenshots](README.md#pod-dashboard). Use `--once` to capture a text snapshot. The lightweight Bash build keeps its four standalone commands.
- Go provides `kubem8 logs`, `kubem8 describe`, `kubem8 delete`, and `kubem8 scale` in a single executable. It also recognizes `klog`, `kdescribe`, `kdel`, and `kscale` as executable names or subcommands.
- [Zsh completion](README.md#zsh-completion) supports both builds. Commands, flags, resource types, and common tail sizes complete offline. Set `KUBEM8_COMPLETE_LIVE=1` to suggest namespaces, resource names, and containers from the current context.
- `bash install.sh --go FILE` installs a compiled binary and links the four shortcuts on Linux and macOS. The original `bash install.sh` still installs the Bash scripts.
- Both builds run the same mock-cluster scenarios. CI also checks Go unit tests, Zsh completion, and Windows command names.
- All four commands support `--help`, `--exact`, `--no-color`, and a resource type filter with `-t` or `--type`.
- `klog` supports following logs, selecting a container, reading the previous instance, customizing the tail length, and preserving the original output with `--raw`.
- `klog` and `kdescribe` can search across namespaces with `-A`.
- `kdel` and `kscale` show the context and target before confirmation. Use `--dry-run` to preview a command without sending a delete or scale request.
- Added an installer with uninstall support, standalone script generation, Bash tests, offline JSONPath checks, and GitHub Actions CI.

### Changed

- Resource lookups use structured output from `kubectl`. Scaling reads the desired replica count from the list response and checks it again when applying the change.
- Scaling to zero requires a second confirmation. Delete and scale requests use the context selected during lookup.
- Go formats logs with its standard JSON decoder. The Bash formatter runs without launching separate programs for each JSON field. Both send menus and log headers to standard error so redirected logs stay clean.

### Fixed

- Searches match literal substrings of resource names. Status text, replica counts, and regular expression characters no longer broaden a search.
- Empty lists no longer produce blank choices in `kdescribe`. Invalid selections, missing flag values, and failed lookups stop the operation.
- Unrecognized log records retain their original text. A failed `kubectl logs` command now returns a failing exit status.

### Upgrading

Existing Bash installations need no changes. To try Go alongside Bash, run the extracted `kubem8` binary directly or install it into a separate directory with `--bin-dir`. The installer refuses to replace another build's shortcuts.

The commands remain `klog`, `kdescribe`, `kdel`, and `kscale`. The default namespace is still `default`. Existing standalone copies work independently. Back up and move older copies before installing into the same directory. Scripts that relied on regex searches or passed unsupported flags need updating.
