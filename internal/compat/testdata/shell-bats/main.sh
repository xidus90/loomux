#!/usr/bin/env bash
# Prints twice its argument.
set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib/calc.sh"

main() {
	twice "$1"
}

main "${1:-1}"
