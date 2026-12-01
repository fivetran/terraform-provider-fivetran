package model

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestScheduleTimeOfDayValue(t *testing.T) {
	t.Parallel()
	existing := func(timeOfDay attr.Value) types.Object {
		values := map[string]attr.Value{
			"schedule_type": types.StringValue("TIME_OF_DAY"),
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
