package domain

// Metadata contains optional user-managed entity metadata. SetMetadata replaces
// the complete metadata value; nil pointers and empty maps mean unset fields.
type Metadata struct {
	Title       *string
	Description *string
	Tags        map[string]string
	Additional  map[string]any
}
