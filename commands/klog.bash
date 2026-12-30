
tail_lines=1000
raw=0
log_options=()

command_help() {
    cat <<'HELP'
Usage: klog [SEARCH] [-n NAMESPACE | -A] [-t KIND] [OPTIONS]

Read logs from a pod (default), Deployment or StatefulSet.
  -A, --all-namespaces   Search all namespaces
  -c, --container NAME   Select a container
  -f, --follow           Keep streaming logs
  -p, --previous         Read the previous container instance
      --tail N           Last N lines (default: 1000, -1 for all)
      --raw              Pass kubectl log output through unchanged

Examples:
  klog -n dev api -f --tail 50
  klog worker -c queue --previous --raw
HELP
}

command_option() {
    local value=${1#*=}
    case $1 in
        -f|--follow) log_options+=(--follow) ;;
        -p|--previous) log_options+=(--previous) ;;
        --raw) raw=1 ;;
        --tail=*)
            [[ $value =~ ^([0-9]+|-1)$ ]] || usage_error 'Expected a line count after --tail.'
            tail_lines=$value
            ;;
        -c=*|--container=*)
            [[ $value =~ ^[a-z0-9][a-z0-9-]*$ ]] || usage_error 'Expected a name after --container.'
            log_options+=(-c "$value")
            ;;
        *) usage_error "Unknown option: $1" ;;
    esac
}

configure() {
    (( $# <= 1 )) || usage_error 'Expected one search term.'
    case ${kind_filter:-pod} in
        pod|deployment|statefulset) search_kinds=("${kind_filter:-pod}") ;;
        *) usage_error 'Use -t pod, -t deployment or -t statefulset.' ;;
    esac
    get_search "$@"
}

# Only summarize flat records with three complete string fields. Anything
# outside this small JSON subset falls through to the original line.
format_record() {
    local rest key value timestamp='' level='' msg='' color='' decoded=''
    [[ $1 =~ ^[[:space:]]*\{(.*)\}[[:space:]]*$ ]] || return 1
    rest=${BASH_REMATCH[1]}
    while :; do
        [[ $rest =~ $field ]] || return 1
        key=${BASH_REMATCH[1]}
        value=${BASH_REMATCH[2]}
        rest=${rest:${#BASH_REMATCH[0]}}
        case $key in
            time|level|msg)
                [[ $value == \"*\" && $value != '""' ]] || return 1
                value=${value:1:${#value}-2}
                case $key in
                    time) [[ -z $timestamp ]] || return 1; timestamp=$value ;;
                    level) [[ -z $level ]] || return 1; level=$value ;;
                    msg) [[ -z $msg ]] || return 1; msg=$value ;;
                esac
                ;;
        esac
        [[ -n $rest ]] || break
        [[ $rest == ,* ]] || return 1
        rest=${rest:1}
    done
    [[ -n $timestamp && -n $level && -n $msg ]] || return 1
    # Decode common JSON escapes without interpreting shell/terminal escapes.
    while [[ $msg == *\\* ]]; do
        decoded+=${msg%%\\*}
        msg=${msg#*\\}
        case ${msg:0:1} in
            n) decoded+=$'\n' ;;
            t) decoded+=$'\t' ;;
            \"|\\|/) decoded+=${msg:0:1} ;;
            *) decoded+="\\${msg:0:1}" ;;
        esac
        msg=${msg:1}
    done
    case $level in
        ERROR|error|FATAL|fatal) color=$red ;;
        WARN|warn|WARNING|warning) color=$yellow ;;
        INFO|info) color=$green ;;
    esac
    printf '%s[%s] [%s] - %s%s%s\n' "$color" "$timestamp" "$level" "$decoded" "$msg" "$reset"
}

format_logs() {
    local line string number field
    string='"([^"\\[:cntrl:]]|\\["\\/bfnrt]|\\u[[:xdigit:]]{4})*"'
    number='-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?'
    field='^[[:space:]]*"([^"\\[:cntrl:]]+)"[[:space:]]*:[[:space:]]*('"$string|$number"'|true|false|null)[[:space:]]*'
    while IFS= read -r line || [[ -n $line ]]; do
        format_record "$line" || printf '%s\n' "$line"
    done
}

run_command() {
    local source_name=$resource
    if [[ $kind_selected == pod ]]; then source_name=$target; fi
    printf 'Showing logs for %s in %s\n' "$resource" "$target_ns" >&2
    local -a cmd=(kubectl logs "$source_name" "${target_args[@]}" "--tail=$tail_lines" "${log_options[@]}")
    if (( raw )); then
        "${cmd[@]}"
    else
        "${cmd[@]}" | format_logs
    fi
}
