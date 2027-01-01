# Customizing Severity Levels
Oasdiff allows you to change the default severity levels according to your needs.  
For example, the default severity level of the `api-security-scope-removed` check is `INFO`. You can verify this by running `oasdiff checks changelog`.  
To change the `api-security-scope-removed` check's severity level to `ERR` use the following command:
```
oasdiff changelog data/checker/api_security_updated_base.yaml data/checker/api_security_updated_revision.yaml --severity-levels oasdiff-levels.txt
```
Where the file `oasdiff-levels.txt` contains a single line:
```
api-security-scope-removed    err
```

Checks can be customized with the following levels:
| Custom Level  | Check Status |
| ------------- | ------------- |
| err  | Enabled with level ERR |
| warn  | Enabled with level WARN |
| info  | Enabled with level INFO |
| none  | Disabled  |

## When oasdiff reports a change at another level than its check's
The level that `oasdiff checks changelog` lists for a check is its default. Oasdiff may report a specific change at another level, and the comment on the change says why. The conditions a check recognizes are its [guards](CHECKS.md#categorization).

A change in a webhook is judged from the API consumer's side. The API provider sends a webhook's request and the API consumer receives it, so oasdiff derives the level of a change to the request as it would for a response, and of a change to the webhook's responses as it would for a request. A new required property in a webhook payload is reported as info, and the removal of a required one as an error.

An object with `additionalProperties: false` or `unevaluatedProperties: false` does not take a property as an extra key. A property removed from such a request object is an error, where it is a warning on an open object: a request that still sends it is rejected. A property added to such a response object is an error, where it is info on an open one: a client that validates the response rejects the new key. A name that `patternProperties` admits — or, for `unevaluatedProperties: false`, a property evaluated by an in-place applicator such as `allOf`, `anyOf`, `oneOf`, `if`/`then`/`else` or `dependentSchemas` — is not affected.

A value added to a response enum in an `anyOf` branch is info where another branch of the base already accepted the value, and an error elsewhere: a client written against the base already handles it. A value removed from a request enum in an `anyOf` branch is info where another branch of the revision still accepts it.

A level you set with `--severity-levels` is always reported as is.
