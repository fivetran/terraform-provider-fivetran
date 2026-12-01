package model

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTimeOfDayWithinOffset(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		requested, actual string
		want              bool
	}{
		{"02:00", "02:00", true},
		{"02:00", "02:36:30", true},
		{"02:00", "03:00", true},
		{"02:00", "03:00:01", false},
		{"02:00", "01:59:59", false},
		{"02:00", "05:12:00", false},
		{"23:00", "23:40:10", true},
		{"23:30", "00:10:00", true},
		{"02:36:30", "02:36:30", true},
		{"not-a-time", "02:00", false},
		{"02:00", "", false},
	} {
		if got := timeOfDayWithinOffset(tt.requested, tt.actual); got != tt.want {
			t.Errorf("timeOfDayWithinOffset(%q, %q) = %v, want %v", tt.requested, tt.actual, got, tt.want)
		}
	}
}

func TestScheduleTimeOfDayValue(t *testing.T) {
	t.Parallel()
	existing := func(timeOfDay attr.Value) types.Object {
		values := map[string]attr.Value{
			"schedule_type": types.StringValue("DAILY"),
			"interval":      types.Int64Null(),
			"time_of_day":   timeOfDay,
			"cron":          types.StringNull(),
			"days_of_week":  types.SetNull(types.StringType),
		}
		return types.ObjectValueMust(ConnectionV2ScheduleAttrTypes(), values)
	}
	for _, tt := range []struct {
		name     string
		remote   string
		existing types.Object
		want     string
	}{
		{"offset kept as configured", "02:36:30", existing(types.StringValue("02:00")), "02:00"},
		{"changed outside Terraform", "05:12:00", existing(types.StringValue("02:00")), "05:12:00"},
		{"no existing time", "02:36:30", existing(types.StringNull()), "02:36:30"},
		{"unknown existing time", "02:36:30", existing(types.StringUnknown()), "02:36:30"},
	} {
		if got := scheduleTimeOfDayValue(tt.remote, tt.existing); got.ValueString() != tt.want {
			t.Errorf("%s: scheduleTimeOfDayValue() = %q, want %q", tt.name, got.ValueString(), tt.want)
		}
	}
}
