#!/bin/sh
# Installs the runtime and the addons of one compatibility entry:
#   ci/compat-setup.sh <loomux binary> <entry key> <root>
# Godot lands in <root>/godot (and GODOT_BIN is exported to later steps), each
# addon's own folder in <root>/addons/<Name>, Python and C++'s clang-tidy,
# clang-format and gcovr through uv, Maven for Java in <root>/apache-maven-*
# (its bin goes onto the PATH of later steps), the Rust toolchain through
# rustup, Bash from its source into <root>/bash with bats and shellcheck. Go, .NET, the JDK, PHP with Composer, Node and cargo-llvm-cov are
# set up by the workflow, which rebuilds loomux with the Go when
# rebuild=true: a Go above the toolchain of go.mod is one loomux was never
# built with. The description is the JSON of `dev compat run --describe`; it
# is flat and written by loomux, so sed reads it without a JSON tool.
set -eu
bin=${1:?usage: ci/compat-setup.sh <loomux binary> <entry key> <root>}
key=${2:?entry key}
root=${3:?root}
mkdir -p "$root"
os=${RUNNER_OS:-Linux}

# PROBE, the JSON of an entry that is not in the list, is described and run
# in place of the key.
if [ -n "${PROBE:-}" ]; then
	printf '%s' "$PROBE" >"$root/probe.json"
	desc=$("$bin" dev compat run --entry-json "$root/probe.json" --describe)
else
	desc=$("$bin" dev compat run "$key" --describe)
fi
field() { printf '%s\n' "$1" | sed -n "s/.*\"$2\":\"\([^\"]*\)\".*/\1/p" | head -n 1; }
runtime=$(field "$desc" runtime)
version=$(field "$desc" version)
install=$(field "$desc" install)

# above_toolchain tells whether major.minor $1 lies above the toolchain of
# go.mod (its go line when it names none).
above_toolchain() {
	mod=$(dirname "$0")/../go.mod
	tc=$(sed -n 's/^toolchain go//p' "$mod")
	[ -n "$tc" ] || tc=$(sed -n 's/^go //p' "$mod")
	awk -v a="$1" -v b="$tc" 'BEGIN {
		split(a, x, "."); split(b, y, ".")
		exit !(x[1] + 0 > y[1] + 0 || (x[1] + 0 == y[1] + 0 && x[2] + 0 > y[2] + 0))
	}'
}
rebuild=false
if [ "$runtime" = go ] && above_toolchain "$version"; then
	rebuild=true
fi
if [ -n "${GITHUB_OUTPUT:-}" ]; then
	printf '%s\n' "runtime=$runtime" "version=$version" "install=$install" "rebuild=$rebuild" >>"$GITHUB_OUTPUT"
fi

unzip_to() {
	if command -v unzip >/dev/null 2>&1; then
		unzip -q -o "$1" -d "$2"
	else
		# Git Bash ships no unzip.
		powershell -NoProfile -Command "Expand-Archive -Force -LiteralPath '$(cygpath -w "$1")' -DestinationPath '$(cygpath -w "$2")'"
	fi
}

# first prints the first of its arguments that exists, so that a glob without
# a match comes out empty.
first() {
	for f in "$@"; do
		if [ -e "$f" ]; then
			echo "$f"
			return
		fi
	done
}

