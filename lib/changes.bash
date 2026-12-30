
dry_run=0
mode='delete'
command_option() {
    case $1 in
        --dry-run) dry_run=1 ;;
        *) usage_error "Unknown option: $1" ;;
    esac
}

pin_context() {
    if [[ $mode == get ]]; then return; fi
    context=$(kubectl config current-context) || fail 'Unable to determine the Kubernetes context.'
    context=${context%$'\r'}
    [[ -n $context ]] || fail 'No current Kubernetes context.'
    context_args=("--context=$context")
}

confirm() {
    local answer
    if ! read -r -p "$1 [y/N]: " answer || [[ ! $answer =~ ^[Yy]$ ]]; then
        printf 'Aborted.\n' >&2
        exit 0
    fi
}

apply_change() {
    local description=$1 current=${2-} desired=${3-}
    local -a cmd=(kubectl "$mode" "$kind_selected" "$target" "${target_args[@]}" "${context_args[@]}")
    printf '%sContext:%s    %s\nNamespace:  %s\nResource:   %s\n' \
        "$bold" "$reset" "$context" "${target_ns:-(cluster)}" "$resource"
    if [[ -n $description ]]; then printf 'Details:    %s\n' "$description"; fi
    if [[ $mode == scale ]]; then
        cmd+=("--current-replicas=$current" "--replicas=$desired")
        printf 'Replicas:   %s -> %s\n' "$current" "$desired"
        if [[ $desired == 0 ]]; then
            printf '%sWarning: This will stop all replicas.%s\n' "$red" "$reset"
        fi
    fi
    if (( dry_run )); then
        printf 'Dry run. No changes sent.\n'
        printf '%q' "${cmd[0]}"
        printf ' %q' "${cmd[@]:1}"
        printf '\n'
        return
    fi
    if [[ $mode == scale ]]; then
        confirm 'Proceed with scaling?'
        if [[ $desired == 0 ]]; then confirm 'Confirm scaling to zero?'; fi
    else
        confirm "Delete $resource?"
    fi
    "${cmd[@]}"
}
