package flow

import "fmt"

// ErrorKind groups the failures a shock computation can report. The
// CLI maps every kind to a plain stderr message and a non-zero exit,
// so a user can tell a bad input from a degenerate computation.
type ErrorKind int

const (
	// ErrKindInvalid marks an input that violates a physical
	// constraint (subsonic Mach number, gamma not above one).
	ErrKindInvalid ErrorKind = iota
	// ErrKindNonFinite marks a NaN or infinite value that would make
	// the ratios meaningless.
	ErrKindNonFinite
	// ErrKindDegenerate marks a computation that is mathematically
	// defined but physically impossible to reach, such as a shock
	// with a non-positive density.
	ErrKindDegenerate
	// ErrKindConsistency marks a failed cross-rule check in the
	// checks subcommand.
	ErrKindConsistency
)

// Error is a physics-level error carrying a machine readable kind in
// addition to the human readable message.
type Error struct {
	Kind ErrorKind
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

func (e *Error) Unwrap() error { return nil }

// invalid returns a physical-constraint error with a formatted
// message.
func invalid(format string, args ...any) error {
	return &Error{Kind: ErrKindInvalid, Msg: fmt.Sprintf(format, args...)}
}

// nonFinite returns a numeric sanity error with a formatted message.
func nonFinite(format string, args ...any) error {
	return &Error{Kind: ErrKindNonFinite, Msg: fmt.Sprintf(format, args...)}
}

// degenerate returns a degenerate-computation error with a formatted
// message.
func degenerate(format string, args ...any) error {
	return &Error{Kind: ErrKindDegenerate, Msg: fmt.Sprintf(format, args...)}
}

// IsInvalid reports whether err is a flow.Error of kind ErrKindInvalid.
func IsInvalid(err error) bool {
	var fe *Error
	if !asFlowError(err, &fe) {
		return false
	}
	return fe.Kind == ErrKindInvalid
}

// IsNonFinite reports whether err is a flow.Error of kind ErrKindNonFinite.
func IsNonFinite(err error) bool {
	var fe *Error
	if !asFlowError(err, &fe) {
		return false
	}
	return fe.Kind == ErrKindNonFinite
}

// IsConsistency reports whether err is a flow.Error of kind
// ErrKindConsistency.
func IsConsistency(err error) bool {
	var fe *Error
	if !asFlowError(err, &fe) {
		return false
	}
	return fe.Kind == ErrKindConsistency
}

// asFlowError unwraps err looking for a *flow.Error and stores it in
// target. It reports whether one was found.
func asFlowError(err error, target **Error) bool {
	for err != nil {
		if fe, ok := err.(*Error); ok {
			*target = fe
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
