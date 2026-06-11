package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Birthday already passed this year",
			dob:      now.AddDate(-30, -1, 0), // 30 years and 1 month ago
			expected: 30,
		},
		{
			name:     "Birthday has not happened yet this year",
			dob:      now.AddDate(-30, 1, 0), // 30 years ago, but 1 month in the future
			expected: 29,
		},
		{
			name:     "Born exactly today",
			dob:      now,
			expected: 0,
		},
		{
			name:     "Future date (Invalid but handled)",
			dob:      now.AddDate(1, 0, 0), // 1 year in the future
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := CalculateAge(tc.dob)
			if result != tc.expected {
				t.Errorf("expected %d, got %d for case: %s", tc.expected, result, tc.name)
			}
		})
	}
}