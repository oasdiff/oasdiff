# Loading Specs from Git Revisions

oasdiff can load OpenAPI specs directly from any git revision using the standard `<ref>:<path>` syntax — no extra flags, no temp files, no manual `git show` steps.

## Syntax

```
<git-ref>:<path-to-spec>
```

Examples:

| Expression | Meaning |
|---|---|
| `HEAD:openapi.yaml` | Spec at `openapi.yaml` in the current commit |
| `HEAD~1:openapi.yaml` | Spec one commit before the current HEAD |
| `origin/main:openapi.yaml` | Spec at `openapi.yaml` on the remote `main` branch |
| `v2.3.0:api/openapi.yaml` | Spec at `api/openapi.yaml` at tag `v2.3.0` |
| `abc1234:openapi.yaml` | Spec at a specific commit SHA |
| `e69de29:openapi.yaml` | Spec at a specific blob SHA (the form git's external-diff protocol passes — see [Git Diff Driver](GIT-DIFF-DRIVER.md)) |

## Usage

Compare the current working-tree spec against the version on `origin/main`:

```bash
oasdiff breaking origin/main:openapi.yaml openapi.yaml
```

Compare across two tags:

```bash
oasdiff changelog v1.0.0:openapi.yaml v2.0.0:openapi.yaml
```

Compare yesterday's `HEAD` against today's:

```bash
oasdiff diff HEAD~1:openapi.yaml HEAD:openapi.yaml
```

## How it works

oasdiff detects the `<ref>:<path>` pattern and runs `git cat-file blob <ref>:<path>` internally to retrieve the spec content. Relative `$ref`s in the spec are resolved against the spec's path, matching the behaviour of loading from a local file.

The command must be run from within the git repository that contains the spec.

## Fetching missing commits (`--fetch`)

oasdiff reads git revisions from your local object store only; it does not modify your repository by default. If the commit you reference is not in the local clone (a common case when reviewing someone else's PR commit, or in a shallow clone), the read fails and oasdiff prints the exact command to fetch it:

```
git fetch origin <ref>
```

Pass `--fetch` to let oasdiff run that fetch for you, against the `origin` remote, before reading the spec:

```bash
oasdiff changelog --fetch <base-sha>:openapi.yaml <revision-sha>:openapi.yaml
```

`--fetch` downloads the missing git objects into your local repository (it does not move any branch or ref). Because it mutates the repository, it is opt-in. Only revisions whose commit is genuinely missing trigger a fetch; commits already present are read directly.

## GitHub Actions

Git revision syntax is particularly useful in CI/CD. The following workflow detects breaking changes between the base branch and the PR branch without temp files:

```yaml
name: API breaking changes

on:
  pull_request:

jobs:
  oasdiff:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - run: git fetch --depth=1 origin ${{ github.base_ref }}

      - uses: oasdiff/oasdiff-action/breaking@v0
        with:
          base: 'origin/${{ github.base_ref }}:openapi.yaml'
          revision: 'HEAD:openapi.yaml'
```

`actions/checkout` makes a shallow clone that holds only the pull request's commit, so the base branch has to be fetched before `origin/<branch>` resolves. Fetching that one branch is enough, and `fetch-depth: 0` is not required.

When you run the CLI yourself in a workflow, [`--fetch`](#fetching-missing-commits---fetch) can do the fetch, given the base commit and not a branch name:

```bash
oasdiff breaking --fetch ${{ github.event.pull_request.base.sha }}:openapi.yaml openapi.yaml
```

`--fetch` runs `git fetch origin <ref>`, which downloads a commit or branch but does not create `origin/<branch>` in a shallow clone, so `origin/main:openapi.yaml` still fails with it.

## See also

- [Git Diff Driver](GIT-DIFF-DRIVER.md): wire oasdiff into git as an external diff driver so `git log --patch` and `git diff` render a human-readable OpenAPI changelog inline.
