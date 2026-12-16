// Package stability is what the checker does with the x-stability-level
// extension of an operation or a property: it reads the level, reports the
// levels that are invalid and the ones that changed, leaves out of the diff
// the operations below the configured threshold, and gives the sunset grace
// period that the configuration sets for a level.
package stability
