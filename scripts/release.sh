#!/usr/bin/env bash
# Package the Go binaries and standalone Bash tools on a Linux build host.
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ ! ${1-} =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ || $# -gt 2 ]]; then
    echo 'Usage: bash scripts/release.sh vMAJOR.MINOR.PATCH [output-directory]' >&2
    exit 2
fi
tag=$1
notes="docs/releases/$tag.md"
[[ -s $notes ]] || { echo "Missing release notes: $notes" >&2; exit 1; }
output=${2:-bin/releases/$tag}
# Never mix assets from different runs or publish stale files.
mkdir -p "$(dirname "$output")"
mkdir "$output"
output=$(cd "$output" && pwd -P)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

bash scripts/build.sh --check
go mod download
go mod verify
go list -m -f '{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' all > "$work/modules"
{
    echo 'Go runtime and standard library'
    cat "$(go env GOROOT)/LICENSE"
    while read -r module version dir; do
        [[ -n $dir ]] || continue
        printf '\n\n%s %s\n' "$module" "$version"
        if [[ -f $dir/LICENSE ]]; then
            cat "$dir/LICENSE"
        else
            cat "$dir/LICENSE.txt"
        fi
    done < "$work/modules"
} > "$work/THIRD-PARTY-NOTICES.txt"

for os in linux darwin windows; do
    for arch in amd64 arm64; do
        name="kubem8-$tag-${os/darwin/macos}-$arch"
        dir="$work/$name"
        mkdir "$dir"
        cp "$notes" "$dir/RELEASE.md"
        cp "$work/THIRD-PARTY-NOTICES.txt" "$dir/"
        binary="$dir/kubem8"
        if [[ $os == windows ]]; then binary+=.exe; fi
        echo "Building $name"
        CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -mod=readonly -trimpath -ldflags='-s -w' -o "$binary" .
        go version -m "$binary" > "$work/build-info"
        grep -q "GOOS=$os$" "$work/build-info"
        grep -q "GOARCH=$arch$" "$work/build-info"
        if [[ $os == windows ]]; then
            (cd "$work" && zip -qr "$output/$name.zip" "$name")
            unzip -tq "$output/$name.zip"
        else
            install -m 755 install.sh "$dir/"
            tar -czf "$output/$name.tar.gz" -C "$work" "$name"
        fi
    done
done

name="kubem8-$tag-bash"
mkdir -p "$work/$name/completions"
install -m 755 install.sh klog kdescribe kdel kscale "$work/$name/"
cp completions/_kubem8 "$work/$name/completions/"
cp "$notes" "$work/$name/RELEASE.md"
tar -czf "$output/$name.tar.gz" -C "$work" "$name"

# Exercise the shipped installers and the offline demo from extracted files.
mkdir "$work/check"
cd "$work/check"
for file in "$output"/*.tar.gz; do
    tar -xzf "$file"
done
bash "$name/install.sh" --bin-dir bash-tools
./bash-tools/klog --help
linux="kubem8-$tag-linux-$(go env GOHOSTARCH)"
bash "$linux/install.sh" --go "$linux/kubem8" --bin-dir go-tools
./go-tools/klog --help
./go-tools/kubem8 dashboard --demo --problems --once | grep 'CrashLoopBackOff'

cd "$output"
sha256sum kubem8-*.tar.gz kubem8-*.zip > SHA256SUMS
sha256sum --check SHA256SUMS
