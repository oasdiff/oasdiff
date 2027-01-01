# Validate cases

Each directory under a group is one case: a spec and the findings `oasdiff validate` reports for it.

| File | Content |
|---|---|
| `spec.yaml` | the spec to validate; `spec.json` for a JSON document |
| `case.yaml` | what the case shows, and the expected findings |

`TestCases` in `validate/cases_test.go` runs every case. Adding a case takes no Go code.

## Adding a case

1. Create `data/validate/cases/<group>/<case>/` with a `spec.yaml`. Keep the spec as small as the case allows, with one thing wrong in it.
2. Add a `case.yaml` with a `description` and `findings: []`.
3. Run `UPDATE_CASES=1 go test ./validate -run TestCases` to fill in the findings.
4. Read the result. The file now says what oasdiff does, which is the expected result only if it is correct.

## case.yaml

```yaml
description: One operation declares the same parameter, by name and location, twice, which the specification forbids.
findings:
    - id: duplicate-parameter
      level: error
      text: more than one "query" parameter has name "limit"
      operation: GET
      path: /pets
      section: paths
      location: "13:11"
```

- `findings` lists every finding, down to info, in the order oasdiff prints them.
- `location` is the line and column of the finding in the spec.
