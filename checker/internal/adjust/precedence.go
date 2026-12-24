package adjust

// precedence is the order the adjustments of one change are applied in,
// whatever order they were found in: who sends the message, then what the
// change does to it, then whether `not` reverses that, then the facts that
// can nullify it.
//
// An adjustment that sets the effect comes before the one that reverses it,
// so a change under `not` has the effect it was given reversed. The level
// then comes out the same in any order the adjustments were found in. The
// order also decides which adjustments changed the level on the way, and so
// which comments the change gets.
type precedence int

const (
	adjustsDirection precedence = iota
	setsEffect
	reversesEffect
	adjustsGuards
)
