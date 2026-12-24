#!/usr/bin/env bats

load ../lib/calc.sh

# ${ command; } is new in Bash 5.3: an older bash runs no test here.
@test "doubles a value" {
	result=${ twice 2; }
	[ "$result" = 4 ]
}

@test "the script doubles its argument" {
	run bash "$BATS_TEST_DIRNAME/../main.sh" 3
	[ "$output" = 6 ]
}
