package location

import (
	"errors"
	"sort"
	"strings"
)

type Location struct {
	BusID      string  `json:"bus_id"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	RecordedAt int64   `json:"recorded_at"`
}

func ValidateLocation(location Location) error {
	if strings.TrimSpace(location.BusID) == "" {
		return errors.New("bus_id is required")
	}
	if location.Latitude < -90 || location.Latitude > 90 {
		return errors.New("latitude is out of range")
	}
	if location.Longitude < -180 || location.Longitude > 180 {
		return errors.New("longitude is out of range")
	}
	if location.RecordedAt <= 0 {
		return errors.New("recorded_at is required")
	}
	return nil
}

func sampleLocations() []Location {
	return []Location{
		{BusID: "KRD-014", Latitude: -6.9842, Longitude: 110.4090, RecordedAt: 1796086809},
		{BusID: "KRD-014", Latitude: -6.9850, Longitude: 110.4088, RecordedAt: 1796086800},
		{BusID: "KRD-014", Latitude: -6.9840, Longitude: 110.4090, RecordedAt: 1796086812},
		{BusID: "KRD-014", Latitude: -6.9848, Longitude: 110.4089, RecordedAt: 1796086803},
		{BusID: "KRD-014", Latitude: -6.9845, Longitude: 110.4090, RecordedAt: 1796086806},
	}
}

func Latest(locations []Location) (Location, bool) {
	if len(locations) == 0 {
		return Location{}, false
	}

	latest := locations[0]
	for _, loc := range locations[1:] {
		if loc.RecordedAt > latest.RecordedAt {
			latest = loc
		}
	}

	return latest, true
}

func InRange(locations []Location, start, end int64) []Location {
	result := []Location{}

	for _, loc := range locations {
		if loc.RecordedAt >= start && loc.RecordedAt <= end {
			result = append(result, loc)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].RecordedAt < result[j].RecordedAt
	})

	return result
}
