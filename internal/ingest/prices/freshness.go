package prices

import (
	"context"
	"slices"
	"time"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
)

// Freshness reports the stored Yahoo observations for the selected manifest.
type Freshness struct {
	Manifest       string
	Target         string
	Latest         string
	Current        int
	Behind         int
	NoObservations int
	PossibleGaps   int
	GapStart       string
}

// InspectFreshness reads the market database without registering securities or
// changing sync state. Possible gaps count symbol-days, not exchange sessions.
func InspectFreshness(ctx context.Context, root appdata.Dir, manifestPath, databasePath string, now time.Time) (Freshness, error) {
	manifest, err := readManifest(root, manifestPath)
	if err != nil {
		return Freshness{}, err
	}

	var weekdays [10]string

	day := weekdayOnOrBefore(DefaultTargetDate(now))

	for index := len(weekdays) - 1; index >= 0; index-- {
		weekdays[index] = day.Format(time.DateOnly)
		day = weekdayOnOrBefore(day.AddDate(0, 0, -1))
	}

	result := Freshness{
		Manifest: manifest.Name, Target: weekdays[len(weekdays)-1], GapStart: weekdays[0],
	}

	dates, err := pricestore.InspectPriceDates(ctx, databasePath, providerYahoo, result.GapStart, result.Target)
	if err != nil {
		return Freshness{}, sqlite.SetupError(err, "Market", databasePath, setupCommand(databasePath, root.Path("market", "yahoo", "batches")))
	}

	for _, member := range manifest.Members {
		observed := dates[member.Ticker]
		switch {
		case observed.Latest == "":
			result.NoObservations++

			continue
		case observed.Latest < result.Target:
			result.Behind++
		default:
			result.Current++
		}

		result.Latest = max(result.Latest, observed.Latest)
		first, _ := slices.BinarySearch(weekdays[:], observed.First)
		result.PossibleGaps += len(weekdays) - first - observed.RecentWeekdays
	}

	return result, nil
}

func weekdayOnOrBefore(day time.Time) time.Time {
	for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		day = day.AddDate(0, 0, -1)
	}

	return day
}
