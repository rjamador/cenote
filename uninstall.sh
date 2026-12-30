#!/bin/sh
# Finds Cenote on macOS or Linux and runs "cenote uninstall", which does all the
# work and needs no network. This is only for when the terminal does not find it:
#
#   curl -fsSL https://raw.githubusercontent.com/rjamador/cenote/main/uninstall.sh | sh
set -eu

main() {
  for program in "${CENOTE_INSTALL_DIR:-$HOME/.local/bin}/cenote" "$(command -v cenote || true)" "${GOBIN:-${GOPATH:-$HOME/go}/bin}/cenote"; do
    if [ -x "$program" ]; then
      # This script can come through the standard input: the answers do not.
      if [ ! -t 0 ] && (: </dev/tty) 2>/dev/null; then exec "$program" uninstall "$@" </dev/tty; fi
      exec "$program" uninstall "$@"
    fi
  done
  echo "cenote: the program was not found" >&2
  exit 1
}

main "$@"