install_godot() {
	# godot-builds tags a pre-release bare ("4.8-beta2"), a release -stable.
	tag=$install
	[ "$install" != "$version" ] || tag=${version}-stable
	base=https://github.com/godotengine/godot-builds/releases/download/$tag
	case $os in
	Windows) asset=Godot_v${tag}_win64.exe.zip ;;
	*) case $version in
		3.*) asset=Godot_v${tag}_linux_headless.64.zip ;;
		*) asset=Godot_v${tag}_linux.x86_64.zip ;;
		esac ;;
	esac
	dl=$root/dl
	mkdir -p "$dl" "$root/godot"
	curl -fsSL --retry 3 -o "$dl/$asset" "$base/$asset"
	curl -fsSL --retry 3 -o "$dl/SHA512-SUMS.txt" "$base/SHA512-SUMS.txt"
	(cd "$dl" && grep -F "  $asset" SHA512-SUMS.txt | sha512sum -c -)
	unzip_to "$dl/$asset" "$root/godot"
	if [ "$os" = Windows ]; then
		# The console build when the zip has one; the plain one otherwise.
		exe=$(first "$root"/godot/*_console.exe)
		[ -n "$exe" ] || exe=$(first "$root"/godot/*.exe)
	else
		exe=$(first "$root"/godot/Godot_v*)
		chmod +x "$exe"
	fi
	[ -n "$exe" ] || { echo "compat-setup: no Godot binary in $root/godot" >&2; exit 1; }
	echo "godot: $exe"
	if [ -n "${GITHUB_ENV:-}" ]; then
		echo "GODOT_BIN=$exe" >>"$GITHUB_ENV"
	fi
}

install_addon() {
	name=$(field "$1" name)
	repo=$(field "$1" repo)
	tag=$(field "$1" tag)
	dir=$(field "$1" dir)
	asset=$(field "$1" asset)
	src=$root/src/$name
	rm -rf "$src" "$root/addons/$name"
	mkdir -p "$root/src" "$root/addons"
	if [ -n "$asset" ]; then
		# The repository holds no built addon, its release does.
		mkdir -p "$src"
		curl -fsSL --retry 3 -o "$root/src/$asset" "$repo/releases/download/$tag/$asset"
		unzip_to "$root/src/$asset" "$src"
	else
		git clone -q --depth 1 --branch "$tag" "$repo" "$src"
	fi
	cp -R "$src/$dir" "$root/addons/$name"
	link_libraries "$root/addons/$name"
	echo "addon: $name $tag"
}

# link_libraries gives each library a .gdextension file of the addon names
# but the addon ships only under a lib prefix a copy under the named file:
# NanoCoverage 0.1.1 builds lib*.so and lib*.dylib and names them without it,
# so Godot on Linux and macOS loads no extension.
link_libraries() {
	for ext in "$1"/*.gdextension; do
		[ -e "$ext" ] || continue
		sed -n 's|^[^#=]*= *"res://.*/\([^/"]*\)"[[:space:]]*$|\1|p' "$ext" | while IFS= read -r lib; do
			for have in "$1"/*/"lib$lib"; do
				want=$(dirname "$have")/$lib
				if [ -e "$have" ] && [ ! -e "$want" ]; then
					cp "$have" "$want"
					echo "addon: $lib copied from lib$lib"
				fi
			done
		done
	done
}

case $runtime in
godot)
	install_godot
	printf '%s\n' "$desc" | grep -o '{"name":[^}]*}' | while IFS= read -r addon; do
		install_addon "$addon"
	done
	# The suite of godot4-rust builds the crate that is the project's
	# GDExtension, so its Godot job needs a compiler as well: the channel the
	# crate's rust-toolchain.toml names, which rustup picks for its cargo.
	if [ "${key##*/}" = godot4-rust ]; then
		channel=$(sed -n 's/^channel *= *"\([^"]*\)".*/\1/p' "$(dirname "$0")/../internal/compat/testdata/godot4-rust/rust/rust-toolchain.toml")
		[ -n "$channel" ] || { echo "compat-setup: no channel in the rust-toolchain.toml of godot4-rust" >&2; exit 1; }
		rustup toolchain install "$channel" --profile minimal --no-self-update
	fi
	;;
rust)
	# rustup comes with the GitHub-hosted runners; a self-hosted one needs
	# it. $install is the version ("1.100", the newest patch release of it)
	# or "beta"; the run selects the toolchain through RUSTUP_TOOLCHAIN.
	# clippy and rustfmt are the lint lane, llvm-tools-preview the coverage
	# lane's; cargo-llvm-cov comes from the workflow.
	rustup toolchain install "$install" --profile minimal --no-self-update \
		--component clippy --component rustfmt --component llvm-tools-preview
	;;
python) uv python install "$install" ;;
# uvx fetches sqlfluff at the version the run pins.
go | dotnet | php | node | sqlfluff) ;;
cpp)
	# CMake and GCC are the runner's. The wheels bring clang-tidy pinned and
	# without root, its run-clang-tidy as run-clang-tidy.py: the preset calls
	# the name LLVM and the distributions install, so it gets a link.
	if [ "$os" != Linux ]; then
		echo "compat-setup: C++ runs on Linux only (internal/compat/matrix.go)" >&2
		exit 1
	fi
	uv tool install clang-tidy==23.1.4
	ln -sf run-clang-tidy.py "$(uv tool dir --bin)/run-clang-tidy"
	uv tool install clang-format==23.1.5
	uv tool install gcovr==8.8
	if [ -n "${GITHUB_PATH:-}" ]; then
		uv tool dir --bin >>"$GITHUB_PATH"
	fi
	;;
