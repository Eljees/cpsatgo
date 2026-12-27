package cpsat

// InvalidModelError means the problem itself was rejected, by CP-SAT or by this
// package.
type InvalidModelError struct {
	Reason string // in CP-SAT's words when CP-SAT rejected it
}

func (e *InvalidModelError) Error() string { return "cpsat: invalid model: " + e.Reason }

// InvalidOptionsError means a field of [Options] has a value that cannot be used.
type InvalidOptionsError struct {
	Reason string
}

func (e *InvalidOptionsError) Error() string { return "cpsat: invalid options: " + e.Reason }
