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

Both builds use the `kubectl` on your `PATH` and your existing Kubernetes configuration. Neither requires `jq`. **Go is the recommended build for new installations.** If you only need a single shortcut, copying its Bash script is the quickest option.

| Build | What you get | What you need |
| --- | --- | --- |
| [Go](#go-on-linux-and-macos) | One native executable, live pod dashboard, unified subcommands, optional shortcuts, embedded Zsh completion | Go 1.22+ to compile. Only `kubectl` at runtime. |
| [Bash](#lightweight-bash-scripts) | Four independent scripts you can install together or copy individually | Bash and `kubectl`. No compilation. |
| Python | Under consideration | No Python package is available. |

The examples below use the shortcuts. With just the Go binary, replace `klog` with `kubem8 logs` or even `kubem8 klog`. The same pattern works for the other three commands.

## Install

Start in a checkout of the repository. The Go build is available from source.

```bash
git clone https://github.com/teezyyoxo/kubem8.git
cd kubem8
```

### Go on Linux and macOS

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

### Go on Windows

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

```bash
bash install.sh
export PATH="$HOME/.local/bin:$PATH"   # if it's not already there
klog --help
```

The installer puts all four commands in `~/.local/bin`. If you needed the `export` line, add it to your shell's startup file to keep it across sessions. The installer leaves your shell configuration alone.

<details>
<summary>Install one command, use a custom directory, or uninstall</summary>

Each of the four Bash commands in the repo root works on its own. For just `klog`, run the following from the checkout.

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

For Bash-only installs, replace the second command with `cp completions/_kubem8 "$HOME/.zsh/completions/"` from the repo. Add these lines to `~/.zshrc` and start a new shell.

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

[![Live catalog logs above the selected pod in a demo with 28 pods across dev and staging](docs/assets/dashboard.png)](docs/assets/dashboard.png)

Press **U** to isolate the two problem pods. Select the checkout pod with six restarts and look for the database timeout above it. Move down to inventory to see why it has no logs yet. The totals still cover all 28 pods. Press **U** again to bring back the full list.

[![Simulated checkout database timeouts above a pod in CrashLoopBackOff and a pending inventory pod](docs/assets/dashboard-problems.png)](docs/assets/dashboard-problems.png)

### Monitor a live cluster

```bash
kubem8 dashboard checkout -n dev --interval 2   # Watch names containing checkout.
kubem8 dash -A --problems --pages               # Triage across namespaces.
kubem8 dash -n dev --no-logs                    # Start with just the pod table.
kubem8 dash -n dev --once > pods.txt            # Capture a snapshot for handoff.
```

The dashboard requests the last 100 lines from the selected pod's first application container and follows new output with `kubectl logs --follow`. Switching pods or containers stops the previous stream. The pod table still works if you lack permission to read `pods/log`. Use `--no-logs` to skip log requests at startup.

| Key | Action |
| --- | --- |
| `Q` or Ctrl+C | Quit without changing the cluster |
| ↑ / ↓, `K` / `J`, or mouse wheel | Select the previous or next pod, or move a page in page mode |
| Click a pod | Follow that pod's logs |
| `C` | Cycle through application and init containers |
| Space | Pause the log display or catch up to the live stream |
| `L` | Hide and stop logs, or show and reconnect them |
| `R` | Refresh pods and retry a failed or ended stream |
| `U` | Toggle between all matches and pods needing attention |
| `P` | Switch between continuous scrolling and pages |
| `[` / `]` or Page Up / Page Down | Move one screen |
| Home / End | Jump to the first or last screen |

The dashboard pins the current context at startup and lists pods in `default` unless you pass `-n` or `-A`. It waits five seconds after each poll by default. A failed refresh leaves the last good snapshot visible with a `STALE` warning. Terminals under 15 rows tall show just the table. Redirecting output, `--plain`, or `--once` produces one text snapshot without requesting logs.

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
shellcheck -x kdel kdescribe klog kscale install.sh scripts/build.sh tests/*.sh tests/mock.bash
```

The tests need no running cluster. [CI](.github/workflows/ci.yml) checks Bash syntax, generated files, ShellCheck, and command behavior. The offline test exercises [kubectl's JSONPath printer](https://kubernetes.io/docs/reference/kubectl/jsonpath/) with sample Pods, Deployments, and StatefulSets.

For each release, check the [changelog](CHANGELOG.md) for the builds that shipped, installation requirements, and any differences in commands or flags. When preparing a release, use the [release notes template](.github/RELEASE_TEMPLATE.md) and update the [build comparison](#cli-builds) if availability changes.
