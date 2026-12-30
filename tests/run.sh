#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
bin="$tmp/local bin"
cleanup() {
    rm -f "$tmp"/{stdout,stderr,calls,kubectl} "$bin"/{kdel,klog,kdescribe,kscale}
    if [[ -d $bin ]]; then rmdir "$bin"; fi
    rmdir "$tmp"
}
trap cleanup EXIT

# Block any fallback to a developer's kubectl, even if loading the mock fails.
printf '#!/usr/bin/env bash\nexit 99\n' > "$tmp/kubectl"
chmod +x "$tmp/kubectl"
export PATH="$tmp:$PATH" KUBECONFIG="$tmp/no-cluster"
export TRACE="$tmp/calls" LOG_DATA='' FAIL_ON='' MISSING_REPLICAS=''
checks=0

fail_test() {
    printf 'FAIL: %s\n' "$1" >&2
    printf 'Command: %s\nstdout: %s\nstderr: %s\ncalls: %s\n' \
        "${test_command-}" "${out-}" "${err-}" "${calls-}" >&2
    exit 1
}
has() { [[ $1 == *"$2"* ]] || fail_test "Expected '$2'"; }
lacks() { [[ $1 != *"$2"* ]] || fail_test "Unexpected '$2'"; }
equal() { [[ $1 == "$2" ]] || fail_test "Expected '$2', got '$1'"; }
no_change() {
    lacks "$calls" 'delete '
    lacks "$calls" 'scale '
}

run() {
    local expected=$1 input=$2 status=0
    shift 2
    test_command=$*
    : > "$TRACE"
    printf '%s' "$input" | BASH_ENV="$PWD/tests/mock.bash" "$BASH" "$@" > "$tmp/stdout" 2> "$tmp/stderr" || status=$?
    out=$(<"$tmp/stdout")
    err=$(<"$tmp/stderr")
    calls=$(<"$TRACE")
    equal "$status" "$expected"
    lacks "$out$err" $'\033'
    checks=$((checks + 1))
}

for tool in klog kdescribe kdel kscale; do
    run 0 '' "$tool" --help
    has "$out" "Usage: $tool"
    equal "$calls" ''
    for bad in -n --type --typo ''; do
        run 2 '' "$tool" web "$bad"
        equal "$calls" ''
    done
    run 2 '' "$tool"
    equal "$calls" ''
done

# Search names literally, including periods. Never match status or replica data.
run 1 '' kdel Running
has "$err" 'No matches'
no_change
run 1 '' kdescribe '.*'
has "$err" 'No matches'
lacks "$err" 'Multiple matches'
run 0 '' kdescribe '.'
equal "$out" 'mock: describe pod worker.v1 -n default'
lacks "$err" 'Multiple matches'
run 0 '' kdescribe web --namespace=dev
equal "$out" 'mock: describe deployment web -n dev'
run 0 $'3\n' kdescribe api -n dev
has "$err" '1/2 ready  CrashLoopBackOff  restarts=6'
equal "$out" 'mock: describe deployment api -n dev'
run 0 '' kdescribe -t deploy api --exact
has "$calls" '--field-selector=metadata.name=api'
lacks "$calls" 'get pod'
run 0 $'2\n' kdescribe worker -A -t pod
has "$calls" '--all-namespaces'
equal "$out" 'mock: describe pod worker.v1 -n other'
run 0 '' kdescribe -t node worker
equal "$out" 'mock: describe node worker-node'
run 2 '' kdescribe web -A -n dev
run 2 '' kdel -A web
run 2 '' kdel -t all web
equal "$calls" ''
run 2 '' kdescribe --exact 'a,b'
run 2 '' kdel '   '
run 1 '' kscale get 3
run 1 '' klog api
for choice in 0 9 '1+1' '1.5' '9999999999999999999999'; do
    run 1 "$choice"$'\n' kdel api
    has "$err" 'Choose a number'
    no_change
done

# Errors from either discovery request must halt the action.
FAIL_ON=get/deployment run 1 '' kdescribe worker
has "$err" 'mock: cannot get deployment'
lacks "$calls" 'describe '
FAIL_ON=config run 1 $'y\n' kdel worker
no_change
FAIL_ON=get/statefulset run 1 $'y\n' kscale web 1
no_change
MISSING_REPLICAS=yes run 1 '' kscale get web
has "$err" 'Could not determine current replicas'
MISSING_REPLICAS=yes run 1 $'y\n' kscale web 3
no_change

