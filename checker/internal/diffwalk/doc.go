// Package diffwalk walks a diff of two specs and hands a check each place it
// may have something to say about: an added, removed or modified operation, a
// modified request body or response schema, a modified parameter, a modified
// response header. A walk covers the operations of the paths and of the
// webhooks.
//
// A walker is a function named Walk, then Added, Removed or Modified, then
// what it visits, and is in the file of that name.
//
// What a walk hands its processor is an info type. It says where the walk is
// and builds a change there with NewChange, so that a check supplies only the
// id, the arguments and the comment of the change. An info type of a schema
// goes on into the schema's properties with WalkProperties,
// WalkAddedProperties and WalkRemovedProperties.
package diffwalk
