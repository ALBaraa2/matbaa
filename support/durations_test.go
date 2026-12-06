package support

import (
	"testing"
	"time"
)

func TestFormatDuration(t *testing.T) {
	cases := map[time.Duration]string{
		30 * time.Second:                 "أقل من دقيقة",
		time.Minute:                      "دقيقة",
		2 * time.Minute:                  "دقيقتان",
		2*time.Hour + 30*time.Minute:     "ساعتان و30 دقيقة",
		5 * time.Hour:                    "5 ساعات",
		27 * time.Hour:                   "يوم و3 ساعات",
		11*24*time.Hour + 15*time.Minute: "11 يوماً",
	}
	for d, want := range cases {
		if got := FormatDuration(d); got != want {
			t.Errorf("FormatDuration(%v) = %q, want %q", d, got, want)
		}
	}
}
