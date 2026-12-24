#!/bin/sh
# Tests for install.sh. Run with: sh install_test.sh
#
# The tests need no network and install nothing outside a temporary directory:
# curl and uname are replaced by stand-ins on the PATH, and the release is a
# small archive built here.

set -u

script="$(cd "$(dirname "$0")" && pwd)/install.sh"
shell=${TEST_SHELL:-sh}
version_under_test="1.2.3"
asset="oasdiff_${version_under_test}_linux_amd64.tar.gz"
release_url="https://github.com/oasdiff/oasdiff/releases/download/v${version_under_test}"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

failures=0
current=""

fail() {
  echo "FAIL: $current: $1"
  failures=$((failures + 1))
}

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

# The stand-in for curl serves the files in $FAKE_CURL_DIR by the last segment
# of the URL, and fails like `curl -f` on an HTTP error when there is no such
# file. FAKE_CURL_RETRY makes a download fail part way and succeed on a retry:
# as with curl, the retry starts the output over only when it is a file named
# with -o.
write_stubs() {
  mkdir -p "$work/bin"

  cat > "$work/bin/curl" <<'EOF'
#!/bin/sh
out="-"
url=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift ;;
    --retry) shift ;;
    -*) ;;
    *) url="$1" ;;
  esac
  shift
done

file="$FAKE_CURL_DIR/${url##*/}"
if [ ! -f "$file" ]; then
  exit 22
fi

if [ "$out" = "-" ]; then
  if [ -n "${FAKE_CURL_RETRY:-}" ]; then
    head -c 20 "$file"
  fi
  cat "$file"
else
  if [ -n "${FAKE_CURL_RETRY:-}" ]; then
    head -c 20 "$file" > "$out"
  fi
  cat "$file" > "$out"
fi
EOF

  cat > "$work/bin/uname" <<'EOF'
#!/bin/sh
case "$1" in
  -s) echo "${FAKE_UNAME_S:-Linux}" ;;
  -m) echo "${FAKE_UNAME_M:-x86_64}" ;;
esac
EOF

  chmod +x "$work/bin/curl" "$work/bin/uname"
}

# Builds the files of a release: the archive, its checksums and the response
# of the latest-release lookup.
write_release() {
  release="$work/release"
  mkdir -p "$release/build"
  printf '#!/bin/sh\necho fake oasdiff\n' > "$release/build/oasdiff"
  (cd "$release/build" && tar -czf "../$asset" oasdiff)
  rm -rf "$release/build"
  printf '%s  %s\n' "$(sha256 "$release/$asset")" "$asset" > "$release/checksums.txt"
  printf '{\n  "tag_name": "v%s",\n  "name": "v%s"\n}\n' "$version_under_test" "$version_under_test" > "$release/latest"
}

# Starts a test with a fresh copy of the release, which the test may then
# change, and an empty install directory.
begin() {
  current=$1
  served="$work/served"
  install_dir="$work/install"
  rm -rf "$served" "$install_dir"
  cp -R "$work/release" "$served"
  mkdir -p "$install_dir"
  version=$version_under_test
  unset FAKE_CURL_RETRY FAKE_UNAME_S FAKE_UNAME_M
}

# Runs install.sh, leaving its exit code in $status and its output in
# $work/stdout and $work/stderr.
run_install() {
  status=0
  PATH="$work/bin:$PATH" \
    FAKE_CURL_DIR="$served" \
    INSTALL_DIR="$install_dir" \
    TMPDIR="$work" \
    version="$version" \
    "$shell" "$script" > "$work/stdout" 2> "$work/stderr" || status=$?
}

expect_installed() {
  if [ "$status" -ne 0 ]; then
    fail "exit code $status, want 0: $(cat "$work/stderr")"
  fi
  if [ "$("$install_dir/oasdiff" 2>/dev/null)" != "fake oasdiff" ]; then
    fail "oasdiff was not installed"
  fi
  if [ -s "$work/stderr" ]; then
    fail "unexpected output on stderr: $(cat "$work/stderr")"
  fi
}

# Expects install.sh to have failed with the given message on stderr and
# nothing installed.
expect_error() {
  if [ "$status" -eq 0 ]; then
    fail "exit code 0, want a failure"
  fi
  if ! grep -qF -- "$1" "$work/stderr"; then
    fail "stderr does not contain '$1': $(cat "$work/stderr")"
  fi
  if grep -qF -- "$1" "$work/stdout"; then
    fail "the error '$1' was printed to stdout"
  fi
  if [ -e "$install_dir/oasdiff" ]; then
    fail "oasdiff was installed despite the error"
  fi
}

write_stubs
write_release

begin "installs the given version"
run_install
expect_installed

begin "installs the latest version when none is given"
version=""
run_install
expect_installed

begin "installs after a download was retried"
export FAKE_CURL_RETRY=1
run_install
expect_installed

begin "fails when the latest version cannot be found"
version=""
rm "$served/latest"
run_install
expect_error "Failed to download https://api.github.com/repos/oasdiff/oasdiff/releases/latest"
expect_error "Error: Failed to get oasdiff version."

begin "fails when the archive cannot be downloaded"
rm "$served/$asset"
run_install
expect_error "Failed to download $release_url/$asset"

begin "fails when the checksums cannot be downloaded"
rm "$served/checksums.txt"
run_install
expect_error "Failed to download $release_url/checksums.txt"

begin "fails when the checksums do not list the archive"
printf '%s  %s\n' "$(sha256 "$served/$asset")" "other_$asset" > "$served/checksums.txt"
run_install
expect_error "No checksum for $asset in $release_url/checksums.txt"

begin "fails when the checksum does not match"
echo "tampered" >> "$served/$asset"
run_install
expect_error "Checksums do not match"

begin "fails on an unsupported os"
export FAKE_UNAME_S=Plan9
run_install
expect_error "Plan9 os type is not supported"

begin "fails on an unsupported machine"
export FAKE_UNAME_M=riscv64
run_install
expect_error "riscv64 machine type is not supported"

if [ "$failures" -ne 0 ]; then
  echo "$failures failed"
  exit 1
fi
echo "ok"
