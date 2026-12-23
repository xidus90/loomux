# shellcheck shell=bash
# Prints twice its argument.
twice() {
	echo "$(($1 * 2))"
}
