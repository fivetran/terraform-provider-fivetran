package core

import (
	"fmt"
	"time"
)

// TimeOfDayWithinOffset reports whether actual is a sync start time Fivetran derives from the
// requested schedule time_of_day. The requested time is set in one-hour increments, and Fivetran
// starts the sync at an offset of up to 60 minutes within that hour and returns that actual time:
// 02:36:30 for 02:00. So a requested HH:00 matches any time in hour HH; any other requested time
// must match exactly.
func TimeOfDayWithinOffset(requested, actual string) bool {
	r, ok := parseTimeOfDay(requested)
	if !ok {
		return false
	}
	a, ok := parseTimeOfDay(actual)
	if !ok {
		return false
	}
	if r == a {
		return true
	}
	return r%time.Hour == 0 && a/time.Hour == r/time.Hour
}

func parseTimeOfDay(value string) (time.Duration, bool) {
	for _, layout := range []string{"15:04:05", "15:04"} {
		if t, err := time.Parse(layout, value); err == nil {
			return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second, true
		}
	}
	return 0, false
}

// RequestedTimeOfDay returns the schedule time_of_day to send for a planned one. Fivetran takes
// time_of_day in whole hours (00:00 to 23:00), and stores and returns the actual start time within
// that hour. A planned value can be such a stored start time (02:36:30, kept from state); the time
// it was requested as is its hour (02:00). A value that doesn't parse is returned as-is.
func RequestedTimeOfDay(planned string) string {
	t, ok := parseTimeOfDay(planned)
	if !ok {
		return planned
	}
	return fmt.Sprintf("%02d:00", int(t/time.Hour))
}
