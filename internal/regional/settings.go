package regional

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

type Settings struct {
	Timezone   string `json:"timezone"`
	DateFormat string `json:"date_format"`
	TimeFormat string `json:"time_format"`
}

func Default() Settings { return Settings{"UTC", "MMM D, YYYY", "24h"} }
func Normalize(s Settings) Settings {
	d := Default()
	if s.Timezone != "" {
		d.Timezone = s.Timezone
	}
	if s.DateFormat != "" {
		d.DateFormat = s.DateFormat
	}
	if s.TimeFormat != "" {
		d.TimeFormat = s.TimeFormat
	}
	return d
}
func Validate(input, fallback Settings) (Settings, error) {
	s := Normalize(fallback)
	if input.Timezone != "" {
		s.Timezone = strings.TrimSpace(input.Timezone)
	}
	if input.DateFormat != "" {
		s.DateFormat = input.DateFormat
	}
	if input.TimeFormat != "" {
		s.TimeFormat = input.TimeFormat
	}
	if s.Timezone == "Local" {
		return s, fmt.Errorf("choose an IANA timezone")
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil {
		return s, fmt.Errorf("invalid timezone: %s", s.Timezone)
	}
	switch s.DateFormat {
	case "MMM D, YYYY", "DD/MM/YYYY", "MM/DD/YYYY", "YYYY-MM-DD", "D MMMM YYYY":
	default:
		return s, fmt.Errorf("invalid date format")
	}
	if s.TimeFormat != "12h" && s.TimeFormat != "24h" {
		return s, fmt.Errorf("invalid time format")
	}
	return s, nil
}
func (s Settings) Location() *time.Location {
	loc, err := time.LoadLocation(Normalize(s).Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}
func (s Settings) Date(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	s = Normalize(s)
	layouts := map[string]string{"MMM D, YYYY": "Jan 2, 2006", "DD/MM/YYYY": "02/01/2006", "MM/DD/YYYY": "01/02/2006", "YYYY-MM-DD": "2006-01-02", "D MMMM YYYY": "2 January 2006"}
	return value.In(s.Location()).Format(layouts[s.DateFormat])
}

// Offset-bearing inputs identify an instant. Wall-clock inputs use the site's zone;
// gaps and repeated times require an explicit offset rather than a guessed instant.
func ParseDateTime(value string, s Settings) (time.Time, error) {
	value = strings.TrimSpace(value)
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.UTC(), nil
	}
	var wall time.Time
	var err error
	for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04"} {
		wall, err = time.Parse(layout, value)
		if err == nil {
			break
		}
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date and time")
	}
	loc := s.Location()
	candidates := map[int64]time.Time{}
	for hours := -48; hours <= 48; hours += 3 {
		_, offset := wall.Add(time.Duration(hours) * time.Hour).In(loc).Zone()
		candidate := wall.Add(-time.Duration(offset) * time.Second)
		if candidate.In(loc).Format("2006-01-02T15:04:05.999999999") == wall.Format("2006-01-02T15:04:05.999999999") {
			candidates[candidate.UnixNano()] = candidate.UTC()
		}
	}
	if len(candidates) == 0 {
		return time.Time{}, fmt.Errorf("this time does not exist in %s because the clocks change", Normalize(s).Timezone)
	}
	if len(candidates) > 1 {
		return time.Time{}, fmt.Errorf("this time occurs twice in %s; choose another time or supply an explicit UTC offset", Normalize(s).Timezone)
	}
	for _, candidate := range candidates {
		return candidate, nil
	}
	panic("unreachable")
}
