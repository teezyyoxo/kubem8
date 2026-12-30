#!/usr/bin/env bash
# Exercise kubectl's real JSONPath printer without a kubeconfig or API server.
set -eo pipefail
cd "$(dirname "$0")/.."
client=$(type -P kubectl) || { echo 'This optional check needs kubectl.' >&2; exit 1; }
fixture=$(mktemp)
trap 'rm -f "$fixture"' EXIT
cat > "$fixture" <<'YAML'
apiVersion: v1
kind: Config
extensions:
- name: sample
  extension:
    pods:
    - metadata: {name: api-1, namespace: dev}
      spec:
        containers: [{name: app}, {name: envoy}]
      status:
        phase: Running
        containerStatuses:
        - ready: false
          restartCount: 4
          state: {waiting: {reason: CrashLoopBackOff}}
        - ready: true
          restartCount: 5
          state: {running: {}}
    - metadata: {name: api-2, namespace: dev}
      spec:
        containers: [{name: app}]
    deployments:
    - metadata: {name: api, namespace: dev}
      spec: {replicas: 3}
      status: {readyReplicas: 2, updatedReplicas: 3, availableReplicas: 2}
    statefulsets:
    - metadata: {name: api-db, namespace: dev}
      spec: {replicas: 0}
YAML

# Config extensions retain arbitrary data. Redirect only the root of each
# generated list query to the sample above and leave all fields untouched.
kubectl() {
    [[ $1 == get ]] || return 1
    local query=${!#} root=".extensions[0].extension.${2}s"
    "$client" config view --kubeconfig="$fixture" -o "${query/.items/$root}"
}

check_kind() (
    local expected=$2 summary=$3
    run_command() { printf '%s %s' "$resource" "$1"; }
    fail() { printf '%s\n' "$1" >&2; exit 1; }
    TOOL=fixture
    search_kinds=("$1")
    search=api
    namespace=dev
    scope=(-n dev)
    context_args=()
    exact=0
    all_namespaces=0
    bold='' red='' green='' yellow='' reset=''
    # shellcheck source=lib/resources.bash
    source lib/resources.bash
    result=$(select_and_run <<< 1)
    if [[ $result != "$expected $summary" ]]; then
        printf 'Unexpected selection: %s\n' "$result" >&2
        exit 1
    fi
)

check_kind pod pod/api-1 '1/2 ready  CrashLoopBackOff  restarts=9'
check_kind deployment deployment/api '2/3 ready  updated=3  available=2'
check_kind statefulset statefulset/api-db '0/0 ready  updated=0'
printf 'PASS: offline kubectl JSONPath checks\n'
