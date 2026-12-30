
# Shared command line and terminal behavior. Keep the runtime compatible with Bash 3.2.
fail() {
    printf '%s: %s\n' "$TOOL" "$1" >&2
    exit 1
}

usage_error() {
    printf '%s: %s\nTry %s --help for usage.\n' "$TOOL" "$1" "$TOOL" >&2
    exit 2
}

help_text() {
    command_help
    cat <<'HELP'

Shared options
  -n, --namespace NAME   Namespace (default: default)
  -t, --type KIND        Limit the search to one resource type
      --exact            Match the entire resource name
      --no-color         Disable ANSI colors (also honors NO_COLOR)
  -h, --help             Show this help

Omit the search term to be prompted. Searches are literal and case-sensitive.
HELP
}

parse_args() {
    local arg value options=1 explicit_namespace=0
    namespace=default
    kind_filter=''
    exact=0
    all_namespaces=0
    no_color=0
    positional=()
    while (( $# )); do
        arg=$1
        shift
        if (( ! options )); then
            positional+=("$arg")
            continue
        fi
        case $arg in
            --) options=0 ;;
            -h|--help) help_text; exit 0 ;;
            --no-color) no_color=1 ;;
            --exact) exact=1 ;;
            -n|--namespace|--namespace=*|-t|--type|--type=*)
                if [[ $arg == *=* ]]; then
                    value=${arg#*=}
                else
                    value=${1-}
                    if (( $# )); then shift; fi
                fi
                [[ $value =~ ^[a-zA-Z0-9][a-zA-Z0-9.-]*$ ]] ||
                    usage_error "Expected a name after ${arg%%=*}."
                case $arg in
                    -n|--namespace*) namespace=$value; explicit_namespace=1 ;;
                    *) kind_filter=$value ;;
                esac
                ;;
            -A|--all-namespaces)
                case $TOOL in
                    kdescribe|klog) all_namespaces=1 ;;
                    *) usage_error "$arg is available only with kdescribe or klog." ;;
                esac
                ;;
            -c|--container|--tail)
                (( $# )) || usage_error "Expected a value after $arg."
                value=$1
                shift
                command_option "$arg=$value"
                ;;
            -*) command_option "$arg" ;;
            *) positional+=("$arg") ;;
        esac
    done
    if (( all_namespaces && explicit_namespace )); then
        usage_error 'Choose either --namespace or --all-namespaces.'
    fi
    case $kind_filter in
        [Aa][Ll][Ll]) usage_error 'Use one resource type with -t, for example pod or deployment.' ;;
        po|pods|Pod) kind_filter=pod ;;
        deploy|deployments|Deployment|deployment.apps|deployments.apps) kind_filter=deployment ;;
        sts|statefulsets|StatefulSet|statefulset.apps|statefulsets.apps) kind_filter=statefulset ;;
    esac
}

setup_colors() {
    bold='' red='' green='' yellow='' reset=''
    if [[ -t 1 && -z ${NO_COLOR-} ]] && (( ! no_color )); then
        bold=$'\033[1m'
        red=$'\033[31m'
        green=$'\033[32m'
        yellow=$'\033[33m'
        reset=$'\033[0m'
    fi
}

get_search() {
    if (( $# )); then
        search=$1
    else
        read -r -p 'Enter search string: ' search || usage_error 'Search term required.'
    fi
    [[ $search == *[![:space:]]* ]] || usage_error 'Search term cannot be blank.'
    if (( exact )) && [[ ! $search =~ ^[a-zA-Z0-9][a-zA-Z0-9_.-]*$ ]]; then
        usage_error 'Expected a resource name for --exact.'
    fi
}

main() {
    parse_args "$@"
    setup_colors
    configure "${positional[@]}"
    command -v kubectl >/dev/null 2>&1 || fail 'kubectl was not found in PATH.'
    context_args=()
    scope=(-n "$namespace")
    if (( all_namespaces )); then scope=(--all-namespaces); fi
    case $TOOL in
        kdel|kscale) pin_context ;;
    esac
    select_and_run
}
