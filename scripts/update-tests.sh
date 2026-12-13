#!/bin/sh
# Copies the official KDL test suites and example documents from
# https://github.com/kdl-org/kdl into integration_tests/testdata/kdl-org,
# replacing what is there, and records the commits they came from in SOURCE.
#
#   scripts/update-tests.sh [v2-ref] [v1-ref]
#
# The defaults are the tips of main (version 2) and release/v1 (version 1).
# After an update, run the tests and review the diff: a new or changed case
# that fails is either a bug here or a change in the specification.
set -eu
v2_ref="${1:-origin/main}"
v1_ref="${2:-origin/release/v1}"
dest="$(cd "$(dirname "$0")/.." && pwd)/integration_tests/testdata/kdl-org"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
git clone --quiet https://github.com/kdl-org/kdl "$tmp/kdl"
v2_commit="$(git -C "$tmp/kdl" rev-parse "$v2_ref^{commit}")"
v1_commit="$(git -C "$tmp/kdl" rev-parse "$v1_ref^{commit}")"
rm -rf "$dest"
for v in v1 v2; do
    eval "commit=\$${v}_commit"
    mkdir -p "$dest/$v/examples"
    git -C "$tmp/kdl" archive "$commit" tests/test_cases | tar -x -C "$dest/$v" --strip-components=2
    git -C "$tmp/kdl" archive "$commit" examples | tar -x -C "$dest/$v/examples" --strip-components=1
done
git -C "$tmp/kdl" show "$v2_commit:LICENSE.md" > "$dest/LICENSE.md"
cat > "$dest/SOURCE" <<END
repository https://github.com/kdl-org/kdl
v2 $v2_commit
v1 $v1_commit
END
cat > "$dest/README.md" <<'END'
# Official KDL test suites

These files are copied, unchanged, from
[kdl-org/kdl](https://github.com/kdl-org/kdl) at the commits named in
[SOURCE](SOURCE): `tests/test_cases` and `examples`, for each version of the
language. They are the work of the KDL contributors and are licensed under
[CC BY-SA 4.0](LICENSE.md). That license covers this directory only.

Do not edit them here. `scripts/update-tests.sh` replaces the whole
directory from upstream.
END
echo "updated $dest"
cat "$dest/SOURCE"
