// Package adjust re-derives the level of a change from facts about the place
// it was found at: the operation is a webhook, the schema is under `not`, the
// property is readOnly or writeOnly.
//
// The code that finds such a fact adds an Adjustment to the change's List,
// and List.Apply derives the level and says which adjustments changed it.
package adjust
