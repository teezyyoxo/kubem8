#!/usr/bin/env bash
set -euo pipefail

usage() {
    cat <<'HELP'
Usage: bash install.sh [--bin-dir DIR] [--uninstall]

Install the four standalone commands into ~/.local/bin by default.
Use --uninstall with the same destination to remove matching copies.
HELP
}

bin_dir=''
uninstall=0
while (( $# )); do
    case $1 in
        --bin-dir)
            if [[ -z ${2-} || $2 == -* ]]; then usage >&2; exit 2; fi
            bin_dir=$2
            shift
            ;;
        --uninstall) uninstall=1 ;;
        -h|--help) usage; exit 0 ;;
        *) usage >&2; exit 2 ;;
    esac
    shift
done
if [[ -z $bin_dir ]]; then
    bin_dir=${HOME:?Set HOME or specify --bin-dir}/.local/bin
fi

root=$(cd "$(dirname "$0")" && pwd -P)
tools=(kdel kdescribe klog kscale)
# Check every destination before touching any of them. In particular, never
# remove the repository's own scripts or replace another program or symlink.
for tool in "${tools[@]}"; do
    src=$root/$tool
    dest=$bin_dir/$tool
    [[ -f $src ]] || { printf 'Missing %s\n' "$src" >&2; exit 1; }
    if [[ -L $dest || $dest -ef $src || ( -e $dest && ! -f $dest ) ]]; then
        printf 'Refusing to modify %s\n' "$dest" >&2
        exit 1
    fi
    if [[ -f $dest ]] && ! cmp -s "$src" "$dest"; then
        printf 'Existing file differs: %s. Back it up and move it first.\n' "$dest" >&2
        exit 1
    fi
done

if (( ! uninstall )); then mkdir -p "$bin_dir"; fi
for tool in "${tools[@]}"; do
    dest=$bin_dir/$tool
    if (( uninstall )); then
        if [[ -f $dest ]]; then
            rm -- "$dest"
            printf 'Removed %s\n' "$dest"
        fi
    else
        install -m 755 "$root/$tool" "$dest"
        printf 'Installed %s\n' "$dest"
    fi
done
if (( ! uninstall )) && [[ :$PATH: != *":$bin_dir:"* ]]; then
    printf 'Add the destination to your PATH with:\n  export PATH=%q:%s\n' "$bin_dir" "\$PATH"
fi
