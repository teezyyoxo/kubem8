# kubem8

Kubernetes shortcuts for the part where you know the pod is called *something* like `checkout` and refuse to type `checkout-7d86b8c44c-v9rxs`.

```bash
kubem8 logs checkout -n dev --tail 50
kubem8 describe checkout -n dev
kubem8 scale get checkout -n dev
kubem8 delete checkout -n dev --dry-run
kubem8 dashboard -n dev
```

Type the part you remember. If one name matches, kubem8 uses it. If several match, pick a number. Deletes and replica changes still need confirmation.

**Already using kubem8?** Keep your shortcuts. The Go build understands all four names, and each Bash script still works on its own.

| I want to… | Go CLI | Shortcut on either build | Default search |
| --- | --- | --- | --- |
| [Read or follow logs](#read-the-logs) | `kubem8 logs` | `klog` | Pods |
| [Find out why a workload is unhappy](#inspect-a-workload) | `kubem8 describe` | `kdescribe` | Pods and Deployments |
| [See or change the replica count](#check-and-change-replicas) | `kubem8 scale` | `kscale` | Deployments and StatefulSets |
| [Delete one resource](#delete-one-resource) | `kubem8 delete` | `kdel` | Pods |
| [Watch pods and follow live logs](#pod-dashboard) | `kubem8 dashboard` | `kubem8 dash` (Go only) | Pods |

[Compare builds](#cli-builds) · [Install](#install) · [Enable Zsh completion](#zsh-completion) · [Changelog](CHANGELOG.md)

## CLI builds

Both builds use the `kubectl` on your `PATH` and your existing kubeconfig for live queries. Neither requires `jq`.

| Feature | [Go binary](#download-the-go-binary) | [Bash scripts](#lightweight-bash-scripts) |
| --- | --- | --- |
| Best for | One native command and an interactive dashboard | Installing just the shortcuts you use |
| Commands | `kubem8 logs`, `describe`, `delete`, `scale`, `dashboard` and optional shortcuts | `klog`, `kdescribe`, `kdel` and `kscale` |
| Live logs | Follow a stream or switch pods in the dashboard | Follow a stream with `klog -f` |
| Zsh completion | Embedded in the executable | Included as `completions/_kubem8` |
| Requirements | Linux, macOS or Windows. The prebuilt binary runs without Go or Bash. | Bash. Each script works independently. |

**Choose Go** for the dashboard or native Windows support. **Choose Bash** if you want a single script you can read and copy. Both support literal name matching, container selection, log following, confirmations and dry runs. The examples below use the shortcuts. With just the Go binary, replace `klog` with `kubem8 logs` or `kubem8 klog`. The same pattern works for the other three commands.

A Python version is under consideration. This release ships Go and Bash.

## Install

### Download the Go binary

Pick a [v0.2.0 release](https://github.com/teezyyoxo/kubem8/releases/tag/v0.2.0) archive for your OS and CPU. On Linux or macOS, run `uname -m`. Choose x64 for `x86_64` and ARM64 for `aarch64` or `arm64`. On Windows, check **Settings → System → About → System type**.

| Platform | x64 (Intel or AMD) | ARM64 |
| --- | --- | --- |
| Linux | [linux-amd64.tar.gz](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-linux-amd64.tar.gz) | [linux-arm64.tar.gz](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-linux-arm64.tar.gz) |
| macOS | [macos-amd64.tar.gz](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-macos-amd64.tar.gz) | [macos-arm64.tar.gz (Apple silicon)](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-macos-arm64.tar.gz) |
| Windows | [windows-amd64.zip](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-windows-amd64.zip) | [windows-arm64.zip](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-windows-arm64.zip) |

Prefer shell scripts? Download the [Bash archive](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-bash.tar.gz) and follow the [Bash instructions](#lightweight-bash-scripts).

<details>
<summary>Check the download before extracting it</summary>

Compare the SHA-256 hash of your archive with the matching filename in [SHA256SUMS](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/SHA256SUMS). Substitute the file you downloaded.

```bash
sha256sum kubem8-v0.2.0-linux-amd64.tar.gz       # Linux
shasum -a 256 kubem8-v0.2.0-macos-arm64.tar.gz   # macOS
```

```powershell
Get-FileHash .\kubem8-v0.2.0-windows-amd64.zip -Algorithm SHA256
```

</details>

**Linux and macOS** — From your downloads directory, replace the example package name with yours. Run the demo before installing anything.

```bash
package=kubem8-v0.2.0-linux-amd64
tar -xzf "$package.tar.gz"
cd "$package"
./kubem8 dashboard --demo --core -A
```

Press **Q** to quit. Run `bash install.sh --go ./kubem8` to install the binary and all four shortcuts in `~/.local/bin`. Add that directory to your `PATH` if needed. To keep existing Bash shortcuts, copy only `kubem8` to a directory on your `PATH`.

**Windows** — From your downloads directory in PowerShell, use `arm64` in place of `amd64` for Windows on Arm.

```powershell
$package = 'kubem8-v0.2.0-windows-amd64'
Expand-Archive -LiteralPath "$package.zip" -DestinationPath .
Set-Location -LiteralPath $package
.\kubem8.exe dashboard --demo --core -A
```

For regular use, put `kubem8.exe` in a directory on your `PATH`. The Windows and macOS binaries ship without publisher certificates.

### Build Go from source

If you prefer to compile the binary, install Go 1.22+ and start in a checkout of the repository.

```bash
git clone https://github.com/teezyyoxo/kubem8.git
cd kubem8
```

#### Go on Linux and macOS

```bash
go build -trimpath -o bin/kubem8 .
bash install.sh --go ./bin/kubem8
export PATH="$HOME/.local/bin:$PATH"
kubem8 --help
klog --help
```

This installs `kubem8` and four relative symlinks in `~/.local/bin`. The executable checks the name you invoked to choose the command. You can also run `./bin/kubem8` directly.

**Want to keep your Bash shortcuts?** Install just the Go executable alongside them with `install -m 755 bin/kubem8 "$HOME/.local/bin/kubem8"` if the directory exists and that filename is free. Or use `bash install.sh --go ./bin/kubem8 --bin-dir "$HOME/.local/kubem8-go"` and put that directory first on `PATH` when you want Go to handle the shortcuts.

To uninstall the Go build and links, run `bash install.sh --go ./bin/kubem8 --uninstall` with the same binary and destination. Uninstall before rebuilding so the installer can verify the installed copy. It refuses to overwrite conflicting commands.

#### Go on Windows

Build from PowerShell. The following commands put the executable and its shortcuts in the checkout's `bin` directory for the current session.

```powershell
go build -trimpath -o bin/kubem8.exe .
foreach ($name in 'klog', 'kdescribe', 'kdel', 'kscale') {
    Copy-Item -LiteralPath bin/kubem8.exe -Destination "bin/$name.exe"
}
$env:Path = "$PWD\bin;$env:Path"
kubem8 --help
klog --help
```

You can skip the copies if you only use `kubem8 logs`, `kubem8 describe`, `kubem8 delete`, and `kubem8 scale`. Refresh the copies after rebuilding.

### Lightweight Bash scripts

Download [kubem8-v0.2.0-bash.tar.gz](https://github.com/teezyyoxo/kubem8/releases/download/v0.2.0/kubem8-v0.2.0-bash.tar.gz). If you're already in a repository checkout, skip the first two commands.

```bash
tar -xzf kubem8-v0.2.0-bash.tar.gz
cd kubem8-v0.2.0-bash
bash install.sh
export PATH="$HOME/.local/bin:$PATH"   # if it's not already there
klog --help
```

The installer puts all four commands in `~/.local/bin`. If you needed the `export` line, add it to your shell's startup file to keep it across sessions. The installer leaves your shell configuration alone.

<details>
<summary>Install one command, use a custom directory, or uninstall</summary>

Each of the four Bash commands works on its own. For just `klog`, run the following from the extracted folder or checkout.

```bash
mkdir -p "$HOME/.local/bin"
install -m 755 klog "$HOME/.local/bin/klog"
```

For all four commands in a custom location, pass the same directory for installation and removal.

```bash
bash install.sh --bin-dir "$HOME/bin"
bash install.sh --bin-dir "$HOME/bin" --uninstall
```

For the default location, use `bash install.sh --uninstall`. The installer checks all four paths before making changes. If an existing copy differs, back it up and move it aside first. For an upgrade, uninstall from your original checkout before updating it, then install again.

</details>

## Zsh completion

The same completion file supports `kubem8` and all four shortcuts. It works with the standalone Bash scripts, too.

```zsh
mkdir -p "$HOME/.zsh/completions"
kubem8 completion zsh > "$HOME/.zsh/completions/_kubem8"
```

For Bash-only installs, replace the second command with `cp completions/_kubem8 "$HOME/.zsh/completions/"` from the extracted folder or checkout. Add these lines to `~/.zshrc` and start a new shell.

```zsh
fpath=("$HOME/.zsh/completions" $fpath)
autoload -Uz compinit
compinit
```

If your Zsh framework already runs `compinit`, put the `fpath` line before the framework loads and skip the other two lines.

| Type this, then press Tab | Suggestions |
| --- | --- |
| `kubem8 lo` | `logs` |
| `klog --pr` | `--previous` |
| `kubem8 scale -t ` | `deployment` or `statefulset` |
| `klog --tail ` | Common line counts, including `-1` |

**Completion is offline by default.** To also suggest names from your current context, set `export KUBEM8_COMPLETE_LIVE=1` in Zsh. This allows read-only `kubectl get` requests with a two-second request timeout. Try `kdescribe -n ` for namespaces, `klog -n dev check` for pods, or `klog -n dev FULL_POD_NAME -c ` for containers. Container completion needs a full resource name and a single namespace. Use `unset KUBEM8_COMPLETE_LIVE` to go offline again.

## Pod dashboard

Want to see why one replica keeps restarting? The **Go build** puts live logs above a selectable pod table. Click a row or press **↑** or **↓** to follow a different pod. Try it offline with simulated pods and logs. You don't need `kubectl` or a cluster for the demo.

```bash
kubem8 dashboard --demo --core -A
```

The demo starts on a catalog pod. Press **C** to switch from application logs to its proxy, then **Space** to pause the display. Press **Space** again to jump to the latest output.

The header shows the last poll time, context and namespace. **PLACEMENT** counts assigned and unscheduled pods and the nodes hosting them. **ISSUES** groups pods needing attention by state. The summary uses the pods matching your search, even with the problems filter on. Smaller terminals show a compact summary.

[![Live catalog logs above the selected pod in a demo with 28 pods across dev and staging](docs/assets/dashboard.png)](docs/assets/dashboard.png)

Press **U** to isolate the two problem pods. Select the checkout pod with six restarts and look for the database timeout above it. Move down to inventory to see why it has no logs yet. The totals still cover all 28 pods. Press **U** again to bring back the full list.

[![Simulated checkout database timeouts above a pod in CrashLoopBackOff and a pending inventory pod](docs/assets/dashboard-problems.png)](docs/assets/dashboard-problems.png)

### Switch namespaces without restarting

Press **N**, type `staging`, then press **Enter**. In the demo the total drops from 28 pods to 12, and the problems filter stays on. Press **N** again and use **↑** or **↓** to cycle through namespaces. Enter `*` for all namespaces or press **Esc** to cancel. **Ctrl+U** clears the input.

[![Namespace picker with staging entered alongside dev and the empty testing namespace](docs/assets/dashboard-namespace.png)](docs/assets/dashboard-namespace.png)

Each time you press **N** on a live cluster, kubem8 requests the namespace list from the pinned context, including namespaces with no matching pods. Try `testing` in the offline demo to see an empty namespace. You can type while the list loads. If the request times out or your account can't list namespaces, the picker keeps known names and manual entry available.

Switching stops the previous log stream, refreshes the pod table and keeps your filters. It never edits kubeconfig. Choosing `*` requires permission to list pods across namespaces.

### Monitor a live cluster

```bash
kubem8 dashboard checkout -n dev --interval 2   # Refresh pods and logs every two seconds.
kubem8 dash -A --problems --pages               # Triage across namespaces.
kubem8 dash -n dev --no-logs                    # Start with just the pod table.
kubem8 dash -n dev --once > pods.txt            # Capture a snapshot for handoff.
```

The dashboard requests the last 100 lines from the selected pod's first application container and follows new output with `kubectl logs --follow`. Switching pods or containers stops the previous stream. The pod table still works if you lack permission to read `pods/log`. Use `--no-logs` to skip log requests at startup.

**Shared refresh rate** — The dashboard collects logs continuously and displays the latest lines with each pod refresh. The default is five seconds. Set `--interval N` at startup or press `-` or `+` to adjust it by one second (1–86,400 seconds). Switching pods shows the initial log tail immediately. Press **R** to refresh both panes now.

| Key | Action |
| --- | --- |
| `Q` or Ctrl+C | Quit without changing the cluster |
| ↑ / ↓, `K` / `J`, or mouse wheel | Select the previous or next pod, or move a page in page mode |
| Click a pod | Follow that pod's logs |
| `N` | Type a namespace or use ↑ / ↓ to cycle. Enter applies, Esc cancels, and `*` selects all namespaces |
| `C` | Cycle through application and init containers |
| Space | Pause the log display or catch up to the live stream |
| `L` | Hide and stop logs, or show and reconnect them |
| `R` | Refresh pods and logs, retrying a failed or ended stream |
| `-` / `+` | Decrease or increase the shared refresh interval by one second |
| `U` | Toggle between all matches and pods needing attention |
| `P` | Switch between continuous scrolling and pages |
| `[` / `]` or Page Up / Page Down | Move one screen |
| Home / End | Jump to the first or last screen |

The dashboard pins the current context at startup and lists pods in `default` unless you pass `-n` or `-A`. A failed refresh leaves the last good snapshot visible with a `STALE` warning. Terminals under 15 rows tall show just the table. Redirecting output, `--plain`, or `--once` produces one text snapshot without requesting logs.

The `READY` column counts ready application containers. The summary also checks the pod's Ready condition and counts completed jobs separately. Restart totals include init containers. Add `--core` to check nodes and `kube-system` pods. If your permissions don't cover those extra reads, the main pod list still works.

Prefer a shorter command? Add `alias kd='kubem8 dashboard'` or `alias kubedash='kubem8 dashboard'` to your shell profile if the name is free. The installer leaves existing aliases alone.

## Your first lookup

Check your context, then try a read-only command. Replace `dev` and `checkout` with a namespace and part of a name from your cluster.

```bash
kubectl config current-context
klog -n dev checkout --tail 20
```

Here's an example session. The second pod has restarted six times, which makes it a good place to start looking.

```text
Multiple matches found:
  #  NAMESPACE        RESOURCE                             DETAILS
  1  dev              pod/checkout-7d86b8c44c-qb7mj        2/2 ready  Running  restarts=0
  2  dev              pod/checkout-7d86b8c44c-v9rxs        1/2 ready  CrashLoopBackOff  restarts=6
Select a number: 2
Showing logs for pod/checkout-7d86b8c44c-v9rxs in dev
[2026-06-03T09:42:11Z] [ERROR] - Cannot connect to inventory:8080
```

### How matching works

- **Names only.** Searches are literal and case-sensitive. `api.v2` matches a literal dot. `Running` won't match the status column.
- **Namespace.** The default is always `default`, even if your current context specifies another namespace. Use `-n dev` or `--namespace dev` to change it.
- **Resource type.** Use `-t` or `--type` to narrow the lookup. Short names like `po`, `deploy`, and `sts` work too.
- **Exact names.** `--exact` uses a `metadata.name` field selector. A Pod and Deployment can share a name, so add `-t` if you know the kind.
- **Prompts.** Omit the search term to be asked for it. A blank search stops the command. Options can go before or after the name.

## Read the logs

A container that just crashed may have nothing useful in its **current** logs. Ask for the previous instance, then follow the next attempt.

```bash
klog checkout -n dev -c app --previous
klog checkout -n dev -c app --tail 50 -f
```

`-c` selects a container. `-p` is short for `--previous`. `-f` follows the stream until you press Ctrl+C. The default tail is 1,000 lines. Use `--tail -1` for all available lines.

```bash
# Let kubectl choose a pod belonging to this Deployment.
klog -t deployment checkout --exact -n dev

# Keep every field for later analysis. The selection menu goes to stderr.
klog checkout -n dev -c app --raw --tail 200 > checkout.log
```

The formatter recognizes flat JSON with string fields named `time`, `level`, and `msg` in any order. For example, this line

```json
{"time":"2026-06-03T09:42:11Z", "level":"WARN", "msg":"Retrying inventory", "attempt":2}
```

becomes

```text
[2026-06-03T09:42:11Z] [WARN] - Retrying inventory
```

Use `--raw` to retain extra fields such as `attempt`. Plain text, stack traces, nested JSON, and records the formatter can't recognize pass through as text. Go uses its standard JSON decoder. Bash recognizes a smaller set of JSON escapes. Use `--raw` for byte-for-byte log capture on either build.

## Inspect a workload

```bash
# Show events, container state and probe failures for a specific pod.
kdescribe -n dev -t pod v9rxs

# Inspect the Deployment itself, including rollout conditions.
kdescribe checkout -n dev --type deployment --exact

# Forgot the namespace? Search across all of them.
kdescribe -A -t statefulset redis

# Other resource types work too.
kdescribe -n dev -t service checkout
```

`kdescribe` passes the selected resource to `kubectl describe`. Both `kdescribe` and `klog` support `-A` / `--all-namespaces`. They use the namespace of the row you select. You can't combine `-A` with `-n`.

## Check and change replicas

```bash
kscale get checkout -n dev
# Deployment checkout in namespace 'dev' has 3 replicas configured.

kscale checkout 5 -t deploy -n dev --dry-run
```

```text
Context:    dev-cluster
Namespace:  dev
Resource:   deployment/checkout
Details:    2/3 ready  updated=3  available=2
Replicas:   3 -> 5
Dry run. No changes sent.
kubectl scale deployment checkout -n dev --context=dev-cluster --current-replicas=3 --replicas=5
```

Here, Kubernetes is configured for three replicas and only two are ready. `kscale get` reports the configured count from `.spec.replicas`.

```bash
kscale checkout 5 -t deploy -n dev   # Review the target and confirm with y.
kscale -t sts redis -n dev          # Prompt for the desired count.
```

Scaling to zero asks twice. If the replica count changes while you're deciding, [`kubectl scale --current-replicas`](https://kubernetes.io/docs/reference/kubectl/generated/kubectl_scale/) rejects the stale request. Run `kscale get` again before retrying.

## Delete one resource

```bash
# Preview a single pod deletion.
kdel -n dev v9rxs --dry-run

# Repeat without --dry-run to get the confirmation prompt.
kdel -n dev v9rxs
```

```text
Context:    dev-cluster
Namespace:  dev
Resource:   pod/checkout-7d86b8c44c-v9rxs
Details:    1/2 ready  CrashLoopBackOff  restarts=6
Delete pod/checkout-7d86b8c44c-v9rxs? [y/N]: n
Aborted.
```

**Check the kind before pressing `y`.** A controller may replace a deleted pod. `kdel -t deployment checkout` targets the Deployment itself. For cluster-scoped resources, the preview shows `(cluster)` in place of a namespace.

For both `kdel` and `kscale`, `--dry-run` performs the lookup and prints the proposed command locally. It sends no delete or scale request and doesn't check write permissions. A real change uses the same context for lookup and execution. Press Enter to cancel at confirmation.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| No matches | Check `kubectl config current-context` and the namespace. Try `kdescribe -A -t pod NAME` if you have cluster-wide list access. |
| `Forbidden` while looking up a resource | Discovery needs list access. Limit the query with `-t` if you can only list one kind. Try `kubectl auth can-i list pods -n dev`. |
| Several containers in one pod | Pass `-c NAME` to `klog`. `kdescribe -t pod NAME` shows container names. |
| Output needs to go into a script | Use `--exact` and `-t` for one target. Use `--raw` for original logs. `--no-color` or `NO_COLOR=1` disables colors. |
| Need a flag reminder | All four commands support `-h` and `--help` without a cluster connection. |

Invalid arguments return exit code `2`. No matches, invalid selections, and failed lookups return a nonzero status. Declining a confirmation is a normal exit (`0`). Failures from the final `kubectl` command propagate to the caller.

## Working on kubem8

The Go entry point is [main.go](main.go), with command logic in [internal/cli/](internal/cli/). The binary embeds [completions/_kubem8](completions/_kubem8) at build time. Rebuild after editing the completion file.

Shared Bash lives in [lib/](lib/), with command-specific code in [commands/](commands/). Regenerate the standalone Bash scripts after editing their sources. Include the regenerated files in your change so downloading a single command keeps working.

```bash
bash scripts/build.sh
bash scripts/build.sh --check
go test ./...
go vet ./...
go build -trimpath -o bin/kubem8 .
bash tests/run.sh         # Bash commands
bash tests/run.sh --go ./bin/kubem8  # Same scenarios plus unified Go commands
zsh -f tests/completion.zsh
bash tests/jsonpath.sh    # Local kubectl client and a disposable offline fixture
shellcheck -x kdel kdescribe klog kscale install.sh scripts/*.sh tests/*.sh tests/mock.bash
```

The tests need no running cluster. [CI](.github/workflows/ci.yml) checks Bash syntax, generated files, ShellCheck, and command behavior. The offline test exercises [kubectl's JSONPath printer](https://kubernetes.io/docs/reference/kubectl/jsonpath/) with sample Pods, Deployments, and StatefulSets.

### Preparing a release

Update the [changelog](CHANGELOG.md), build comparison and download links. Use the [release notes template](.github/RELEASE_TEMPLATE.md) to create `docs/releases/vX.Y.Z.md`. On Linux, run `bash scripts/release.sh vX.Y.Z` with Go, GNU tar, zip, unzip and sha256sum installed to test packaging into a new `bin/releases/vX.Y.Z` directory.

Pushing a `vX.Y.Z` tag runs the platform checks, then builds the archives and publishes the GitHub release with the matching notes and checksums.
