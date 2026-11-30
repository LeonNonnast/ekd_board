package kpi

import (
	"errors"
	"time"
)

type Period struct {
	Start time.Time
	End   time.Time
}

// LocalPeriod returns the enclosing local calendar interval as UTC [start,end).
// Repeated DST hours remain distinct; day/week/month/year use calendar arithmetic.
func LocalPeriod(at time.Time, zone, dimension string) (Period, error) {
	if zone == "" || zone == "Local" {
		return Period{}, errors.New("explicit IANA timezone required")
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return Period{}, err
	}
	local := at.In(loc)
	y, m, d := local.Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, loc)
	var start, end time.Time
	switch dimension {
	case "hour":
		_, offset := local.Zone()
		start = time.Date(y, m, d, local.Hour(), 0, 0, 0, time.FixedZone("", offset))
		end = start.Add(time.Hour)
		zoneStart, zoneEnd := local.ZoneBounds()
		if !zoneStart.IsZero() && zoneStart.After(start) {
			start = zoneStart
		}
		if !zoneEnd.IsZero() && zoneEnd.Before(end) {
			end = zoneEnd
		}
	case "day":
		start = midnight
		end = start.AddDate(0, 0, 1)
	case "week":
		delta := (int(local.Weekday()) + 6) % 7
		start = midnight.AddDate(0, 0, -delta)
		end = start.AddDate(0, 0, 7)
	case "month":
		start = time.Date(y, m, 1, 0, 0, 0, 0, loc)
		end = start.AddDate(0, 1, 0)
	case "year":
		start = time.Date(y, 1, 1, 0, 0, 0, 0, loc)
		end = start.AddDate(1, 0, 0)
	default:
		return Period{}, errors.New("unknown calendar dimension")
	}
	return Period{start.UTC(), end.UTC()}, nil
}
