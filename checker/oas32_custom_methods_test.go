package checker_test

// The checkers read operations from the diff, so an operation under the
// OpenAPI 3.2 QUERY field or under a custom method in additionalOperations is
// checked like any other. These pin that end to end: without the methods in
// the diff, a breaking change under them is silently reported as no change.
