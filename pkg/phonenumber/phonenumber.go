package phonenumber

import (
	"regexp"
	"strconv"
)

// IsValid checks if a phone number is valid.
// A valid phone number:
// - starts with "09"
// - contains exactly 11 digits
func IsValid(phone string) bool {
	pattern := `^09\d{9}$`

	match, err := regexp.MatchString(pattern, phone)
	if err != nil || !match {
		return false
	}

	// Optional: double-check if the digits after "09" are numeric
	numberPart := phone[2:]
	_, err = strconv.Atoi(numberPart)
	if err != nil {
		return false
	}

	return true
}
