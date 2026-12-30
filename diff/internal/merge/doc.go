/*
Package merge merges the specs of one side of a comparison into one set of
paths and one of webhooks, in which each endpoint appears once.

A side is one spec, or several in a composed comparison. It can declare an
endpoint more than once: in two specs, or in one spec under two paths that
differ only in the names of their parameters, such as /pet/{id} and
/pet/{petId}. The diff compares one path item with another, so the
declarations of an endpoint are merged into one path item first.

# Steps

 1. Each path item is read with where it is declared: its spec and its path.
 2. The first path item of an endpoint becomes the merged path item, under
    its own path. A later path item of the same endpoint adds its operations
    to it. Where both declare a method, the one with the later x-since-date
    is used, and equal dates are an error.
 3. An operation that is merged under another path item was declared with
    the path level parameters of its own. A path level parameter that every
    path item of the operations declares stays in the merged path item. One
    that the path item of an operation declares differently, or that the
    others lack, goes onto that operation. Parameters keep the names they
    are declared with.
 4. For each operation the merge records the spec it is declared in, whether
    it inherits the root security of that spec, and the names it declares for
    path parameters that its merged path names differently.

# Example

A spec declares:

	/pet/{id}:
	  parameters: [id]
	  get: ...
	/pet/{petId}:
	  parameters: [petId]
	  post: ...

The merge has one path item, /pet/{id}. It holds the parameter id and the
operation GET as they are declared. POST holds the parameter petId itself,
and its record says that it declares id as petId.

# Use

New merges the specs and returns a Specs. The diff compares its Paths and
Webhooks as they are written. Specs.CarriedParameters returns the parameters
of an operation under the names of its merged path, as a request carries
them. Specs.InheritRootSecurity gives each operation the root security that
it inherits, for a composed comparison, in which the merge has no root.
*/
package merge
