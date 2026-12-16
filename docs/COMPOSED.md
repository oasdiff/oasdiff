# Compare APIs Split Across Multiple Files
Composed mode compares two collections of OpenAPI specs instead of a pair of specs in the default mode.
The collections are specified using a [glob](https://en.wikipedia.org/wiki/Glob_(programming)).
This can be useful when your APIs are defined across multiple files, for example, when multiple services, each one with its own spec, are exposed behind an API gateway, and you want to check changes across all the specs at once.

Notes: 
1. Composed mode compares only [paths and endpoints](DIFF.md#paths-vs-endpoints), and webhooks, other resources are compared only if referenced from them. Webhooks are merged by name, as paths are merged by path.
2. Composed mode doesn't support [Path Prefix Modification](PATH-PREFIX.md)
3. Globs containing an asterisk (*) must be escaped or enclosed in quotes
4. A change to the root `security` of a spec is not reported in composed mode. A change to the `security` of an operation is.

Example:
```
oasdiff breaking --composed "data/composed/base/*.yaml" "data/composed/revision/*.yaml"
```
