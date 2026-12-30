#!/bin/sh
# Installs Cenote on macOS and Linux, or updates it:
#
#   curl -fsSL https://raw.githubusercontent.com/rjamador/cenote/main/install.sh | sh
#
# Optional variables: CENOTE_VERSION (such as v0.1.0; the latest by default),
# CENOTE_INSTALL_DIR (~/.local/bin by default) and CENOTE_URL (where the files of
# the release are, for tests).
set -eu

fail() {
  echo "cenote: $1" >&2
  exit 1
}

# All the work is in a function that is called at the end, so that a download
# that was cut in half does nothing.
main() {
  case $(uname -s) in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) fail "there is no program for $(uname -s)" ;;
  esac
  case $(uname -m) in
    arm64 | aarch64) arch=arm64 ;;
    x86_64 | amd64) arch=amd64 ;;
    *) fail "there is no program for $(uname -m)" ;;
  esac
  # A terminal that runs under Rosetta says x86_64 on an Apple chip.
  if [ "$os" = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = 1 ]; then arch=arm64; fi

  releases=https://github.com/rjamador/cenote/releases
  if [ -n "${CENOTE_URL:-}" ]; then
    url=$CENOTE_URL
  elif [ -n "${CENOTE_VERSION:-}" ]; then
    url=$releases/download/$CENOTE_VERSION
  else
    url=$releases/latest/download
  fi
  file=cenote_${os}_${arch}.tar.gz
  dir=${CENOTE_INSTALL_DIR:-$HOME/.local/bin}

  tmp=$(mktemp -d "${TMPDIR:-/tmp}/cenote.XXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  echo "Downloading $file"
  curl -fsSL -o "$tmp/$file" "$url/$file" || fail "could not download $url/$file"
  curl -fsSL -o "$tmp/checksums.txt" "$url/checksums.txt" || fail "could not download the checksums"
  grep " [ *]\{0,1\}$file\$" "$tmp/checksums.txt" >"$tmp/checksum" || fail "$file has no checksum"
  if command -v sha256sum >/dev/null; then check="sha256sum -c"; else check="shasum -a 256 -c"; fi
  (cd "$tmp" && $check checksum >/dev/null 2>&1) || fail "$file is damaged: its checksum is not the expected one"

  tar -xzf "$tmp/$file" -C "$tmp" cenote
  mkdir -p "$dir"
  # Moved into place in one step: a program that is running is not touched.
  cp "$tmp/cenote" "$dir/.cenote.new"
  chmod 755 "$dir/.cenote.new"
  mv -f "$dir/.cenote.new" "$dir/cenote"
  echo "Installed $("$dir/cenote" version) in $dir"

  case ":$PATH:" in
    *":$dir:"*)
      found=$(command -v cenote || true)
      if [ "$found" != "$dir/cenote" ]; then
        echo "Careful: your terminal finds another one first, $found. Delete it to use this one."
      fi
      echo "Next: cenote setup"
      ;;
    *) add_to_path ;;
  esac
}

# add_to_path makes new terminals find the program.
add_to_path() {
  line="export PATH=\"$dir:\$PATH\""
  case $(basename "${SHELL:-sh}") in
    zsh) profile=${ZDOTDIR:-$HOME}/.zshrc ;;
    bash)
      profile=$HOME/.bashrc
      if [ "$os" = darwin ]; then
        profile=$HOME/.bash_profile
        # A new .bash_profile would hide this one.
        if [ ! -e "$profile" ] && [ -e "$HOME/.profile" ]; then profile=$HOME/.profile; fi
      fi
      ;;
    fish)
      profile=${XDG_CONFIG_HOME:-$HOME/.config}/fish/conf.d/cenote.fish
      line="fish_add_path --path \"$dir\""
      mkdir -p "$(dirname "$profile")"
      ;;
    *) profile=$HOME/.profile ;;
  esac
  if ! grep -qsF "$line" "$profile"; then
    printf '\n# Cenote\n%s\n' "$line" >>"$profile" || fail "could not write $profile. Add this line to it: $line"
    echo "Added $dir to your PATH, in $profile"
  fi
  echo "Next: open a new terminal and run: cenote setup"
}

main
