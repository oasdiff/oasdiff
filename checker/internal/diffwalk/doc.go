// Package diffwalk walks a diff of two specs and hands a check each place it
// may have something to say about: a modified request body or response schema,
// a modified parameter, a modified response header.
//
// What a walk hands its processor is an info type. It says where the walk is
// and builds a change there with NewChange, so that a check supplies only the
// id, the arguments and the comment of the change. An info type of a schema
// goes on into the schema's properties with WalkProperties,
// WalkAddedProperties and WalkRemovedProperties.
package diffwalk
