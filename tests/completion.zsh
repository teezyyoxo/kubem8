#!/usr/bin/env zsh
# Exercise the real autoloaded function with a simulated command line.
emulate -R zsh
cd "${0:A:h:h}" || exit 1
fpath=("$PWD/completions" $fpath)
autoload -Uz compinit
compinit -D -u
fail() { print -u2 -r -- "FAIL: $*"; exit 1 }
for cmd in kubem8 klog kdel kdescribe kscale; do
  [[ $_comps[$cmd] == _kubem8 ]] || fail "missing completion for $cmd"
done

typeset -a suggestions
typeset -i checks=0
unset KUBEM8_COMPLETE_LIVE
trace=$(mktemp) || exit 1
trap 'rm -f "$trace"' EXIT
kubectl() {
  print -r -- "$*" >> "$trace"
  case "$1 $2 $3" in
    'get namespaces '*) print -l default dev ;;
    'get pod api-1') print -l app proxy ;;
    'get pod '*) print -l api-1 api-2 ;;
    'get deployment '*) print -l website ;;
    *) return 1 ;;
  esac
}
# compadd and compset normally require a running ZLE completion widget.
compadd() { [[ $1 == -- ]] && shift; suggestions=("$@") }
compset() { PREFIX=${PREFIX#*=} }
complete() {
  words=("$@")
  CURRENT=$#words
  PREFIX=$words[-1]
  suggestions=()
  _kubem8
  (( ++checks ))
}
has() { (( ${suggestions[(Ie)$1]} )) || fail "$words should offer $1 (got $suggestions)" }
lacks() { (( ! ${suggestions[(Ie)$1]} )) || fail "$words should omit $1" }

complete kubem8 ''
has logs; has scale; has completion
has dashboard
complete kubem8 dashboard --
has --pages; has --interval; has --problems; has --demo; has --core; has --no-logs; lacks --dry-run; lacks --type
complete kubem8 dash --interval ''
has 5
complete kubem8 completion ''
has zsh
complete klog --
has --follow; has --container; lacks --dry-run
complete kubem8 logs -n dev --
lacks --all-namespaces; has --raw
complete kubem8 scale -t ''
has deployment; has statefulset; lacks pod
complete kscale ''
has get
complete kscale get web --
lacks --dry-run
complete kdel web --
has --dry-run; lacks --all-namespaces
complete kdescribe -A -
lacks --namespace
complete kdescribe --type=de
has deployment
complete klog --tail ''
has -1; has 1000
complete klog api-1 -c ''
complete klog -n ''
has default; lacks dev
complete klog api
[[ ! -s $trace ]] || fail 'offline completion contacted kubectl'

KUBEM8_COMPLETE_LIVE=1
complete kubem8 dashboard --demo ''
[[ ! -s $trace ]] || fail 'demo completion contacted kubectl'
complete kubem8 describe --namespace=d
has dev
complete klog --namespace=dev api
has api-1; has api-2
[[ $(<"$trace") == *'get pod -n dev --request-timeout=2s'* ]] || fail 'wrong namespace'
complete kubem8 logs api-1 -c ''
has app; has proxy
complete kdescribe -A --type=deployment web
has website
[[ $(<"$trace") == *'get deployment --all-namespaces'* ]] || fail 'wrong kind or scope'
complete kscale redis
lacks api-1
print "PASS: $checks Zsh completion scenarios"
