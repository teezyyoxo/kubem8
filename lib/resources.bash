
# Each list request returns pipe-separated fields, independent of kubectl's
# human-readable tables. Names, states, counts and timestamps cannot contain '|'.
list_kind() {
    local kind=$1 fields rows ns name created data
    local -a selector=()
    if (( exact )); then selector=("--field-selector=metadata.name=$search"); fi
    fields='{.metadata.namespace}|{.metadata.name}|{.metadata.creationTimestamp}'
    case $kind in
        pod)
            fields+='|{.status.phase}|{.spec.containers[*].name}|{.status.containerStatuses[*].ready}'
            fields+='|{.status.containerStatuses[*].restartCount}|{.status.containerStatuses[*].state.waiting.reason}'
            fields+='|{.status.containerStatuses[*].state.terminated.reason}'
            ;;
        deployment|statefulset)
            fields+='|{.spec.replicas}|{.status.readyReplicas}|{.status.updatedReplicas}|{.status.availableReplicas}'
            ;;
    esac
    rows=$(kubectl get "$kind" "${scope[@]}" "${context_args[@]}" "${selector[@]}" \
        -o "jsonpath={range .items[*]}$fields"'{"\n"}{end}') || {
        printf '%s: could not list %s resources. Check the namespace or narrow the search with -t.\n' "$TOOL" "$kind" >&2
        return 1
    }

    local summary status ready total restarts item phase container_names readiness restart_counts waiting terminated
    local configured updated available
    local -a containers flags counts
    while IFS='|' read -r ns name created data; do
        [[ -n $name ]] || continue
        if (( exact )); then
            [[ $name == "$search" ]] || continue
        else
            [[ $name == *"$search"* ]] || continue
        fi

        summary=''
        configured=''
        case $kind in
            pod)
                IFS='|' read -r phase container_names readiness restart_counts waiting terminated <<< "$data"
                read -r -a containers <<< "$container_names"
                read -r -a flags <<< "$readiness"
                read -r -a counts <<< "$restart_counts"
                total=${#containers[@]}
                ready=0
                restarts=0
                for item in "${flags[@]}"; do
                    if [[ $item == true ]]; then (( ready += 1 )); fi
                done
                for item in "${counts[@]}"; do
                    if [[ $item =~ ^[0-9]+$ ]]; then (( restarts += 10#$item )); fi
                done
                status=${waiting:-${terminated:-${phase:-Unknown}}}
                summary="$ready/$total ready  $status  restarts=$restarts"
                ;;
            deployment|statefulset)
                IFS='|' read -r configured ready updated available <<< "$data"
                summary="${ready:-0}/${configured:-?} ready  updated=${updated:-0}"
                if [[ -n $available ]]; then summary+="  available=$available"; fi
                ;;
        esac
        if [[ -n $created ]]; then summary+="  created=$created"; fi
        names+=("$name")
        kinds+=("$kind")
        namespaces+=("$ns")
        details+=("$summary")
        replicas+=("$configured")
    done <<< "${rows//$'\r'/}"
}

select_and_run() {
    local kind count i choice index=0 color
    local -a names=() kinds=() namespaces=() details=() replicas=()
    for kind in "${search_kinds[@]}"; do
        list_kind "$kind" || exit 1
    done
    count=${#names[@]}
    if (( count == 0 )); then
        local where="namespace '$namespace'"
        if (( all_namespaces )); then where='all namespaces'; fi
        fail "No matches for '$search' in $where (${search_kinds[*]})."
    elif (( count > 1 )); then
        {
            printf '%sMultiple matches found:%s\n' "$bold" "$reset"
            printf '%3s  %-16s %-36s %s\n' '#' NAMESPACE RESOURCE DETAILS
            for (( i=0; i<count; i++ )); do
                case ${details[i]} in
                    *Error*|*BackOff*|*Failed*) color=$red ;;
                    *Pending*|*Unknown*) color=$yellow ;;
                    *Running*) color=$green ;;
                    *) color='' ;;
                esac
                printf '%3d  %-16s %-36s %s%s%s\n' "$((i+1))" "${namespaces[i]:-(cluster)}" \
                    "${kinds[i]}/${names[i]}" "$color" "${details[i]}" "$reset"
            done
        } >&2
        read -r -p 'Select a number: ' choice || fail 'Selection required.'
        if [[ ! $choice =~ ^[1-9][0-9]*$ || ${#choice} -gt ${#count} ]] || (( choice > count )); then
            fail "Choose a number from 1 to $count."
        fi
        index=$((choice - 1))
    fi
    target=${names[index]}
    kind_selected=${kinds[index]}
    target_ns=${namespaces[index]}
    case $kind_selected in
        pod|deployment|statefulset) [[ -n $target_ns ]] || fail "Missing namespace for $target." ;;
    esac
    if (( ! all_namespaces )) && [[ -n $target_ns && $target_ns != "$namespace" ]]; then
        fail "Unexpected namespace '$target_ns' for $target."
    fi
    target_args=()
    if [[ -n $target_ns ]]; then target_args=(-n "$target_ns"); fi
    resource="$kind_selected/$target"
    run_command "${details[index]}" "${replicas[index]}"
}
