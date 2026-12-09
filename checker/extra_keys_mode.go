package checker

// extraKeysMode orders the three forms of an extraKeysKeyword by how many
// extra keys they let through: any (absent or true), only keys
// matching a subschema, or none (false).
type extraKeysMode int

const (
	extraKeysAny extraKeysMode = iota
	extraKeysSchema
	extraKeysNone
)

func (m extraKeysMode) String() string {
	switch m {
	case extraKeysSchema:
		return "schema"
	case extraKeysNone:
		return "false"
	}
	return "true"
}
