package regional

import "time"

// DayStart finds the first instant of a calendar date, including zones whose
// clocks change at midnight. A local midnight is not always a valid wall time.
func DayStart(year int, month time.Month, day int, loc *time.Location) time.Time {
	noon := time.Date(year, month, day, 12, 0, 0, 0, loc)
	target := year*10000 + int(month)*100 + day
	low, high := noon.Unix()-36*3600, noon.Unix()+36*3600
	for high-low > 1 {
		mid := low + (high-low)/2
		t := time.Unix(mid, 0).In(loc)
		date := t.Year()*10000 + int(t.Month())*100 + t.Day()
		if date >= target {
			high = mid
		} else {
			low = mid
		}
	}
	return time.Unix(high, 0).In(loc)
}
func NextDay(start time.Time, loc *time.Location) time.Time {
	local := start.In(loc)
	date := time.Date(local.Year(), local.Month(), local.Day()+1, 12, 0, 0, 0, time.UTC)
	return DayStart(date.Year(), date.Month(), date.Day(), loc)
}
