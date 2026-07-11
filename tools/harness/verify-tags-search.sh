#!/usr/bin/env bash

set -euo pipefail
export OPENSPEC_TELEMETRY=0

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root"

require_command() {
	if ! command -v "$1" >/dev/null 2>&1; then
		echo "missing required command: $1" >&2
		exit 1
	fi
}

node_is_compatible() {
	"$1" -e 'const [major, minor] = process.versions.node.split(".").map(Number); if (major < 20 || (major === 20 && minor < 19)) process.exit(1)' >/dev/null 2>&1
}

ensure_compatible_node() {
	if command -v node >/dev/null 2>&1 && node_is_compatible "$(command -v node)"; then
		return
	fi

	local candidate
	for candidate in \
		"$HOME"/.nvm/versions/node/*/bin/node \
		"$HOME"/.volta/bin/node \
		"$HOME"/.local/share/mise/installs/node/*/bin/node \
		"$HOME"/.asdf/installs/nodejs/*/bin/node; do
		if [[ -x "$candidate" ]] && node_is_compatible "$candidate"; then
			export PATH="$(dirname "$candidate"):$PATH"
			return
		fi
	done

	echo "OpenSpec requires Node.js 20.19 or newer" >&2
	exit 1
}

ensure_poetry() {
	if command -v poetry >/dev/null 2>&1; then
		return
	fi

	local candidate
	for candidate in \
		"$HOME"/Library/Python/*/bin/poetry \
		"$HOME"/.local/bin/poetry \
		"$HOME"/.poetry/bin/poetry; do
		if [[ -x "$candidate" ]]; then
			export PATH="$(dirname "$candidate"):$PATH"
			return
		fi
	done

	echo "missing required command: poetry" >&2
	exit 1
}

ensure_compatible_node
ensure_poetry

require_command openspec
require_command git-lfs

if [[ "$(openspec --version)" != "1.6.0" ]]; then
	echo "expected OpenSpec 1.6.0" >&2
	exit 1
fi

openspec validate --all --strict
go test -tags 'sqlite sqlite_unlock_notify' ./models/repo -run '^TestFindReleasesOptions$' -count=1
make 'test-sqlite#TestViewTagsList'
make lint-templates
make fmt
git diff --check
