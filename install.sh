#!/usr/bin/env bash

# This is based on k3d installation script: https://github.com/k3d-io/k3d/blob/main/install.sh

APP_NAME="leap"
REPO_URL="https://github.com/tensorleap/leap-cli"

: "${USE_SUDO:="true"}"
: "${BIN_DIR:="/usr/local/bin"}"

# initArch discovers the architecture for this system.
initArch() {
  ARCH=$(uname -m)
  case $ARCH in
    armv5*) ARCH="armv5";;
    armv6*) ARCH="armv6";;
    armv7*) ARCH="arm";;
    aarch64) ARCH="arm64";;
    x86) ARCH="386";;
    x86_64) ARCH="amd64";;
    i686) ARCH="386";;
    i386) ARCH="386";;
  esac
}

# initOS discovers the operating system for this system.
initOS() {
  OS=$(uname|tr '[:upper:]' '[:lower:]')

  case "$OS" in
    # Minimalist GNU for Windows
    mingw*)
      OS="windows"
      USE_SUDO="false"
      if [[ ! -d "$BIN_DIR" ]]; then
        # mingw bash that ships with Git for Windows doesn't have /usr/local/bin but ~/bin is first entry in the path
        mkdir -p ~/bin
        BIN_DIR=~/bin
      fi
      ;;
  esac
}

# runs the given command as root (detects if we are root already)
runAsRoot() {
  if [ $EUID -ne 0 ] && [ "$USE_SUDO" = "true" ]; then
    sudo "$@" || { SUDO_FAILED="true"; return 1; }
    return
  fi

  "$@"
}

# scurl invokes `curl` with secure defaults
scurl() {
  # - `--proto =https` requires that all URLs use HTTPS. Attempts to call http://
  #   URLs will fail.
  # - `--tlsv1.2` ensures that at least TLS v1.2 is used, disabling less secure
  #   prior TLS versions.
  # - `--fail` ensures that the command fails if HTTP response is not 2xx.
  # - `--show-error` causes curl to output error messages when it fails (when
  #   also invoked with -s|--silent).
  curl --proto "=https" --tlsv1.2 --fail --show-error "$@"
}

# verifySupported checks that the os/arch combination is supported for
# binary builds.
verifySupported() {
  local supported="linux-386\nlinux-amd64\nlinux-arm\nlinux-arm64\ndarwin-amd64\ndarwin-arm64"
  if ! echo "${supported}" | grep -q "${OS}-${ARCH}"; then
    echo "No prebuilt binary for ${OS}-${ARCH}."
    echo "To build from source, go to $REPO_URL"
    exit 1
  fi

  if ! type "curl" > /dev/null && ! type "wget" > /dev/null; then
    echo "Either curl or wget is required"
    exit 1
  fi
}

# checkInstalledVersion checks which version is installed and if it needs to be changed.
checkInstalledVersion() {
  local version
  if [[ -f "${BIN_DIR}/${APP_NAME}" ]]; then
    version=$(leap --version)
    if [[ "$version" == "$TAG" ]]; then
      echo "leap ${version} is already ${DESIRED_VERSION:-latest}"
      return 0
    else
      echo "leap ${TAG} is available. Changing from version ${version}."
      return 1
    fi
  else
    return 1
  fi
}

# checkTagProvided checks whether TAG has provided as an environment variable so we can skip checkLatestVersion.
checkTagProvided() {
  [[ -n "$TAG" ]]
}

# checkLatestVersion grabs the latest version string from the releases
checkLatestVersion() {
  local latest_release_url="$REPO_URL/releases/latest"
  if type "curl" > /dev/null; then
    TAG=$(scurl -Ls -o /dev/null -w "%{url_effective}" $latest_release_url | grep -oE "[^/]+$" )
  elif type "wget" > /dev/null; then
    TAG=$(wget $latest_release_url --server-response -O /dev/null 2>&1 | awk '/^\s*Location: /{DEST=$2} END{ print DEST}' | grep -oE "[^/]+$")
  fi
}

# downloadFile downloads the latest binary package and also the checksum
# for that binary.
downloadFile() {
  DIST_FILE="leap-$OS-$ARCH"
  DOWNLOAD_URL="$REPO_URL/releases/download/$TAG/$DIST_FILE"
  # if [[ "$OS" == "windows" ]]; then
  #   DOWNLOAD_URL=${DOWNLOAD_URL}.exe
  # fi
  TMP_ROOT="$(mktemp -dt leap-binary-XXXXXX)"
  TMP_FILE="$TMP_ROOT/$DIST_FILE"
  if type "curl" > /dev/null; then
    scurl -sL "$DOWNLOAD_URL" -o "$TMP_FILE"
  elif type "wget" > /dev/null; then
    wget -q -O "$TMP_FILE" "$DOWNLOAD_URL"
  fi
}

