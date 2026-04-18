package utils

import (
	"fmt"
	"time"
)

const monthLayout = "01-2006"

func ParseMonth(value string) (time.Time, error) {
	t, err := time.Parse(monthLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("date must be in MM-YYYY format")
	}

	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

func FormatMonth(t time.Time) string {
	return t.Format(monthLayout)
}
