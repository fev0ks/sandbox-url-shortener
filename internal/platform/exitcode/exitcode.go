// Package exitcode names the process exit codes shared by all binaries.
package exitcode

const (
	// Success means the process did its work and stopped cleanly.
	Success = 0
	// Failure means the process failed to start, failed while running or did
	// not shut down cleanly.
	Failure = 1
	// Usage means the command was called with wrong arguments.
	Usage = 2
)
