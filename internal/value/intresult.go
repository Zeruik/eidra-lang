package value

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"strconv"
)

// The existing value tag separates the result payload from scalar operations.
func success(n int64) Value     { return Value{T: core.IntResult, B: true, I: n} }
func failure(code string) Value { return Value{T: core.IntResult, S: code} }

func validCode(s string) bool {
	if len(s) == 0 || len(s) > 32 || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

func readInt(s string) Value {
	if s == "" {
		return failure("empty")
	}
	if s == "0" {
		return success(0)
	}
	digits := s
	if s[0] == '-' {
		digits = s[1:]
	}
	if len(digits) == 0 || digits[0] == '0' {
		return failure("syntax")
	}
	// Syntax takes precedence over overflow, even after a long digit prefix.
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return failure("syntax")
		}
	}
	if len(digits) > 19 {
		return failure("overflow")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return failure("overflow")
	}
	return success(n)
}
