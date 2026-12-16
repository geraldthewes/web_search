#!/usr/bin/env bash
#
# install.sh — Install the web_search command-line client.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/geraldthewes/web_search/main/install.sh | bash
#
# Requires: golang (go) on PATH, version >= 1.26.
#
set -euo pipefail

MODULE="github.com/geraldthewes/web_search"
BINARY="web_search"
MIN_GO_VERSION="1.26"

# --- helpers ----------------------------------------------------------------

fail() {
    echo "error: $*" >&2
    exit 1
}

# --- golang requirement -----------------------------------------------------

if ! command -v go >/dev/null 2>&1; then
    fail "golang is not installed. Install go (https://go.dev/dl/) and re-run this script."
fi

# `go version` prints: go version go1.26.3 linux/amd64
# The word "go" appears twice; pick the token that looks like go<version>.
go_version=""
go_version_full="$(go version)" || fail "could not determine go version"
for token in $go_version_full; do
    case "$token" in
        go[0-9]*) go_version="${token#go}"; break ;;
    esac
done
[ -n "$go_version" ] || fail "could not parse go version from: $go_version_full"

# Compare major.minor against the minimum required by go.mod.
IFS='.' read -r go_major go_minor _ <<< "$go_version"
IFS='.' read -r min_major min_minor _ <<< "$MIN_GO_VERSION"

if [ "$go_major" -lt "$min_major" ] \
   || { [ "$go_major" -eq "$min_major" ] && [ "$go_minor" -lt "$min_minor" ]; }; then
    fail "go $go_version is installed, but web_search requires go >= $MIN_GO_VERSION."
fi

# --- install ----------------------------------------------------------------

echo "Installing $BINARY from $MODULE@latest ..."
go install "$MODULE@latest"

# Locate the binary: respect GOBIN if set, otherwise $GOPATH/bin.
if [ -n "${GOBIN:-}" ]; then
    bindir="$GOBIN"
else
    bindir="$(go env GOPATH)/bin"
fi

if [ ! -x "$bindir/$BINARY" ]; then
    fail "install succeeded but $bindir/$BINARY was not found."
fi

echo "Installed $BINARY to $bindir/$BINARY"
echo
"$bindir/$BINARY" --version
echo
echo "Make sure $bindir is on your PATH, then run:"
echo "  $BINARY \"What is the capital of France\""
echo "  $BINARY -f json \"golang channels\""
