package cli

import "fmt"

// exitError is an error carrying a process exit code. The CLI maps
// argument errors to exit code 2 (usage) and runtime errors to exit
// code 1.
type exitError struct {
	code int
	msg  string
}

func (e *exitError) Error() string { return e.msg }

// invalidArgs builds a usage-level error that should exit with code 2.
func invalidArgs(msg string) error {
	return &exitError{code: 2, msg: msg}
}

// errHelpRequested is a sentinel returned by the argument parser when
// the user asked for help on a subcommand.
var errHelpRequested = &exitError{code: 0, msg: "help requested"}

// IsHelpRequested reports whether err is the help sentinel.
func IsHelpRequested(err error) bool {
	return err == errHelpRequested
}

// ExitCode returns the exit code associated with an error. Unknown
// errors exit 1.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exitError); ok {
		return ee.code
	}
	return 1
}

// Code formats a message for the process name prefix. Every CLI error
// is printed as "normal-shock: <message>" on stderr.
func Code(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%v", err)
}
