package conv

import (
	"fmt"
	"math"
	"strconv"
)

// --- Integer to String ---

// IntToString converts int to string (Standard Itoa).
func IntToString(n int) string {
	return strconv.Itoa(n)
}

// Int64ToString converts int64 to string (useful for database IDs).
func Int64ToString(n int64) string {
	return strconv.FormatInt(n, 10)
}

// --- String to Numbers ---

// StringToInt converts string to int, returns 0 if it fails.
func StringToInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

// StringToFloat64 converts string to float64 (useful for prices/lat-long).
func StringToFloat64(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// --- Float to String ---

// FloatToString converts float64 to string with specific precision.
// Example: 12.345 -> "12.35" (if precision is 2)
func FloatToString(f float64, precision int) string {
	shift := math.Pow(10, float64(precision))
	// Rounding half up: floor(f * 10^n + 0.5) / 10^n
	rounded := math.Floor(f*shift+0.5) / shift
	return fmt.Sprintf("%.*f", precision, rounded)
}

// --- Boolean Conversions ---

// BoolToString converts bool to "true" or "false".
func BoolToString(b bool) string {
	return strconv.FormatBool(b)
}

// StringToBool converts "1", "t", "true" to true and "0", "f", "false" to false.
func StringToBool(s string) bool {
	b, _ := strconv.ParseBool(s)
	return b
}

// --- Interface/Any (The "Catch-All") ---

// AnyToString converts any basic type to a string using fmt.
// Good for quick logging or debugging.
func AnyToString(val any) string {
	return fmt.Sprintf("%v", val)
}
