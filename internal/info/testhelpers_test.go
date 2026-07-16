package info

// strPtr returns a pointer to the given string, a convenience helper used
// across the info package tests to build the pointer-based model structs.
func strPtr(s string) *string {
	return &s
}

// intPtr returns a pointer to the given int.
func intPtr(i int) *int {
	return &i
}