# Dry runs, explicit cancellation and EOF cannot submit changes.
run 0 '' kdel --dry-run worker
has "$out" 'kubectl delete pod worker.v1 -n default --context=test-context'
no_change
run 0 '' kdel -t node worker --dry-run
has "$out" 'Namespace:  (cluster)'
has "$out" 'kubectl delete node worker-node --context=test-context'
no_change
run 0 '' kdel worker
has "$out" 'Context:    test-context'
has "$err" 'Aborted'
no_change
run 0 $'2\nn\n' kdel api
no_change
run 0 $'y\n' kdel -t service -n demo gateway
has "$calls" 'get service -n demo --context=test-context'
has "$out" 'mock: delete service gateway -n demo --context=test-context'
run 0 $'worker\ny\n' kdel
has "$calls" 'delete pod worker.v1 -n default --context=test-context'
FAIL_ON=delete run 9 $'y\n' kdel -t deployment web

run 0 '' kscale get web -n dev
equal "$out" "Deployment web in namespace 'dev' has 3 replicas configured."
lacks "$calls" 'config current-context'
lacks "$calls" 'get deployment web'
run 0 '' kscale -t sts get cache
has "$out" 'has 0 replicas configured'
lacks "$calls" 'get deployment'
run 0 '' kscale web 4 --dry-run
has "$out" 'Replicas:   3 -> 4'
has "$out" '--current-replicas=3 --replicas=4'
no_change
run 0 $'y\nn\n' kscale web 0
has "$out" 'stop all replicas'
no_change
run 0 $'y\ny\n' kscale web 00
has "$calls" 'scale deployment web -n default --context=test-context --current-replicas=3 --replicas=0'
run 0 $'2\ny\n' kscale cache -n dev
has "$calls" 'scale statefulset cache -n dev --context=test-context --current-replicas=0 --replicas=2'
FAIL_ON=scale run 9 $'y\n' kscale web 2
for invalid in -1 1.5 a 2147483648; do
    run 2 '' kscale web "$invalid"
    equal "$calls" ''
done
run 2 '' kscale get web 2
run 2 '' kscale -t pod api 1

# Preserve malformed, nested and unfamiliar records, and handle the last line without LF.
LOG_DATA='{"time":"now","level":"INFO","msg":"hello","attempt":2}'
run 0 '' klog worker
equal "$out" '[now] [INFO] - hello'
has "$calls" 'logs worker.v1 -n default --tail=1000'
LOG_DATA='{"msg": "a \"quote\"\nnext", "level": "WARN", "time": "now"}'
run 0 $'2\n' klog -f api --tail=50 -c web --previous --no-color
equal "$out" $'[now] [WARN] - a "quote"\nnext'
has "$calls" 'logs api-2 -n default --tail=50 --follow -c web --previous'
run 0 '' klog --raw -t deploy web --tail -1
equal "$out" "$LOG_DATA"
has "$calls" 'logs deployment/web -n default --tail=-1'
LOG_DATA='plain {text}
{"time": "now", "msg": "no level"}
{"level":"INFO","time":"now","msg":"keep",bad}
{"level":"INFO","time":"now","msg":"keep","extra":{"diagnostic":2}}
  trace line'
run 0 $'2\n' klog --all-namespaces worker
equal "$out" "$LOG_DATA"
has "$calls" 'logs worker.v1 -n other'
FAIL_ON=logs run 9 '' klog worker
has "$err" 'mock: cannot logs'
run 2 '' klog api --tail
run 2 '' klog api --container -p
run 2 '' klog api --tail x
run 2 '' klog one two

# Installer preflights every destination and preserves unrelated files.
run 0 '' install.sh --bin-dir "$bin"
run 0 '' install.sh --bin-dir "$bin"
for tool in klog kdescribe kdel kscale; do
    [[ -x $bin/$tool ]] || fail_test "Missing executable: $tool"
    run 0 '' "$bin/$tool" --help
done
run 0 '' "$bin/kdescribe" web
has "$calls" 'describe deployment web'
run 1 '' install.sh --bin-dir .
has "$err" 'Refusing to modify'
run 0 '' install.sh --uninstall --bin-dir "$bin"
[[ ! -e $bin/klog && ! -e $bin/kdel && ! -e $bin/kscale && ! -e $bin/kdescribe ]] ||
    fail_test 'Uninstaller left a command behind'
printf 'unrelated\n' > "$bin/kscale"
run 1 '' install.sh --bin-dir "$bin"
run 1 '' install.sh --uninstall --bin-dir "$bin"
equal "$(<"$bin/kscale")" unrelated
[[ ! -e $bin/klog ]] || fail_test 'Partial installation'

printf 'PASS: %d command scenarios (mock kubectl)\n' "$checks"
