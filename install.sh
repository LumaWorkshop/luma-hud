#!/bin/sh
# Installs Luma HUD: downloads a release of luma-hud for this machine, checks
# it against the release's checksums, puts it in ~/.local/bin with hud beside
# it, and makes it Claude Code's status line.
#
#   curl -fsSL https://github.com/LumaWorkshop/luma-hud/releases/latest/download/install.sh | sh
#
# LUMA_HUD_VERSION=v0.1.2 installs that version instead of the latest. Run it
# again to update. See docs/setup.md and docs/design/research-installer.md.
#
# Everything is inside main, called on the last line, so a download cut short
# runs nothing.

set -eu

releases=https://github.com/LumaWorkshop/luma-hud/releases

# fail prints a refusal to standard error and exits: a heading, its details,
# then a blank line and what to do.
fail() {
	printf '%s\n' "$@" >&2
	exit 1
}

# shown replaces the home folder with ~ in a path.
shown() {
	# shellcheck disable=SC2088 # a ~ to read, not to expand
	case $1 in
	"$HOME"/*) printf '~/%s' "${1#"$HOME"/}" ;;
	*) printf '%s' "$1" ;;
	esac
}

platform() {
	case $(uname -s) in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	*) fail "Luma HUD does not run on $(uname -s) yet" "  releases are built for macOS and Linux" ;;
	esac
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) fail "Luma HUD does not run on $(uname -m) yet" "  releases are built for arm64 and amd64" ;;
	esac
	# A shell under Rosetta reports x86_64 on Apple silicon; take the native build.
	if [ "$os" = darwin ] && [ "$arch" = amd64 ] &&
		[ "$(sysctl -n sysctl.proc_translated 2>/dev/null)" = 1 ]; then
		arch=arm64
	fi
}

# latest prints the newest release's tag, from where releases/latest redirects.
latest() {
	url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") ||
		fail "Cannot reach GitHub" "  looked for the latest release at $releases/latest" "" \
			"Check the connection, then run the installer again."
	tag=${url##*/}
	case $tag in
	v*) printf '%s' "$tag" ;;
	*) fail "No release of Luma HUD found" "  $releases/latest led to $url" ;;
	esac
}

# sha256 prints a file's SHA-256, with whichever tool this system has.
sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		fail "Cannot check the download" "  neither sha256sum nor shasum is installed"
	fi
}

main() {
	command -v curl >/dev/null 2>&1 || fail "Cannot download Luma HUD" "  curl is not installed"
	platform

	version=${LUMA_HUD_VERSION:-}
	case $version in
	'') version=$(latest) ;;
	v*) ;;
	*) version=v$version ;;
	esac

	bin=$HOME/.local/bin
	dest=$bin/luma-hud
	if [ -L "$dest" ]; then
		fail "$(shown "$dest") is a link, not a release" "  it points to $(readlink "$dest")" "" \
			"It is likely a build of your own. Remove the link to install a release instead."
	fi

	archive=luma-hud_${version#v}_${os}_${arch}.tar.gz
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	err=$(curl -fsSL -o "$tmp/$archive" "$releases/download/$version/$archive" 2>&1) ||
		fail "No luma-hud $version for $os $arch" "  $releases/download/$version/$archive" "  $err" "" \
			"See the versions released at:" "  $releases"
	err=$(curl -fsSL -o "$tmp/checksums.txt" "$releases/download/$version/checksums.txt" 2>&1) ||
		fail "Cannot check luma-hud $version" "  no checksums.txt in the release" "  $err"

	want=$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")
	got=$(sha256 "$tmp/$archive")
	if [ -z "$want" ] || [ "$want" != "$got" ]; then
		fail "The download does not match its checksum, so it was not installed" \
			"  $archive" "  expected ${want:-no entry in checksums.txt}" "  got      $got" "" \
			"Run the installer again. If it fails the same way, report it at:" \
			"  https://github.com/LumaWorkshop/luma-hud/issues"
	fi
	tar -xzf "$tmp/$archive" -C "$tmp" luma-hud

	previous=
	if [ -x "$dest" ]; then
		previous=$("$dest" --version 2>/dev/null | awk '{ print $NF }') || previous=
	fi
	mkdir -p "$bin"
	# Copy beside it, then rename over it, so a running luma-hud is never
	# half-written.
	cp "$tmp/luma-hud" "$dest.new"
	chmod 755 "$dest.new"
	mv -f "$dest.new" "$dest"

	echo "Installed luma-hud $version"
	echo "  in $(shown "$dest")"
	if [ -n "$previous" ] && [ "$previous" != "$version" ]; then
		echo "  replaced $previous"
	fi
	echo "  checked against checksums.txt"

	# hud is the name to type (ADR-0005), unless something else has it.
	hud=$bin/hud
	if [ -L "$hud" ] && [ "$(readlink "$hud")" = luma-hud ]; then
		echo "  hud links to it"
	elif [ -e "$hud" ] || [ -L "$hud" ]; then
		echo "  hud skipped: $(shown "$hud") is something else"
	elif other=$(command -v hud 2>/dev/null) && [ -n "$other" ]; then
		echo "  hud skipped: $(shown "$other") already has the name"
	else
		ln -s luma-hud "$hud"
		echo "  hud links to it"
	fi

	case :$PATH: in
	*:"$bin":*)
		found=$(command -v luma-hud 2>/dev/null || true)
		if [ -n "$found" ] && [ "$found" != "$dest" ]; then
			printf '\nAnother luma-hud comes first on PATH: %s\nRemove it, or put %s earlier on PATH.\n' \
				"$(shown "$found")" "$(shown "$bin")"
		fi
		;;
	*)
		# shellcheck disable=SC2016 # printed for people to copy, unexpanded
		printf '\n%s is not on PATH. Add it in your shell profile with:\n  export PATH="$HOME/.local/bin:$PATH"\n' \
			"$(shown "$bin")"
		;;
	esac

	echo
	"$dest" install
}

main "$@"
