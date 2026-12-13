package cron

import "testing"

func TestToQuartz(t *testing.T) {
	tests := []struct{ in, want string }{
		{"0 3 * * *", "0 0 3 * * ? *"},
		{"*/15 * * * *", "0 */15 * * * ? *"},
		{"0 9-17 * * *", "0 0 9-17 * * ? *"},
		{"30 2 1,15 * *", "0 30 2 1,15 * ? *"},
		{"0 0 1 jan-mar/2 *", "0 0 0 1 JAN-MAR/2 ? *"},
		// Quartz counts weekdays from 1 for Sunday, so names are used instead.
		{"0 3 * * 1-5", "0 0 3 ? * MON-FRI *"},
		{"0 3 * * mon-fri", "0 0 3 ? * MON-FRI *"},
		{"0 3 * * 0", "0 0 3 ? * SUN *"},
		{"0 3 * * 7", "0 0 3 ? * SUN *"},
		{"0 3 * * 6,0", "0 0 3 ? * SUN,SAT *"},
		{"0 3 * * 5-7", "0 0 3 ? * SUN,FRI-SAT *"},
		{"0 3 * * */2", "0 0 3 ? * SUN,TUE,THU,SAT *"},
		{"0 3 * * 0-6", "0 0 3 * * ? *"},
		{"  0  3 * *  * ", "0 0 3 * * ? *"},
		// Already Quartz.
		{"0 0 3 ? * MON#1", "0 0 3 ? * MON#1"},
		{"0 0 3 L * ? *", "0 0 3 L * ? *"},
	}
	for _, tt := range tests {
		if got, err := ToQuartz(tt.in); err != nil || got != tt.want {
			t.Errorf("ToQuartz(%q) = %q, %v; want %q", tt.in, got, err, tt.want)
		}
	}
}

func TestToQuartzErrors(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", "expected 5 fields (minute, hour, day of month, month, day of week), got 0"},
		{"0 3 * *", "expected 5 fields (minute, hour, day of month, month, day of week), got 4"},
		{"@daily", "expected 5 fields (minute, hour, day of month, month, day of week), got 1"},
		{"60 3 * * *", `invalid minute "60": must be from 0 to 59`},
		{"0 24 * * *", `invalid hour "24": must be from 0 to 23`},
		{"0 3 0 * *", `invalid day of month "0": must be from 1 to 31`},
		{"0 3 * 13 *", `invalid month "13": must be from 1 to 12`},
		{"0 3 * * 8", `invalid day of week "8": must be from 0 to 7`},
		{"0 3 * * fry", `invalid day of week "fry": must be from 0 to 7`},
		{"0 17-9 * * *", `invalid hour "17-9": the range is backwards`},
		{"*/0 * * * *", `invalid minute "*/0": the step must be from 1 to 59`},
		{"*/90 * * * *", `invalid minute "*/90": the step must be from 1 to 59`},
		{"1,,2 * * * *", `invalid minute "": must be from 0 to 59`},
		{"0 3 1 * 1", "Bitbucket can't combine a day of the month with a day of the week; create a schedule for each"},
	}
	for _, tt := range tests {
		if got, err := ToQuartz(tt.in); err == nil || err.Error() != tt.want {
			t.Errorf("ToQuartz(%q) = %q, %v; want error %q", tt.in, got, err, tt.want)
		}
	}
}

func TestFromQuartz(t *testing.T) {
	tests := []struct{ in, want string }{
		{"0 0 3 * * ? *", "0 3 * * *"},
		{"0 0 3 * * ?", "0 3 * * *"},
		{"0 */15 * * * ? *", "*/15 * * * *"},
		{"0 0 3 1 1 ? *", "0 3 1 1 *"},
		{"0 0 3 ? * MON-FRI *", "0 3 * * 1-5"},
		{"0 0 3 ? * 2 *", "0 3 * * 1"}, // Quartz's 2 is Monday
		{"0 0 3 ? * 2-6 *", "0 3 * * 1-5"},
		{"0 0 3 ? * 1,7 *", "0 3 * * 0,6"},
		{"0 0 3 ? * FRI-MON *", "0 3 * * 0-1,5-6"},
		{"0 0 3 ? * * *", "0 3 * * *"},
		// No equivalent: shown as they are.
		{"30 0 3 * * ? *", "30 0 3 * * ? *"},
		{"0 0 3 * * ? 2027", "0 0 3 * * ? 2027"},
		{"0 0 3 L * ? *", "0 0 3 L * ? *"},
		{"0 0 3 15W * ? *", "0 0 3 15W * ? *"},
		{"0 0 3 ? * MON#1 *", "0 0 3 ? * MON#1 *"},
		{"0 0 3 ? * 6L *", "0 0 3 ? * 6L *"},
		{"0 0 3 ? * 2/2 *", "0 0 3 ? * 2/2 *"},
		{"odd", "odd"},
	}
	for _, tt := range tests {
		if got := FromQuartz(tt.in); got != tt.want {
			t.Errorf("FromQuartz(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
