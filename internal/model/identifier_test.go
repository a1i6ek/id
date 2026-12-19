package model

import "testing"

func TestParseIdentifierTellsAddressesFromNumbers(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		typed string
		kind  IdentifierKind
		value string
	}{
		{"an address", "Ada@Example.com", IdentifierEmail, "ada@example.com"},
		{"an address with spaces around it", "  ada@example.com ", IdentifierEmail, "ada@example.com"},
		{"an international number", "+996 555 123 456", IdentifierPhone, "+996555123456"},
		{"a number with 00", "00996555123456", IdentifierPhone, "+996555123456"},
		{"a number with brackets and dashes", "+1 (415) 555-0100", IdentifierPhone, "+14155550100"},
		{"a number without its country code", "0555123456", "", ""},
		{"a name and an address", "Ada <ada@example.com>", "", ""},
		{"two addresses", "a@example.com, b@example.com", "", ""},
		{"an @ alone", "@", "", ""},
		{"letters", "ada", "", ""},
		{"nothing", "   ", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			kind, value, err := ParseIdentifier(tc.typed)
			if tc.kind == "" {
				if err == nil {
					t.Fatalf("ParseIdentifier(%q) = %s %q, want refused", tc.typed, kind, value)
				}
				return
			}
			if err != nil || kind != tc.kind || value != tc.value {
				t.Fatalf("ParseIdentifier(%q) = %s %q %v, want %s %q", tc.typed, kind, value, err, tc.kind, tc.value)
			}
		})
	}
}
