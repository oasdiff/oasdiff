# oasdiff

Compare two OpenAPI specs: find breaking changes, write a changelog, or see the full diff.

```bash
npm install --save-dev @oasdiff/oasdiff
npx oasdiff breaking base.yaml revision.yaml
```

Or without installing:

```bash
npx @oasdiff/oasdiff changelog base.yaml revision.yaml
```

This package installs the oasdiff binary for your platform: macOS, Linux and Windows, on x64 and arm64. It runs no script at install time.

Documentation: https://github.com/oasdiff/oasdiff
