# Changelog

## Unreleased

### Builds

| Build | Availability | Requirements and installation |
| --- | --- | --- |
| Go | Recommended, available from source | [Build with Go 1.22+](README.md#install). Includes the pod dashboard and four shortcuts. Live queries require `kubectl`. The demo works offline. |
| Bash | Lightweight alternative | Bash and a configured `kubectl`. Run `bash install.sh` or [install a single command](README.md#lightweight-bash-scripts). |
| Python | Under consideration | No package published. |

### Added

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

Existing Bash installations need no changes. To try Go alongside Bash, run `go build -o bin/kubem8 .` and use `./bin/kubem8`, or install Go into a separate directory with `--bin-dir`. The installer refuses to replace another build's shortcuts.

The commands remain `klog`, `kdescribe`, `kdel`, and `kscale`. The default namespace is still `default`. Existing standalone copies work independently. Back up and move older copies before installing into the same directory. Scripts that relied on regex searches or passed unsupported flags need updating.
