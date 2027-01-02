package account

import (
	"strings"
	"testing"
)

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		valid    bool
	}{
		{"Normal", "Yumee", "Yumee", true},
		{"Underscore", "Dango_07", "Dango_07", true},
		{"Japanese", "だんご", "だんご", true},
		{"Hindi", "यूमी", "यूमी", true},
		{"Whitespace", "  Yumee  ", "Yumee", true},
		{"Minimum", "abc", "abc", true},
		{"Maximum", strings.Repeat("a", 24), strings.Repeat("a", 24), true},
		{"Empty", "", "", false},
		{"Too short", "ab", "", false},
		{"Too long", strings.Repeat("a", 25), "", false},
		{"Special character", "Yumee@", "", false},
		{"Leading underscore", "_Yumee", "", false},
		{"Internal space", "Dango Kuon", "", false},
		{"Emoji", "Yumee🍡", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ValidateUsername(tt.input)

			if (err == nil) != tt.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}

			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		valid    bool
	}{
		{"Normal", "yumee@example.com", "yumee@example.com", true},
		{"Uppercase", "Yumee@Example.COM", "yumee@example.com", true},
		{"Whitespace", "  a@example.com  ", "a@example.com", true},
		{"Plus alias", "a+game@example.com", "a+game@example.com", true},
		{"Empty", "", "", false},
		{"No domain", "yumee@", "", false},
		{"No username", "@example.com", "", false},
		{"Missing at", "example.com", "", false},
		{"Double at", "a@@example.com", "", false},
		{"Display name", "Yumee <a@example.com>", "", false},
		{"Too long", strings.Repeat("a", 255), "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ValidateEmail(tt.input)

			if (err == nil) != tt.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}

			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{"Normal", "DangoKuon@2027!!", true},
		{"Minimum", strings.Repeat("a", 15), true},
		{"Maximum", strings.Repeat("a", 128), true},
		{"Unicode", strings.Repeat("桜", 15), true},
		{"Passphrase", "my little dango game", true},
		{"Empty", "", false},
		{"Too short", strings.Repeat("a", 14), false},
		{"Too long", strings.Repeat("a", 129), false},
		{"Invalid UTF8", string([]byte{0xff}), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.input)

			if (err == nil) != tt.valid {
				t.Fatalf("unexpected validation result: %v", err)
			}
		})
	}
}
