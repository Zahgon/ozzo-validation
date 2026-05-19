// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

// ErrInInvalid is the error that returns in case of an invalid value for "in" rule.
var ErrInInvalid = NewError("validation_in_invalid", "must be a valid value")

// In returns a validation rule that checks if a value can be found in the given list of values.
// reflect.DeepEqual() will be used to determine if two values are equal.
// For more details please refer to https://golang.org/pkg/reflect/#DeepEqual
// An empty value is considered valid. Use the Required rule to make sure a value is not empty.
func In(values ...interface{}) InRule { _ = "STUB: not implemented"; return *new(InRule) }

// InRule is a validation rule that validates if a value can be found in the given list of values.
type InRule struct {
	elements []interface{}
	err      Error
}

// Validate checks if the given value is valid or not.
func (r InRule) Validate(value interface{}) error { _ = "STUB: not implemented"; return nil }

// Error sets the error message for the rule.
func (r InRule) Error(message string) InRule { _ = "STUB: not implemented"; return *new(InRule) }

// ErrorObject sets the error struct for the rule.
func (r InRule) ErrorObject(err Error) InRule { _ = "STUB: not implemented"; return *new(InRule) }
