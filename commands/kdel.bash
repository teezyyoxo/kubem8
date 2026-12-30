
command_help() {
    cat <<'HELP'
Usage: kdel [SEARCH] [-n NAMESPACE] [-t KIND] [--dry-run]

Select one resource to delete. The default type is pod.
  --dry-run    Print the proposed command without deleting anything

Examples:
  kdel -n dev cache
  kdel -t deployment --exact web --dry-run
HELP
}

configure() {
    (( $# <= 1 )) || usage_error 'Expected one search term.'
    get_search "$@"
    search_kinds=("${kind_filter:-pod}")
}

run_command() {
    apply_change "$1"
}