bash)
	# GNU publishes Bash as source alone; $install names the archive of a
	# pre-release too. The checksum holds for the listed version, a probe's
	# is not known yet. bats runs on the first bash of the PATH, so the built
	# one goes there.
	if [ "$os" != Linux ]; then
		echo "compat-setup: Bash runs on Linux only (internal/compat/matrix.go)" >&2
		exit 1
	fi
	tar=bash-$install.tar.gz
	mkdir -p "$root/dl"
	curl -fsSL --retry 3 -o "$root/dl/$tar" "https://ftp.gnu.org/gnu/bash/$tar"
	if [ "$install" = 5.3 ]; then
		(cd "$root/dl" && echo "0d5cd86965f869a26cf64f4b71be7b96f90a3ba8b3d74e27e8e9d9d5550f31ba  $tar" | sha256sum -c -)
	fi
	tar -xzf "$root/dl/$tar" -C "$root/dl"
	(
		cd "$root/dl/bash-$install"
		./configure --prefix="$root/bash" --without-bash-malloc >build.log 2>&1 && make -j4 install >>build.log 2>&1
	) || { tail -n 40 "$root/dl/bash-$install/build.log" >&2; exit 1; }
	"$root/bash/bin/bash" --version | head -n 1
	rm -rf "$root/dl/bats"
	git clone -q --depth 1 --branch v1.14.0 https://github.com/bats-core/bats-core "$root/dl/bats"
	"$root/bash/bin/bash" "$root/dl/bats/install.sh" "$root/bash"
	uv tool install shellcheck-py==0.12.0.1
	if [ -n "${GITHUB_PATH:-}" ]; then
		uv tool dir --bin >>"$GITHUB_PATH"
		echo "$root/bash/bin" >>"$GITHUB_PATH"
	fi
	;;
java)
	# The workflow installs the JDK, a Gradle fixture its own wrapper. Maven
	# comes from here, pinned and checked, on every system: windows-latest
	# carries 3.9.16, ubuntu-latest 3.10.0, a self-hosted runner whatever it
	# has.
	mvn_version=3.10.0
	mvn_sha512=22d31676d5b92ed53308c19ecded3245d0efd0cddfec51ec7bab62f4f13ad70ddddceff8e62940e0e8e2421f3cde8106737f4becec0aa034ffeff2a754e88337
	zip=apache-maven-$mvn_version-bin.zip
	mkdir -p "$root/dl"
	curl -fsSL --retry 3 -o "$root/dl/$zip" "https://repo1.maven.org/maven2/org/apache/maven/apache-maven/$mvn_version/$zip"
	(cd "$root/dl" && echo "$mvn_sha512  $zip" | sha512sum -c -)
	unzip_to "$root/dl/$zip" "$root"
	mvn_bin=$root/apache-maven-$mvn_version/bin
	echo "maven: $mvn_bin"
	if [ -n "${GITHUB_PATH:-}" ]; then
		[ "$os" != Windows ] || mvn_bin=$(cygpath -w "$mvn_bin")
		echo "$mvn_bin" >>"$GITHUB_PATH"
	fi
	;;
*)
	echo "compat-setup: no setup for runtime $runtime" >&2
	exit 1
	;;
esac
