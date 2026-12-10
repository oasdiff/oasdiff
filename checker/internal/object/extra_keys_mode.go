package object

// ExtraKeysMode orders the three forms of an ExtraKeysKeyword by how many
// extra keys they let through: any (absent or true), only keys
// matching a subschema, or none (false).
type ExtraKeysMode int

const (
	ExtraKeysAny ExtraKeysMode = iota
	ExtraKeysSchema
	ExtraKeysNone
)

func (m ExtraKeysMode) String() string {
	switch m {
	case ExtraKeysSchema:
		return "schema"
	case ExtraKeysNone:
		return "false"
	}
	return "true"
}
