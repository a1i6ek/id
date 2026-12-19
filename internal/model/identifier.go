package model

import (
	"errors"
	"net/mail"
	"strings"
)

// IdentifierKind is what a person typed to sign in: an address or a number.
type IdentifierKind string

const (
	IdentifierEmail IdentifierKind = "email"
	IdentifierPhone IdentifierKind = "phone"
)

// MaxIdentifierLength is the longest identifier taken: an address's limit.
const MaxIdentifierLength = 255

// ErrIdentifierInvalid is neither an address nor an international number.
var ErrIdentifierInvalid = errors.New("type an email address, or a phone number with its country code")

// ParseIdentifier says what one sign-in field holds (ADR 0030): anything with
// an @ is an address, anything else a number in E.164. The sign-in page
// guesses as it is typed; this is the answer that counts.
func ParseIdentifier(typed string) (IdentifierKind, string, error) {
	typed = strings.TrimSpace(typed)
	if typed == "" || len(typed) > MaxIdentifierLength {
		return "", "", ErrIdentifierInvalid
	}

	if strings.Contains(typed, "@") {
		// A bare address only: no name, no angle brackets, no list.
		parsed, err := mail.ParseAddress(typed)
		if err != nil || parsed.Address != typed || parsed.Name != "" {
			return "", "", ErrIdentifierInvalid
		}
		return IdentifierEmail, NormalizeEmail(typed), nil
	}

	number, err := NormalizePhone(typed)
	if err != nil {
		return "", "", ErrIdentifierInvalid
	}
	return IdentifierPhone, number, nil
}
