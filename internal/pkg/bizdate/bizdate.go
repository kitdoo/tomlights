// Package bizdate maps instants to business days in the shop's time zone
// (Europe/Belgrade).
package bizdate

import (
	"time"

	_ "time/tzdata" // the runtime image may lack a zoneinfo database
)

// Location is the business time zone.
var Location = mustLoad("Europe/Belgrade")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// StartOfDay returns midnight (business time) of t's business day, in UTC.
func StartOfDay(t time.Time) time.Time {
	l := t.In(Location)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, Location).UTC()
}

// Year is t's calendar year in business time.
func Year(t time.Time) int { return t.In(Location).Year() }

// PricingMoment picks the instant at which a day's price applies: now when
// day is today, otherwise the last second of that day.
func PricingMoment(day, now time.Time) time.Time {
	start := StartOfDay(day)
	end := start.In(Location).AddDate(0, 0, 1).Add(-time.Second).UTC()
	if !now.Before(start) && !now.After(end) {
		return now.UTC()
	}
	return end
}
