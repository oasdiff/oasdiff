package checker_test

// OpenAPI 3.2 itemSchema types one item of a streamed body (SSE, JSON Lines,
// JSON sequences) rather than the body as a whole. The body-schema checks reach
// it through the media-type walkers, so a change to a streamed item is checked
// by the same rules, with an "(item schema)" detail telling the two apart.
