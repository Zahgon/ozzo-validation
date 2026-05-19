// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

type (
	// Error interface represents an validation error
	Error interface {
		Error() string
		Code() string
		Message() string
		SetMessage(string) Error
		Params() map[string]interface{}
		SetParams(map[string]interface{}) Error
	}

	// ErrorObject is the default validation error
	// that implements the Error interface.
	ErrorObject struct {
		code    string
		message string
		params  map[string]interface{}
	}

	// Errors represents the validation errors that are indexed by struct field names, map or slice keys.
	// values are Error or Errors (for map, slice and array error value is Errors).
	Errors map[string]error

	// InternalError represents an error that should NOT be treated as a validation error.
	InternalError interface {
		error
		InternalError() error
	}

	internalError struct {
		error
	}
)

// NewInternalError wraps a given error into an InternalError.
func NewInternalError(err error) InternalError {
	_ = "STUB: not implemented"
	return *new(InternalError)
}

// InternalError returns the actual error that it wraps around.
func (e internalError) InternalError() error {
	_ = "STUB: not implemented"

	// SetCode set the error's translation code.
	return nil
}

func (e ErrorObject) SetCode(code string) Error {
	_ = "STUB: not implemented"
	return *

	// Code get the error's translation code.
	new(Error)
}

func (e ErrorObject) Code() string {
	_ = "STUB: not implemented"

	// SetParams set the error's params.
	return ""
}

func (e ErrorObject) SetParams(params map[string]interface{}) Error {
	_ = "STUB: not implemented"
	return *new(Error)
}

// AddParam add parameter to the error's parameters.
func (e ErrorObject) AddParam(name string, value interface{}) Error {
	_ = "STUB: not implemented"
	return *new(Error)
}

// Params returns the error's params.
func (e ErrorObject) Params() map[string]interface{} {
	_ = "STUB: not implemented"

	// SetMessage set the error's message.
	return nil
}

func (e ErrorObject) SetMessage(message string) Error {
	_ = "STUB: not implemented"
	return *new(Error)
}

// Message return the error's message.
func (e ErrorObject) Message() string {
	_ = "STUB: not implemented"

	// Error returns the error message.
	return ""
}

func (e ErrorObject) Error() string { _ = "STUB: not implemented"; return "" }

// Error returns the error string of Errors.
func (es Errors) Error() string { _ = "STUB: not implemented"; return "" }

// MarshalJSON converts the Errors into a valid JSON.
func (es Errors) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// Filter removes all nils from Errors and returns back the updated Errors as an error.
// If the length of Errors becomes 0, it will return nil.
func (es Errors) Filter() error { _ = "STUB: not implemented"; return nil }

// NewError create new validation error.
func NewError(code, message string) Error { _ = "STUB: not implemented"; return *new(Error) }

// Assert that our ErrorObject implements the Error interface.
var _ Error = ErrorObject{}
