# Changelog

## Unreleased

### Builds

| Build | Availability | Requirements and installation |
| --- | --- | --- |
| Bash | Available from this checkout | Bash and a configured `kubectl`. Run `bash install.sh` or [install a single command](README.md#install). |
| Go | Proposed | No binary published. |
| Python | Under consideration | No package published. |

### Added

- All four commands support `--help`, `--exact`, `--no-color`, and a resource type filter with `-t` or `--type`.
- `klog` supports following logs, selecting a container, reading the previous instance, customizing the tail length, and preserving the original output with `--raw`.
- `klog` and `kdescribe` can search across namespaces with `-A`.
- `kdel` and `kscale` show the context and target before confirmation. Use `--dry-run` to preview a command without sending a delete or scale request.
- Added an installer with uninstall support, standalone script generation, Bash tests, offline JSONPath checks, and GitHub Actions CI.

### Changed

- Resource lookups use structured output from `kubectl`. Scaling reads the desired replica count from the list response and checks it again when applying the change.
- Scaling to zero requires a second confirmation. Delete and scale requests use the context selected during lookup.
- Log formatting runs in Bash without launching separate programs for each JSON field. Menus and log headers go to standard error so redirected logs stay clean.

### Fixed

- Searches match literal substrings of resource names. Status text, replica counts, and regular expression characters no longer broaden a search.
- Empty lists no longer produce blank choices in `kdescribe`. Invalid selections, missing flag values, and failed lookups stop the operation.
- Unrecognized log records retain their original text. A failed `kubectl logs` command now returns a failing exit status.

### Upgrading

The commands remain `klog`, `kdescribe`, `kdel`, and `kscale`. The default namespace is still `default`. Existing standalone copies work independently. Back up and move older copies before installing into the same directory. Scripts that relied on regex searches or passed unsupported flags need updating.
