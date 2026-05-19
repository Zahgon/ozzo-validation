// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package validation

import (
	"context"
	"reflect"
)

// Each returns a validation rule that loops through an iterable (map, slice or array)
// and validates each value inside with the provided rules.
// An empty iterable is considered valid. Use the Required rule to make sure the iterable is not empty.
func Each(rules ...Rule) EachRule { _ = "STUB: not implemented"; return *new(EachRule) }

// EachRule is a validation rule that validates elements in a map/slice/array using the specified list of rules.
type EachRule struct {
	rules []Rule
}

// Validate loops through the given iterable and calls the Ozzo Validate() method for each value.
func (r EachRule) Validate(value interface{}) error { _ = "STUB: not implemented"; return nil }

// ValidateWithContext loops through the given iterable and calls the Ozzo ValidateWithContext() method for each value.
func (r EachRule) ValidateWithContext(ctx context.Context, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (r EachRule) getInterface(value reflect.Value) interface{} {
	_ = "STUB: not implemented"
	return nil
}

func (r EachRule) getString(value reflect.Value) string { _ = "STUB: not implemented"; return "" }