# installFile verifies the SHA256 for the file, then unpacks and
# installs it.
installFile() {
  echo "Preparing to install $APP_NAME into ${BIN_DIR}"
  # A bin dir that root has to create is for every user: create it, and any missing parent, as 755 whatever
  # umask root runs with (the chmod 755 below says where that umask comes from). An existing dir keeps its mode.
  # A non-root user with --no-sudo creates a dir of their own, and their umask decides.
  if [ $EUID -eq 0 ] || [ "$USE_SUDO" = "true" ]; then
    runAsRoot sh -c 'umask 022 && mkdir -p "$1"' sh "$BIN_DIR"
  else
    mkdir -p "$BIN_DIR"
  fi
  runAsRoot chmod +x "$TMP_FILE"
  # Stage the new binary inside $BIN_DIR itself, then rename it into place.
  # $TMPDIR can be a different filesystem than $BIN_DIR (e.g. a tmpfs-mounted
  # /tmp, common on several Linux distros), in which case `mv $TMP_FILE
  # $BIN_DIR/$APP_NAME` falls back to unlink-then-recreate and briefly leaves
  # $APP_NAME missing entirely -- a problem for concurrent installs/runs on a
  # shared multi-user machine. Renaming within $BIN_DIR is always a
  # same-filesystem, atomic operation: every reader/executor sees either the
  # complete old binary or the complete new one, never a partial or missing
  # file. It also always lands a fresh inode, avoiding the stale macOS
  # code-signature cache issue caused by overwriting an existing binary's
  # content in place. The pid suffix keeps concurrent installs (e.g. two
  # users on the same box) from colliding on the same staging path.
  local STAGED_FILE="$BIN_DIR/.${APP_NAME}.tmp.$$"
  runAsRoot cp "$TMP_FILE" "$STAGED_FILE"
  # cp creates the copy under the umask root runs with, and on a hardened host that is 027 or 077 (UMASK in
  # /etc/login.defs on Ubuntu, the caller's own umask on RHEL-family and macOS): a binary only root can run. Set the
  # mode on the staged file, before the rename, so $APP_NAME never appears with the wrong mode.
  runAsRoot chmod 755 "$STAGED_FILE"
  runAsRoot mv -f "$STAGED_FILE" "$BIN_DIR/$APP_NAME"
  echo "$APP_NAME installed into $BIN_DIR/$APP_NAME"
}

# prepareServerHost does the one-time root setup for a Tensorleap server while sudo is at hand, so a later
# `leap server install` (often run by an AI assistant, with no terminal for a sudo password) needs none.
# Only on Linux machines with docker or podman: a client-only laptop gets no tensorleap group or data dir.
prepareServerHost() {
  if [ "$OS" != "linux" ] || [ "$USE_SUDO" != "true" ] || { ! command -v docker &> /dev/null && ! command -v podman &> /dev/null; }; then
    return 0
  fi
  if ! $APP_NAME server --help 2> /dev/null | grep -qE '^[[:space:]]+prepare[[:space:]]'; then
    echo "Skipped the one-time server setup: this $APP_NAME version has no 'server prepare' command; leap server install will ask for sudo instead"
    return 0
  fi
  runAsRoot "$(command -v $APP_NAME)" server prepare ||
    echo "Skipped the one-time server setup; leap server install will ask for sudo instead (or run: sudo $(command -v $APP_NAME) server prepare)"
}

# fail_trap is executed if an error occurs.
fail_trap() {
  result=$?
  if [ "$result" != "0" ]; then
    # Track CLI installation failed
    trackEvent "cli_install_failed" "\"bin_dir\":\"$BIN_DIR\",\"use_sudo\":\"$USE_SUDO\",\"exit_code\":\"$result\""
    
    if [[ -n "$INPUT_ARGUMENTS" ]]; then
      echo "Failed to install $APP_NAME with the arguments provided: $INPUT_ARGUMENTS"
      help
    else
      echo "Failed to install $APP_NAME"
    fi
    if [ "${SUDO_FAILED:-}" = "true" ]; then
      echo -e "\tInstalling into $BIN_DIR needs sudo, which did not work here. To install for your user only, with no sudo, run:"
      echo -e "\tcurl -sL https://raw.githubusercontent.com/tensorleap/leap-cli/master/install.sh | BIN_DIR=~/.local/bin bash -s -- --no-sudo"
    fi
    echo -e "\tFor support, go to $REPO_URL."
  fi
  cleanup
  exit $result
}

# testVersion tests the installed client to make sure it is working.
testVersion() {
  if ! command -v $APP_NAME &> /dev/null; then
    # shellcheck disable=SC2016
    echo "$APP_NAME not found. Is $BIN_DIR on your "'$PATH?'
    exit 1
  fi
}

printNextStep() {
  echo
  if [ "${BIN_DIR_OFF_PATH:-}" = "true" ]; then
    echo "$BIN_DIR is not on your PATH. Add it, in this terminal and in your shell profile:"
    echo -e "\texport PATH=\"$BIN_DIR:\$PATH\""
  fi
  echo "Next, connect your AI assistant to Tensorleap: $APP_NAME mcp config"
}

