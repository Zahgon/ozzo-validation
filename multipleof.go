package validation

// ErrMultipleOfInvalid is the error that returns when a value is not multiple of a base.
var ErrMultipleOfInvalid = NewError("validation_multiple_of_invalid", "must be multiple of {{.base}}")

// MultipleOf returns a validation rule that checks if a value is a multiple of the "base" value.
// Note that "base" should be of integer type.
func MultipleOf(base interface{}) MultipleOfRule {
	_ = "STUB: not implemented"
	return *new(MultipleOfRule)
}

// MultipleOfRule is a validation rule that checks if a value is a multiple of the "base" value.
type MultipleOfRule struct {
	base interface{}
	err  Error
}

// Error sets the error message for the rule.
func (r MultipleOfRule) Error(message string) MultipleOfRule {
	_ = "STUB: not implemented"
	return *new(MultipleOfRule)
}

// ErrorObject sets the error struct for the rule.
func (r MultipleOfRule) ErrorObject(err Error) MultipleOfRule {
	_ = "STUB: not implemented"
	return *

	// Validate checks if the value is a multiple of the "base" value.
	new(MultipleOfRule)
}

func (r MultipleOfRule) Validate(value interface{}) error { _ = "STUB: not implemented"; return nil }
