#!/usr/bin/env bash

set -euo pipefail

repository_root=$(cd "$(dirname "$0")/../.." && pwd)
test_directory=$(mktemp -d)
trap 'rm -rf "$test_directory"' EXIT

archive_path=$(
    "$repository_root/tools/create-release-archive.sh" \
        v0.0.0-test linux amd64 "$test_directory/dist"
)

expected_archive="$test_directory/dist/caf_0.0.0-test_linux_amd64.tar.gz"
if [[ $archive_path != "$expected_archive" || ! -f $archive_path ]]; then
    echo "Release archive was not created at $expected_archive" >&2
    exit 1
fi

tar -C "$test_directory" -xzf "$archive_path"
package_directory="$test_directory/caf_0.0.0-test_linux_amd64"
if [[ ! -x $package_directory/caf || ! -f $package_directory/LICENSE ]]; then
    echo "Release archive must contain the caf executable and LICENSE" >&2
    exit 1
fi

"$package_directory/caf" --help >/dev/null

windows_archive=$(
    "$repository_root/tools/create-release-archive.sh" \
        v0.0.0-test windows arm64 "$test_directory/dist"
)
if ! unzip -Z1 "$windows_archive" | grep -qx 'caf_0.0.0-test_windows_arm64/caf.exe'; then
    echo "Windows release archive must contain caf.exe" >&2
    exit 1
fi

if "$repository_root/tools/create-release-archive.sh" 'v0.0.0/unsafe' linux amd64 "$test_directory/dist" >/dev/null 2>&1; then
    echo "Release archive creation must reject an invalid version" >&2
    exit 1
fi

if "$repository_root/tools/create-release-archive.sh" v0.0.0 freebsd amd64 "$test_directory/dist" >/dev/null 2>&1; then
    echo "Release archive creation must reject an unsupported platform" >&2
    exit 1
fi
