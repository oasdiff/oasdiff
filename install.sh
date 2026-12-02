#!/bin/sh
set -e

# Adapted from https://raw.githubusercontent.com/railwayapp/cli/master/install.sh
#
# oasdiff
# https://github.com/oasdiff/oasdiff


INSTALL_DIR=${INSTALL_DIR:-"/usr/local/bin"}
BINARY_NAME=${BINARY_NAME:-"oasdiff"}

REPO_NAME="oasdiff/oasdiff"
ISSUE_URL="https://github.com/oasdiff/oasdiff/issues/new"

get_latest_release() {
  download "https://api.github.com/repos/$1/releases/latest" | # Get latest release from GitHub api
    grep '"tag_name":' |                                            # Get tag line
    sed -E 's/.*"([^"]+)".*/\1/'                                    # Pluck JSON value
}

get_asset_name() {
  echo "oasdiff_$1_$2_$3.tar.gz"
}

get_download_url() {
  local asset_name
  asset_name=$(get_asset_name "$1" "$2" "$3")
  echo "https://github.com/oasdiff/oasdiff/releases/download/v$1/${asset_name}"
}

get_checksum_url() {
  echo "https://github.com/oasdiff/oasdiff/releases/download/v$1/checksums.txt"
}

# Prints an error message to stderr.
error() {
  echo "$@" >&2
}

# Writes the URL's body to the file given as the second argument, or to stdout
# when there is none. -f fails on an HTTP error instead of returning the error
# page, which would otherwise be hashed and reported as a checksum mismatch.
# --retry covers transient failures (timeouts, 429, 5xx). A retry starts the
# output over only when curl writes the file itself, so anything that is
# verified or parsed line by line is downloaded to a file.
download() {
  curl -fsSL --retry 3 -o "${2:--}" "$1" || {
    error "Failed to download $1"
    return 1
  }
}

command_exists() {
  command -v "$@" >/dev/null 2>&1
}

get_os() {
  case "$(uname -s)" in
    *linux* ) echo "linux" ;;
    *Linux* ) echo "linux" ;;
    *darwin* ) echo "darwin" ;;
    *Darwin* ) echo "darwin" ;;
  esac
}

get_machine() {
  case "$(uname -m)" in
    "x86_64"|"amd64"|"x64")
      echo "amd64" ;;
    "i386"|"i86pc"|"x86"|"i686")
      echo "i386" ;;
    "arm64"|"armv6l"|"aarch64")
      echo "arm64" ;;
  esac
}

get_tmp_dir() {
  mktemp -d
}

do_checksum() {
  echo "Validating checksum"
  checksum_url=$(get_checksum_url "$version")
  download "$checksum_url" checksums.txt || exit 1
  expected_checksum=$(awk -v asset="$asset_name" '$2 == asset {print $1}' checksums.txt)
  if [ -z "$expected_checksum" ]; then
    error "No checksum for $asset_name in $checksum_url"
    exit 1
  fi

  if command_exists sha256sum; then
    checksum=$(sha256sum "$asset_name" | awk '{print $1}')
  elif command_exists shasum; then
    checksum=$(shasum -a 256 "$asset_name" | awk '{print $1}')
  else
    error "Could not find a checksum program. Install shasum or sha256sum to validate checksum."
    return 0
  fi

  if [ "$checksum" != "$expected_checksum" ]; then
    error "Checksums do not match"
    exit 1
  fi
}

do_install() {
  asset_name=$(get_asset_name "$version" "$os" "$machine")
  download_url=$(get_download_url "$version" "$os" "$machine")

  command_exists curl || {
    error "curl is not installed"
    exit 1
  }

  command_exists tar || {
    error "tar is not installed"
    exit 1
  }

  local tmp_dir
  tmp_dir=$(get_tmp_dir)
  echo "Temporary directory is $tmp_dir"

  echo "Downloading $download_url"
  download "$download_url" "$tmp_dir/$asset_name" || exit 1

  (cd "$tmp_dir" && do_checksum)

  echo "Extracting tar file"
  (cd "$tmp_dir" && tar -xzf "$asset_name")

  echo "Installing $BINARY_NAME into $tmp_dir"
  mv "$tmp_dir/$BINARY_NAME" "$INSTALL_DIR"

  chmod +x "$INSTALL_DIR/$BINARY_NAME"
  echo "Installed oasdiff to $INSTALL_DIR"

  echo "Removing temporary directory"
  rm -rf "$tmp_dir"
}

main() {
  if [ -z "$version" ]; then
    latest_tag=$(get_latest_release "$REPO_NAME")
    version=$(echo "$latest_tag" | sed 's/v//')
  fi

  if test -z "$version"; then
    error "Error: Failed to get oasdiff version."
    error "This could be due to GitHub API rate limiting or network issues."
    error ""
    error "You can specify a version manually by setting the 'version' environment variable:"
    error "  curl -fsSL https://raw.githubusercontent.com/oasdiff/oasdiff/main/install.sh | version=1.11.7 sh"
    error ""
    error "Or install directly from a release:"
    error "  https://github.com/oasdiff/oasdiff/releases"
    exit 1
  fi

  os=$(get_os)
  if test -z "$os"; then
    error "$(uname -s) os type is not supported"
    error "Please create an issue so we can add support. $ISSUE_URL"
    exit 1
  fi

  if [ "$os" = "darwin" ]; then
    machine="all"
  else
    machine=$(get_machine)
  fi

  if test -z "$machine"; then
    error "$(uname -m) machine type is not supported"
    error "Please create an issue so we can add support. $ISSUE_URL"
    exit 1
  fi

  do_install

  echo "oasdiff is now installed! type 'oasdiff -h' to see a list of commands"
}

main
