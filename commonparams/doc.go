/*
Package commonparams holds the rule of path-level parameters: which of them
an operation takes.

# Overview

OpenAPI allows defining "common parameters" at the path level that apply to all
operations under that path. An operation overrides a path-level parameter by
declaring one with the same location and name.

See: https://swagger.io/docs/specification/describing-parameters/

# Usage

The path-level parameters that an operation takes:

	commonparams.Inherited(pathItem.Parameters, operation.Parameters)

All the parameters of an operation, its own followed by those it takes:

	commonparams.Merge(pathItem.Parameters, operation.Parameters)

Move common parameters in a spec into each operation, which makes the diff
compare all parameters at the operation level:

	commonparams.Move(spec)

Or use via the load package option:

	specInfo, err := load.NewSpecInfo(loader, source, load.WithFlattenParams())

# Behavior of Move

  - Parameters defined at path level are copied to each operation under that path
  - If an operation already has a parameter with the same name and location,
    the operation-level parameter takes precedence (no duplication)
  - After processing, path-level parameters are removed

# Example

Before:

	/users/{id}:
	  parameters:
	    - name: id
	      in: path
	  get:
	    summary: Get user

After:

	/users/{id}:
	  get:
	    summary: Get user
	    parameters:
	      - name: id
	        in: path
*/
package commonparams
