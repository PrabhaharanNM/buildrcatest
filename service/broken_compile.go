//go:build fail_compile

package service

// This file intentionally causes a compilation error when built with -tags=fail_compile.
// It references an undefined function to simulate a developer introducing a compile-time bug.

func init() {
	// Call a function that does not exist — triggers compilation failure
	result := undefinedDatabaseConnection("production-db")
	_ = result
}
