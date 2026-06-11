package service

import (
	"time"
)

// CalculateAge determines the exact age based on a given date of birth.
func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// Adjust the age downward if the birthday hasn't happened yet this year.
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	// Edge case: Prevent negative ages if a future date is somehow passed.
	if age < 0 {
		return 0
	}

	return age
}