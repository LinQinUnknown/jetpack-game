#!/bin/sh
# Usage: ./build_itch.sh [--skip-tests] <version>
set -eu
cd "$(dirname "$0")"
go run ./tools/itchpack "$@"
