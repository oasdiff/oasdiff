# Merging AllOf Schemas [Beta]
OpenAPI 3.0 provides several keywords which can be used to combine schemas.  
You can use these keywords to create a complex schema or validate a value against multiple criteria.  
- oneOf – validates the value against exactly one of the subschemas
- allOf – validates the value against all the subschemas
- anyOf – validates the value against any (one or more) of the subschemas

Using these keywords can be useful to describe complex data models but it complicates breaking changes detection.
Consider, for example, the following comparison of two OpenAPI specs:
```
oasdiff breaking data/allof/simple.yaml data/allof/revision.yaml 
```

The result shows one breaking change which is due to a new subschema that was added under allOf. But the new subschema doesn't actually add any new constraints because it is identical to a previously existing subschema, and as such this isn't a breaking change.
You can verify this with a regular diff comparison:
```
diff --side-by-side data/allof/simple.yaml data/allof/revision.yaml
```

In order to reduce such false-positives, oasdiff supports the ability to replace allOf by a merged equivalent before comparing the specs, like this:

```
oasdiff breaking data/allof/simple.yaml data/allof/revision.yaml --flatten-allof
```
In this case no breaking changes are reported, correctly.  
The `--flatten-allof` flag is also supported with `diff`, `changelog` and `summary`.

In order to see how oasdiff merges allOf, you can use the dedicated `flatten` command:
```
oasdiff flatten data/allof/simple.yaml
```

## Results without the flag
Without `--flatten-allof`, oasdiff compares the branches of an `allOf` one at a time. A change found in a branch is reported as a warning at most, with this comment:

> This compared the `allOf` branches one at a time, so another branch may already describe what changed here, leaving the merged schema the same.

For example, one branch raises `maxLength` from 10 to 20 while another branch keeps `maxLength: 10`. The schema accepts the same values as before, but the branch that changed is reported.

In the json and yaml formats such a change has `all-of-not-flattened` in its `disclaimers`.

With `--flatten-allof` the branches are merged before the comparison. A change that another branch cancels is not reported, and one that stands is reported at its own level, without the comment. The flag has costs:
- changes in merged schemas have no source location (see below)
- some fields are not merged (see below)
- the comparison fails if two branches cannot be merged, for example when they state different types, or enums with no value in common

## Source location limitations
When using `--flatten-allof`, source locations (file, line, column) are not available for changes detected in flattened schemas. This is because the merged schema is a new construct that doesn't correspond to a single location in the original file.

The following schema fields are not merged:
- Extensions
- Example
- ExternalDocs
- AllowEmptyValue
- Deprecated
- XML
- Discriminator
- `if` / `then` / `else` (OpenAPI 3.1)
- `dependentSchemas` (OpenAPI 3.1)
- `unevaluatedProperties` / `unevaluatedItems` (OpenAPI 3.1)
- `prefixItems` (OpenAPI 3.1)
- `contentSchema` (OpenAPI 3.1)
- `examples` (OpenAPI 3.1)
- `$id` / `$anchor` / `$dynamicRef` / `$dynamicAnchor` / `$schema` / `$comment` (OpenAPI 3.1)
- `$defs` (OpenAPI 3.1) — intentionally dropped from the flattened output. `$defs` is a reusable-schema namespace used as the target of `$ref` pointers. After `--flatten-allof` runs, the merged schema has no `$ref`s left to resolve, so the namespace contributes nothing to its semantics. Preserving it would only add noise (and risk silent collisions when two `allOf` subschemas define different things under the same `$defs` key).

Every field above except `$defs` is taken from the outer schema, so a schema with no `allOf` round-trips unchanged. What is lost is such a field on an `allOf` **subschema**: with no rule for combining two `if`s or two `unevaluatedProperties`, a subschema carrying one loses it ([#878](https://github.com/oasdiff/oasdiff/issues/878)). For the 3.1 keywords that is not a neutral loss, since `unevaluatedProperties: false` turns a closed schema into an open one and the conditionals are whole validation branches.

## Invalid input handling

The merger is defensive about spec violations — values that would crash the merge or produce nonsense are silently skipped rather than reported. For example, `multipleOf` values that are zero or negative (disallowed by the OpenAPI / JSON Schema spec) are dropped from the merged result. To surface invalid values in your spec rather than rely on the merger swallowing them, validate the spec separately.

## Recursive schemas

A schema can only express recursion through a `$ref`, so flattening keeps every cycle expressible:

- A recursive component merged with additional constraints keeps its recursion as a `$ref`. When the merged result has no name of its own (an inline `allOf` over recursive components), oasdiff adds it to `components.schemas` under a name built from the merged component names (`AllOfMerged_NodeA_NodeB`) and points the recursive reference at it. The name depends only on what was merged, so the same schema keeps the same name in every revision of your API.
- When a recursive reference is combined with further constraints at the same spot, the flattened output keeps them together as an `allOf` of the named reference and the merged constraints. That one spot stays unflattened, but nothing is lost.

For example, `NodeA` is recursive (`child` refers back to `NodeA`) and an overlay adds a constraint on `child` (`Plain` is `{type: object, properties: {leaf: {type: string}}}`):

```yaml
tree:
  allOf:
    - $ref: '#/components/schemas/NodeA'
    - type: object
      properties:
        child:
          $ref: '#/components/schemas/Plain'
```

After flattening, `tree`'s own fields are merged, and `child` requires both the recursion and the overlay's constraint:

```yaml
tree:
  type: object
  properties:
    child:
      allOf:
        - $ref: '#/components/schemas/AllOfMerged_NodeA'
        - type: object
          properties:
            leaf:
              type: string
```

The `allOf` stays because `child` genuinely means both things at once, and folding the constraint into the shared recursive component would change it everywhere else it is used.

So a flattened document may contain components you did not declare and residual `allOf` entries around recursion points; both are how recursion survives flattening.

## `contains` is over-constrained when subschemas differ (OpenAPI 3.1)

The strict `allOf` semantics for `contains` are *"≥1 array item matches X AND ≥1 item matches Y"* — the two matching items can be different. We can't express that as a single subschema, so when multiple `allOf` siblings each set `contains`, oasdiff merges the subschemas recursively (as if wrapped in `allOf`) and emits a single `contains: Merge(X, Y)`. That is *stricter* than the original: it requires one item to satisfy both X and Y. Arrays the original spec accepts (where X and Y are matched by distinct items) may be rejected after flattening; arrays the original rejects are never accepted. In practice this rarely matters because most specs have at most one `contains` per `allOf` chain.

## `patternProperties` beside `additionalProperties: false` (OpenAPI 3.1)

The patterns of all subschemas are kept, and a pattern that several subschemas declare has its schemas merged. A subschema with `additionalProperties: false` rejects the names it does not declare, so when there is one, only the patterns that every such subschema declares are kept.

Patterns are compared as text, not by the names they match. When a closed subschema admits names through one pattern and another subschema constrains some of those names through a different pattern, or through a property, that constraint is dropped:

```yaml
allOf:
  - type: object
    patternProperties:
      '^x-': {}
    additionalProperties: false
  - patternProperties:
      '^x-a': {type: string}
```

The original rejects `{"x-a1": 5}`. The merged schema keeps only `^x-` and accepts it.

Please help us improve this feature by providing feedback and reporting issues.
