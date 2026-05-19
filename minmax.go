// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"time"
)

var (
	// ErrMinGreaterEqualThanRequired is the error that returns when a value is less than a specified threshold.
	ErrMinGreaterEqualThanRequired = NewError("validation_min_greater_equal_than_required", "must be no less than {{.threshold}}")
	// ErrMaxLessEqualThanRequired is the error that returns when a value is greater than a specified threshold.
	ErrMaxLessEqualThanRequired = NewError("validation_max_less_equal_than_required", "must be no greater than {{.threshold}}")
	// ErrMinGreaterThanRequired is the error that returns when a value is less than or equal to a specified threshold.
	ErrMinGreaterThanRequired = NewError("validation_min_greater_than_required", "must be greater than {{.threshold}}")
	// ErrMaxLessThanRequired is the error that returns when a value is greater than or equal to a specified threshold.
	ErrMaxLessThanRequired = NewError("validation_max_less_than_required", "must be less than {{.threshold}}")
)

// ThresholdRule is a validation rule that checks if a value satisfies the specified threshold requirement.
type ThresholdRule struct {
	threshold interface{}
	operator  int
	err       Error
}

const (
	greaterThan = iota
	greaterEqualThan
	lessThan
	lessEqualThan
)

// Min returns a validation rule that checks if a value is greater or equal than the specified value.
// By calling Exclusive, the rule will check if the value is strictly greater than the specified value.
// Note that the value being checked and the threshold value must be of the same type.
// Only int, uint, float and time.Time types are supported.
// An empty value is considered valid. Please use the Required rule to make sure a value is not empty.
func Min(min interface{}) ThresholdRule { _ = "STUB: not implemented"; return *new(ThresholdRule) }

// Max returns a validation rule that checks if a value is less or equal than the specified value.
// By calling Exclusive, the rule will check if the value is strictly less than the specified value.
// Note that the value being checked and the threshold value must be of the same type.
// Only int, uint, float and time.Time types are supported.
// An empty value is considered valid. Please use the Required rule to make sure a value is not empty.
func Max(max interface{}) ThresholdRule { _ = "STUB: not implemented"; return *new(ThresholdRule) }

// Exclusive sets the comparison to exclude the boundary value.
func (r ThresholdRule) Exclusive() ThresholdRule {
	_ = "STUB: not implemented"
	return *new(ThresholdRule)
}

// Validate checks if the given value is valid or not.
func (r ThresholdRule) Validate(value interface{}) error { _ = "STUB: not implemented"; return nil }

// Error sets the error message for the rule.
func (r ThresholdRule) Error(message string) ThresholdRule {
	_ = "STUB: not implemented"
	return *new(ThresholdRule)
}

// ErrorObject sets the error struct for the rule.
func (r ThresholdRule) ErrorObject(err Error) ThresholdRule {
	_ = "STUB: not implemented"
	return *new(ThresholdRule)
}

func (r ThresholdRule) compareInt(threshold, value int64) bool {
	_ = "STUB: not implemented"
	return false
}

func (r ThresholdRule) compareUint(threshold, value uint64) bool {
	_ = "STUB: not implemented"
	return false
}

func (r ThresholdRule) compareFloat(threshold, value float64) bool {
	_ = "STUB: not implemented"
	return false
}

func (r ThresholdRule) compareTime(threshold, value time.Time) bool {
	_ = "STUB: not implemented"
	return false
}
