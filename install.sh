#!/usr/bin/env bash
set -euo pipefail

usage() {
    cat <<'HELP'
Usage: bash install.sh [--go FILE] [--bin-dir DIR] [--uninstall]

Install the four standalone Bash commands into ~/.local/bin by default.
Pass --go FILE to install a compiled kubem8 binary and four shortcut links.
Use --uninstall with the same options to remove matching copies.
HELP
}

bin_dir=''
binary=''
uninstall=0
while (( $# )); do
    case $1 in
        --go)
            if [[ -z ${2-} || $2 == -* ]]; then usage >&2; exit 2; fi
            binary=$2
            shift
            ;;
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
if [[ -n $binary ]]; then
    [[ -f $binary && -x $binary ]] || { printf 'Expected an executable: %s\n' "$binary" >&2; exit 1; }
    # Install the binary first, remove it last. Never replace existing scripts.
    if (( uninstall )); then tools+=(kubem8); else tools=(kubem8 "${tools[@]}"); fi
fi

source_for() {
    if [[ $1 == kubem8 ]]; then printf '%s' "$binary"; else printf '%s/%s' "$root" "$1"; fi
}

# Check every destination before touching any of them. In particular, never
# remove the repository's own scripts or replace another program or symlink.
for tool in "${tools[@]}"; do
    src=$(source_for "$tool")
    dest=$bin_dir/$tool
    if [[ -n $binary && $tool != kubem8 ]]; then
        if [[ -L $dest && $(readlink "$dest") == kubem8 ]]; then continue; fi
        if [[ -e $dest || -L $dest ]]; then
            printf 'Refusing to replace %s. Use a separate --bin-dir or uninstall the previous build.\n' "$dest" >&2
            exit 1
        fi
        continue
    fi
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
        if [[ -f $dest || -L $dest ]]; then
            rm -- "$dest"
            printf 'Removed %s\n' "$dest"
        fi
    elif [[ -n $binary && $tool != kubem8 ]]; then
        if [[ ! -L $dest ]]; then ln -s kubem8 "$dest"; fi
        printf 'Linked %s to kubem8\n' "$dest"
    else
        install -m 755 "$(source_for "$tool")" "$dest"
        printf 'Installed %s\n' "$dest"
    fi
done
if (( ! uninstall )) && [[ :$PATH: != *":$bin_dir:"* ]]; then
    printf 'Add the destination to your PATH with:\n  export PATH=%q:%s\n' "$bin_dir" "\$PATH"
fi
