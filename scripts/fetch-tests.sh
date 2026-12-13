#!/bin/sh
# Fetches the official KDL test suites into testdata/kdl-org, which git
# ignores. The suites are licensed CC BY-SA 4.0 and are not copied into
# this repository. Version 2 comes from the pinned commit of main, and
# version 1 from the pinned commit of the release/v1 branch.
set -eu
V2_COMMIT=89c1087d5e7f530de328f18b6a0fad54ca8ea227
V1_COMMIT=ef93a6b10c4e16d94194280bb6687661d7024476
dest="$(cd "$(dirname "$0")/.." && pwd)/testdata/kdl-org"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
git clone --quiet https://github.com/kdl-org/kdl "$tmp/kdl"
rm -rf "$dest"
mkdir -p "$dest/v1" "$dest/v2"
git -C "$tmp/kdl" archive "$V2_COMMIT" tests/test_cases | tar -x -C "$dest/v2" --strip-components=2
git -C "$tmp/kdl" archive "$V1_COMMIT" tests/test_cases | tar -x -C "$dest/v1" --strip-components=2
echo "fetched into $dest"
