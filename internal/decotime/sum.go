package decotime

import(
	"time"
)

func StartOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
}

func RecentDay(day int) time.Time {
	now := time.Now()
	date := now.AddDate(0,0,-day)
	return date
}
