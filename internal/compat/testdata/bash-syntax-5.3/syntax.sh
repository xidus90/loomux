#!/usr/bin/env bash
# What Bash 5.3 brought: command substitution without a subshell, printing
# its output or handing over REPLY, and source with a search path of its own.
source ./lib.sh
source -p ./plugins extra.sh

now() {
	echo "${ stamp; }"
}

ask() {
	local n=${| answer; }
	echo "$n"
}

nested() {
	echo "${ echo "${ stamp; }"; }"
	after
}

after() {
	:
}
