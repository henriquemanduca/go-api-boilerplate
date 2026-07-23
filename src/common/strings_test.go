package common

import (
	"regexp"
	"testing"
)

func TestGenerateNumericCode_ProducesRequestedNumberOfDigits(t *testing.T) {
	code, err := generateNumericCode(6)
	if err != nil {
		t.Fatalf("generateNumericCode returned an error: %v", err)
	}

	if !regexp.MustCompile(`^[1-9][0-9]{5}$`).MatchString(code) {
		t.Fatalf("generateNumericCode returned %q, want a six-digit code", code)
	}
}

func TestGenerateNumericCode_RejectsNonPositiveDigits(t *testing.T) {
	_, err := generateNumericCode(0)
	if err == nil {
		t.Fatal("generateNumericCode returned nil error for zero digits")
	}
}
