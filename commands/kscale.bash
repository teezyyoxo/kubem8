
command_help() {
    cat <<'HELP'
Usage: kscale get [SEARCH] [-n NAMESPACE] [-t KIND]
       kscale [SEARCH] [REPLICAS] [-n NAMESPACE] [-t KIND] [--dry-run]

Read or change the desired replica count of a Deployment or StatefulSet.
  --dry-run    Print the proposed command without scaling anything

Examples:
  kscale get web -n dev
  kscale -t deployment web 3 --dry-run
  kscale -n dev -t sts redis 0
HELP
}

configure() {
    mode='scale'
    desired=''
    if [[ ${1-} == get ]]; then
        shift
        mode='get'
        (( ! dry_run )) || usage_error 'Use --dry-run only when scaling.'
        (( $# <= 1 )) || usage_error 'kscale get accepts only one search term.'
    fi
    (( $# <= 2 )) || usage_error 'Expected a search term and an optional count.'
    case $kind_filter in
        '') search_kinds=(deployment statefulset) ;;
        deployment|statefulset) search_kinds=("$kind_filter") ;;
        *) usage_error 'Use -t deployment or -t statefulset.' ;;
    esac
    if (( $# == 2 )); then
        desired=$2
        validate_count
    fi
    get_search "$@"
}

validate_count() {
    [[ $desired =~ ^[0-9]+$ ]] || usage_error 'Replica count must be a non-negative integer.'
    # Kubernetes uses a signed 32-bit count. Normalize leading zeros as decimal.
    desired=${desired#"${desired%%[!0]*}"}
    desired=${desired:-0}
    (( ${#desired} <= 10 && desired <= 2147483647 )) || usage_error 'Replica count is too large.'
}

run_command() {
    local current=$2 label=Deployment
    [[ $current =~ ^[0-9]+$ && -n $target_ns ]] || fail "Could not determine current replicas for $resource."
    if [[ $mode == get ]]; then
        if [[ $kind_selected == statefulset ]]; then label=StatefulSet; fi
        printf "%s %s in namespace '%s' has %s replicas configured.\n" "$label" "$target" "$target_ns" "$current"
        return
    fi
    if [[ -z ${desired-} ]]; then
        printf '%s in %s currently has %s replicas.\n' "$resource" "$target_ns" "$current" >&2
        read -r -p 'Enter desired replica count: ' desired || usage_error 'Replica count required.'
        validate_count
    fi
    apply_change "$1" "$current" "$desired"
}
