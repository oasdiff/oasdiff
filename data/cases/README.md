# Cases

Each directory under a group is one case: two specs and the changes oasdiff reports between them.

| File | Content |
|---|---|
| `base.yaml` | the spec before the change |
| `revision.yaml` | the spec after it |
| `case.yaml` | what the case shows, and the expected changes |

`TestCases` in `checker/cases_test.go` runs every case with all the checks, with and without `allOf` flattened. Adding a case takes no Go code.

## Adding a case

1. Create `data/cases/<group>/<case>/` with `base.yaml` and `revision.yaml`. Keep the two specs as small as the case allows, and change one thing between them.
2. Add a `case.yaml` with a `description` and `changes: []`.
3. Run `UPDATE_CASES=1 go test ./checker -run TestCases` to fill in the changes.
4. Read the result. The file now says what oasdiff does, which is the expected result only if it is correct.

## case.yaml

```yaml
description: Decreasing the maxLength of a request property narrows what the server accepts.
changes:
    - id: request-property-max-length-decreased
      level: error
      text: the `description` request property's maxLength was decreased to `50`
      operation: POST
      operationId: addPet
      path: /pets
      base: "24:19"
      revision: "24:19"
```

- `changes` lists every change, down to info, in the order oasdiff prints them.
- `base` and `revision` are the line and column of the change in the two specs.
- `flattened` lists the changes reported with `allOf` flattened, without locations. It is present only where they differ from `changes`.
- `diff` is what `oasdiff diff` reports, without the endpoints, which repeat the paths. A case that is about the diff states it, and the others leave it out. To add it to a case, write `diff: {}` and run the update.
- `options` holds the options the case runs with, each named after its flag on the command line: `deprecation-days-beta`, `deprecation-days-stable`, `stability-level`, `flatten-params`, `case-insensitive-headers` and `composed`. A case with none runs as the library does by default.

```yaml
description: Removing a deprecated operation before its sunset date.
options:
    deprecation-days-stable: 180
changes: []
```

## A case in composed mode

With `composed: true`, each side is several specs compared as one. The base is every file whose name begins with `base`, and the revision every file whose name begins with `revision`:

```
base.yaml
base-customers.yaml
revision.yaml
```

A location then begins with the name of its file: `base: base-customers.yaml:7:5`.