# help provides possible cli installation arguments
help () {
  echo "Accepted cli arguments are:"
  echo -e "\t[--help|-h ] ->> prints this help"
  echo -e "\t[--no-sudo]  ->> install without sudo"
}

# getDeviceID retrieves or generates a persistent device ID
getDeviceID() {
  local device_id_file="$HOME/.tensorleap/device_id"
  
  # Create .tensorleap directory if it doesn't exist
  mkdir -p "$(dirname "$device_id_file")"
  
  # Try to read existing device ID
  if [[ -f "$device_id_file" ]] && [[ -s "$device_id_file" ]]; then
    cat "$device_id_file"
    return
  fi
  
  # Generate new device ID
  local device_id
  if command -v openssl >/dev/null 2>&1; then
    # Use openssl to generate random hex string
    device_id=$(openssl rand -hex 16)
  elif command -v od >/dev/null 2>&1; then
    # Fallback to od for random generation
    device_id=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n' | tr '[:upper:]' '[:lower:]')
  else
    # Last resort: timestamp-based ID
    device_id="device_$(date +%s%N)"
  fi
  
  # Save the device ID
  echo "$device_id" > "$device_id_file" 2>/dev/null || true
  
  echo "$device_id"
}

# trackEvent sends an analytics event to track CLI installation
trackEvent() {
  local event_type="$1"
  local properties="$2"
  
  # Only track if curl is available and we're not in a test environment
  if type "curl" > /dev/null && [[ -z "${TESTING:-}" ]]; then
    # Detect AWS environment
    local aws_env="false"
    if [[ -n "${AWS_EXECUTION_ENV:-}" ]] || [[ -f "/sys/hypervisor/uuid" ]] || [[ -f "/var/lib/cloud/instance" ]]; then
      aws_env="true"
    fi
    
    # Get device ID and current username
    local device_id
    local current_user
    device_id=$(getDeviceID)
    current_user=$(whoami 2>/dev/null || echo 'unknown')
    
    # Prepare the event data
    local event_data
    event_data="{\"event\":\"$event_type\",\"properties\":{\"token\":\"0c1710c9656bbfb1056bb46093e23ca1\",\"time\":$(date +%s),\"os\":\"$(uname | tr '[:upper:]' '[:lower:]')\",\"arch\":\"$(uname -m)\",\"timestamp\":\"$(date -u +%Y-%m-%dT%H:%M:%SZ)\",\"\$device_id\":\"$device_id\",\"distinct_id\":\"$device_id\",\"whoami\":\"$current_user\",\"aws_environment\":\"$aws_env\",\"tracking_version\":1,\"service\":\"leap-cli\""
    
    # Add custom properties if provided
    if [[ -n "$properties" ]]; then
      event_data="$event_data,$properties"
    fi
    
    event_data="$event_data}}"
    
    # Send the event to Mixpanel (non-blocking). URL-encoded, as the CLI sends it: plain -d sends a "+"
    # (in base64 or an email) as is, and a form decoder reads it as a space
    curl -s -X POST "https://api.mixpanel.com/track" \
      --data-urlencode "data=$event_data" \
      --max-time 5 \
      --connect-timeout 3 \
      >/dev/null 2>&1 &
  fi
}

# cleanup temporary files
cleanup() {
  if [[ -d "${TMP_ROOT:-}" ]]; then
    rm -rf "$TMP_ROOT"
  fi
}

# Execution

#Stop execution on any error
trap "fail_trap" EXIT
set -e

# Parsing input arguments (if any)
# TODO: fix this shellcheck instead of disabling it
# shellcheck disable=SC2124
export INPUT_ARGUMENTS="${@}"
set -u
while [[ $# -gt 0 ]]; do
  case $1 in
    '--no-sudo')
       USE_SUDO="false"
       ;;
    '--help'|-h)
       help
       exit 0
       ;;
    *) exit 1
       ;;
  esac
  shift
done
set +u

initArch
initOS
verifySupported

# A per-user BIN_DIR (~/.local/bin on a new account) is often not on PATH yet: find leap there for the rest
# of this run, and say at the end how to keep it.
if [[ ":$PATH:" != *":$BIN_DIR:"* ]]; then
  PATH="$BIN_DIR:$PATH"
  BIN_DIR_OFF_PATH="true"
fi

# Track CLI installation started
trackEvent "cli_install_started" "\"bin_dir\":\"$BIN_DIR\",\"use_sudo\":\"$USE_SUDO\""

checkTagProvided || checkLatestVersion
if ! checkInstalledVersion; then
  downloadFile
  installFile
fi
testVersion
prepareServerHost

# Track CLI installation success
trackEvent "cli_install_success" "\"bin_dir\":\"$BIN_DIR\",\"use_sudo\":\"$USE_SUDO\""

cleanup

leap -h
printNextStep
