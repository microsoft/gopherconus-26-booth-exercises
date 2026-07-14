#!/usr/bin/env sh

set -eu

if [ "$#" -ne 0 ]; then
	printf 'Usage: %s\n' "$0" >&2
	exit 1
fi

repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root"

printf 'This will discard all tracked changes and untracked files in this repository. Continue? [y/N] '
read -r response

if [ "$response" != "y" ] && [ "$response" != "yes" ]; then
	printf 'Cleanup cancelled.\n'
	exit 0
fi

git restore --staged --worktree -- .
git clean -fd
