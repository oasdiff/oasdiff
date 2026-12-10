// Package model holds what a check produces and what it is configured by: the
// change types, the list of changes, and Config with its options.
//
// It is below the checks so that the packages the checks use can build a
// change too. The checker package gives these types their public names.
//
// A check builds an ApiChange with NewApiChange, which takes the level and
// the rule of the change from the Config. After all the checks ran, Finalize
// completes the changes they reported.
package model
