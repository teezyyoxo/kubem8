# shellcheck shell=bash
# Loaded via BASH_ENV in each command's Bash process. No real cluster is used.
kubectl() {
    printf '%s\n' "$*" >> "$TRACE"
    local ns=default kind=${2-} arg all=0 replicas=3
    if [[ $1 == "${FAIL_ON-}" || "$1/$kind" == "${FAIL_ON-}" ]]; then
        printf 'mock: cannot %s %s\n' "$1" "$kind" >&2
        return 9
    fi
    case $1 in
        config) printf 'test-context\n' ;;
        get)
            if [[ $kind == nodes,pods && $* == *' -n kube-system '* ]]; then
                printf '%s\n' 'Node||True|' 'Node||False|' 'Pod|Running|True|' 'Pod|Succeeded||' 'Pod|Pending||'
                return
            fi
            if [[ $kind == pods && $* == *' -o json '* ]]; then
                printf '%s\n' '{"items":[{"metadata":{"name":"web-1","namespace":"dev"},"spec":{"nodeName":"node-a","containers":[{"name":"api"}]},"status":{"phase":"Running","conditions":[{"type":"Ready","status":"True"}],"containerStatuses":[{"name":"api","ready":true,"restartCount":3}]}}]}'
                return
            fi
            [[ $* == *'jsonpath={range .items[*]}'* && $* == *'{.metadata.name}'* && $* == *'{end}' ]] ||
                { echo 'Expected a JSONPath list request' >&2; return 8; }
            shift 2
            for arg in "$@"; do
                if [[ $arg == --all-namespaces ]]; then all=1; fi
            done
            if [[ $1 == -n ]]; then ns=$2; fi
            case $kind in
                pod)
                    [[ $* == *'{.status.containerStatuses[*].restartCount}'* ]] || return 8
                    printf '%s|api-1|2026-06-03T09:00:00Z|Running|web|true|0||\n' "$ns"
                    printf '%s|api-2||Running|web envoy|false true|4 2|CrashLoopBackOff|\n' "$ns"
                    printf '%s|worker.v1||Pending|app||||\n' "$ns"
                    if (( all )); then printf 'other|worker.v1||Running|app|true|1||\n'; fi
                    ;;
                deployment)
                    [[ $* == *'{.spec.replicas}'* ]] || return 8
                    if [[ ${MISSING_REPLICAS-} == yes ]]; then replicas=''; fi
                    printf '%s|web||%s|2|3|2\n' "$ns" "$replicas"
                    printf '%s|api||1|1|1|1\n' "$ns"
                    ;;
                statefulset) printf '%s|cache||0||0|\n' "$ns" ;;
                service) printf '%s|gateway|\n' "$ns" ;;
                node) printf '|worker-node|\n' ;;
                *) return 8 ;;
            esac
            ;;
        describe|scale|delete) printf 'mock: %s\n' "$*" ;;
        logs) printf '%s' "$LOG_DATA" ;;
        *) return 8 ;;
    esac
}
