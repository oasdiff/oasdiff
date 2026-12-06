package checker

// adjustmentPrecedence is the order the adjustments of one change are applied
// in, whatever order they were found in: who sends the message, then what the
// change does to it, then the facts that can nullify it.
//
// Each alters another part of the judgment, so the level comes out the same
// in any order. The order decides which adjustments changed the level on the
// way, and so which comments the change gets.
type adjustmentPrecedence int

const (
	adjustsDirection adjustmentPrecedence = iota
	adjustsEffect
	adjustsGuards
)
