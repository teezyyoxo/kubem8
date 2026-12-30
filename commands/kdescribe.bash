
command_help() {
    cat <<'HELP'
Usage: kdescribe [SEARCH] [-n NAMESPACE | -A] [-t KIND]

Describe one pod or deployment. Use -t for a specific resource type.
  -A, --all-namespaces    Search all namespaces

Examples:
  kdescribe -n dev web
  kdescribe -A -t statefulset redis
HELP
}

command_option() {
    usage_error "Unknown option: $1"
}

configure() {
    (( $# <= 1 )) || usage_error 'Expected one search term.'
    get_search "$@"
    search_kinds=(pod deployment)
    if [[ -n $kind_filter ]]; then search_kinds=("$kind_filter"); fi
}

run_command() {
    printf 'Describing %s in %s\n' "$resource" "${target_ns:-(cluster)}" >&2
    kubectl describe "$kind_selected" "$target" "${target_args[@]}"
}
