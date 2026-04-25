package domain

import (
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// Mock assert functions for testing when testify is not available
type AssertT struct {
	t *testing.T
}

func NewAssert(t *testing.T) *AssertT {
	return &AssertT{t: t}
}

func (a *AssertT) NoError(err error) {
	if err != nil {
		_, file, line, _ := runtime.Caller(1)
		a.t.Errorf("%s:%d: Expected no error, got %v", file, line, err)
	}
}

func (a *AssertT) Error(err error) {
	if err == nil {
		_, file, line, _ := runtime.Caller(1)
		a.t.Errorf("%s:%d: Expected error, got nil", file, line)
	}
}

func (a *AssertT) Contains(s, contains string) {
	if !strings.Contains(s, contains) {
		_, file, line, _ := runtime.Caller(1)
		a.t.Errorf("%s:%d: Expected '%s' to contain '%s'", file, line, s, contains)
	}
}

func (a *AssertT) Nil(obj interface{}) {
	if obj != nil && !isNil(obj) {
		_, file, line, _ := runtime.Caller(1)
		a.t.Errorf("%s:%d: Expected nil, got %v (type: %T)", file, line, obj, obj)
	}
}

func isNil(obj interface{}) bool {
	if obj == nil {
		return true
	}

	// Check for typed nil (like *SomeType(nil))
	val := reflect.ValueOf(obj)
	return val.Kind() == reflect.Ptr && val.IsNil()
}

func (a *AssertT) NotNil(obj interface{}) {
	if obj == nil {
		_, file, line, _ := runtime.Caller(1)
		a.t.Errorf("%s:%d: Expected not nil, got nil", file, line)
	}
}

func (a *AssertT) Equal(expected, actual interface{}) {
	if !reflect.DeepEqual(expected, actual) {
		_, file, line, _ := runtime.Caller(1)
		a.t.Errorf("%s:%d: Expected %v (type %T), got %v (type %T)", file, line, expected, expected, actual, actual)
	}
}

// Global assert functions that match testify API
func Assert(t *testing.T) *AssertT {
	return NewAssert(t)
}

func Require(t *testing.T) *AssertT {
	return NewAssert(t)
}
