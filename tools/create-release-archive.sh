#!/usr/bin/env bash

set -euo pipefail

if [[ $# -ne 4 ]]; then
    echo "Usage: $0 <version> <goos> <goarch> <output-directory>" >&2
    exit 2
fi

version=$1
goos=$2
goarch=$3
output_directory=$4

if [[ ! $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$ ]]; then
    echo "Invalid release version: $version" >&2
    exit 2
fi

case "$goos/$goarch" in
    linux/amd64 | linux/arm64 | darwin/amd64 | darwin/arm64 | windows/amd64 | windows/arm64) ;;
    *)
        echo "Unsupported release platform: $goos/$goarch" >&2
        exit 2
        ;;
esac

repository_root=$(cd "$(dirname "$0")/.." && pwd)
archive_name="caf_${version#v}_${goos}_${goarch}"
work_directory=$(mktemp -d)
trap 'rm -rf "$work_directory"' EXIT
package_directory="$work_directory/$archive_name"
mkdir -p "$package_directory" "$output_directory"
output_directory=$(cd "$output_directory" && pwd)

executable=caf
if [[ $goos == windows ]]; then
    executable=caf.exe
fi

(
    cd "$repository_root"
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -o "$package_directory/$executable" ./cmd/caf
)
cp "$repository_root/LICENSE" "$package_directory/LICENSE"

if [[ $goos == windows ]]; then
    archive_path="$output_directory/$archive_name.zip"
    (
        cd "$work_directory"
        zip -q -r "$archive_path" "$archive_name"
    )
else
    archive_path="$output_directory/$archive_name.tar.gz"
    tar -C "$work_directory" -czf "$archive_path" "$archive_name"
fi

printf '%s\n' "$archive_path"
