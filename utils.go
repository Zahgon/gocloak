package gocloak

import (
	"context"

	"github.com/opentracing/opentracing-go"
)

type contextKey string

var tracerContextKey = contextKey("tracer")

// Ptr returns a pointer to the given value of any type.
func Ptr[T any](v T) *T {
	_ = "STUB: not implemented"

	// StringP returns a pointer of a string variable
	return nil
}

func StringP(value string) *string {
	_ = "STUB: not implemented"

	// PString returns a string value from a pointer
	return nil
}

func PString(value *string) string { _ = "STUB: not implemented"; return "" }

// BoolP returns a pointer of a boolean variable
func BoolP(value bool) *bool {
	_ = "STUB: not implemented"

	// PBool returns a boolean value from a pointer
	return nil
}

func PBool(value *bool) bool { _ = "STUB: not implemented"; return false }

// IntP returns a pointer of an integer variable
func IntP(value int) *int {
	_ = "STUB: not implemented"

	// Int32P returns a pointer of an int32 variable
	return nil
}

func Int32P(value int32) *int32 {
	_ = "STUB: not implemented"

	// Int64P returns a pointer of an int64 variable
	return nil
}

func Int64P(value int64) *int64 {
	_ = "STUB: not implemented"

	// PInt returns an integer value from a pointer
	return nil
}

func PInt(value *int) int { _ = "STUB: not implemented"; return 0 }

// PInt32 returns an int32 value from a pointer
func PInt32(value *int32) int32 { _ = "STUB: not implemented"; return 0 }

// PInt64 returns an int64 value from a pointer
func PInt64(value *int64) int64 { _ = "STUB: not implemented"; return 0 }

// Float32P returns a pointer of a float32 variable
func Float32P(value float32) *float32 {
	_ = "STUB: not implemented"

	// Float64P returns a pointer of a float64 variable
	return nil
}

func Float64P(value float64) *float64 {
	_ = "STUB: not implemented"

	// PFloat32 returns a float32 value from a pointer
	return nil
}

func PFloat32(value *float32) float32 { _ = "STUB: not implemented"; return 0 }

// PFloat64 returns a float64 value from a pointer
func PFloat64(value *float64) float64 { _ = "STUB: not implemented"; return 0 }

// NilOrEmpty returns true if string pointer is nil or the string is empty.
func NilOrEmpty(value *string) bool { _ = "STUB: not implemented"; return false }

// NilOrEmptyArray returns true if the slice is empty or its first element is an empty string.
func NilOrEmptyArray(value []string) bool { _ = "STUB: not implemented"; return false }

// PStringSlice returns the slice as-is, or an empty slice if nil.
func PStringSlice(value []string) []string { _ = "STUB: not implemented"; return nil }

// NilOrEmptySlice returns true if the slice is nil or empty.
func NilOrEmptySlice(value []string) bool { _ = "STUB: not implemented"; return false }

// WithTracer generates a context that has a tracer attached
func WithTracer(ctx context.Context, tracer opentracing.Tracer) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}
