package core

import "testing"

func TestTimeOfDayWithinOffset(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		requested, actual string
		want              bool
	}{
		{"02:00", "02:00", true},
		{"02:00", "02:00:00", true},
		{"02:00", "02:36:30", true},
		{"02:00", "02:59:59", true},
		{"23:00", "23:40:10", true},
		{"00:00", "00:12:00", true},
		// the next hour is another requested time: 01:00 -> 02:00 is a change
		{"02:00", "03:00", false},
		{"01:00", "02:00", false},
		{"02:00", "01:59:59", false},
		{"02:00", "05:12:00", false},
		// a requested time that isn't on the hour must match exactly
		{"02:30", "02:36:30", false},
		{"02:36:30", "02:36:30", true},
		{"not-a-time", "02:00", false},
		{"02:00", "", false},
	} {
		if got := TimeOfDayWithinOffset(tt.requested, tt.actual); got != tt.want {
			t.Errorf("TimeOfDayWithinOffset(%q, %q) = %v, want %v", tt.requested, tt.actual, got, tt.want)
		}
	}
}

func TestRequestedTimeOfDay(t *testing.T) {
	t.Parallel()
	for planned, want := range map[string]string{
		"02:00":      "02:00",
		"02:36:30":   "02:00",
		"23:59:59":   "23:00",
		"00:12":      "00:00",
		"not-a-time": "not-a-time",
	} {
		if got := RequestedTimeOfDay(planned); got != want {
			t.Errorf("RequestedTimeOfDay(%q) = %q, want %q", planned, got, want)
		}
	}
}
