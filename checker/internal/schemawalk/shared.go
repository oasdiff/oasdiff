package schemawalk

// Shared describes the paths a change reaches through shared schemas.
type Shared struct {
	// Name is the name of the innermost shared schema the change is in or
	// below, empty for a schema with none.
	Name string
	// Paths are the first paths the change is at, in walk order, the given
	// path first.
	Paths []string
	// Count is the number of paths the change is at. It is zero when Cyclic.
	Count int
	// Cyclic is set when a cycle makes the number of paths unbounded.
	Cyclic bool
}
