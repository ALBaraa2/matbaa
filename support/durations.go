package support

import (
	"fmt"
	"strings"
	"time"
)

// FormatDuration writes a duration the way the pages do (resources/js/lib/tracking.ts),
// such as "ساعتان و30 دقيقة" or "يوم و3 ساعات"...
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return "أقل من دقيقة"
	}

	days := int(d / (24 * time.Hour))
	hours := int(d % (24 * time.Hour) / time.Hour)
	minutes := int(d % time.Hour / time.Minute)

	var parts []string
	if days > 0 {
		parts = append(parts, count(days, "يوم", "يومان", "أيام", "يوماً"))
		if hours > 0 {
			parts = append(parts, count(hours, "ساعة", "ساعتان", "ساعات", "ساعة"))
		}
	} else {
		if hours > 0 {
			parts = append(parts, count(hours, "ساعة", "ساعتان", "ساعات", "ساعة"))
		}
		if minutes > 0 {
			parts = append(parts, count(minutes, "دقيقة", "دقيقتان", "دقائق", "دقيقة"))
		}
	}

	return strings.Join(parts, " و")
}

// count picks the Arabic form for a number: one and two have their own words, and 3-10 take the plural.
func count(n int, one, two, few, many string) string {
	switch {
	case n == 1:
		return one
	case n == 2:
		return two
	case n <= 10:
		return fmt.Sprintf("%d %s", n, few)
	default:
		return fmt.Sprintf("%d %s", n, many)
	}
}
