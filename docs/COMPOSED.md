# Compare APIs Split Across Multiple Files
Composed mode compares two collections of OpenAPI specs instead of a pair of specs in the default mode.
The collections are specified using a [glob](https://en.wikipedia.org/wiki/Glob_(programming)).
This can be useful when your APIs are defined across multiple files, for example, when multiple services, each one with its own spec, are exposed behind an API gateway, and you want to check changes across all the specs at once.

Notes: 
1. Composed mode compares only [paths and endpoints](DIFF.md#paths-vs-endpoints), and webhooks, other resources are compared only if referenced from them. Webhooks are merged by name, as paths are merged by path.
2. Composed mode doesn't support [Path Prefix Modification](PATH-PREFIX.md)
3. Globs containing an asterisk (*) must be escaped or enclosed in quotes
4. An operation with no `security` list of its own is compared with the root `security` of its own spec, in `diff`, `summary`, `changelog` and `breaking`. A change to the root list is reported under each operation that inherits it, since the specs of one side have no root list in common. An explicit operation `security` list overrides the root, including `security: []` to allow anonymous access.

Example:
```
oasdiff breaking --composed "data/composed/base/*.yaml" "data/composed/revision/*.yaml"
```
