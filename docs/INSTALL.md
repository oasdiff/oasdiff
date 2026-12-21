# Installing oasdiff

## Go
```bash
go install github.com/oasdiff/oasdiff@latest
```

## Homebrew, on macOS
```bash
brew install oasdiff
```

## npm
```bash
npm install --save-dev @oasdiff/oasdiff
npx oasdiff changelog base.yaml revision.yaml
```

The package installs the oasdiff binary for your platform and runs no script at install time.

## curl, on macOS and Linux

The [install.sh](../install.sh) script downloads the latest oasdiff binary into `/usr/local/bin`:

```bash
curl -fsSL https://raw.githubusercontent.com/oasdiff/oasdiff/main/install.sh | sh
```

To pin a specific version, set the `version` env var:

```bash
curl -fsSL https://raw.githubusercontent.com/oasdiff/oasdiff/main/install.sh | version=1.11.7 sh
```

## asdf

https://github.com/oasdiff/asdf-oasdiff

## Download a binary
Pre-built binaries for macOS, Linux, and Windows (both x86_64 and arm64) are on the [releases page](https://github.com/oasdiff/oasdiff/releases/).

## Docker
No installation is needed to run oasdiff as a container: see [Docker](DOCKER.md).
