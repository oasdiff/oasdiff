// Package nullchange reads a schema diff for a change of nullability: whether
// the schema started or stopped accepting null, the comment that explains a
// verdict the edit alone contradicts, and where in the two specs the change
// was written.
//
// What one schema accepts is decided in internal/nullability. This package
// compares the two sides of a diff.
package nullchange
