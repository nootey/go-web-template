package utils

import (
	"go-web-template/internal/apperr"
	"net/mail"
	"strings"
	"unicode/utf8"
)

const maxEmailLength = 255

var errInvalidEmail = apperr.New(apperr.KindValidation, "please enter a valid email address")

// NormalizeEmail returns the form in which new emails are stored.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ParseEmail normalizes a bare email address and rejects one with an invalid format.
func ParseEmail(raw string) (string, error) {
	email := NormalizeEmail(raw)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || utf8.RuneCountInString(email) > maxEmailLength {
		return "", errInvalidEmail
	}
	return email, nil
}
