package forex

import "time"

// publicationDay returns true if the given date is a TARGET publication day.
func publicationDay(date time.Time) bool {
	if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
		return false
	}

	year, month, day := date.Date()
	if year < 1999 {
		return true
	}

	// TARGET used a reduced holiday schedule in its first year.
	if year == 1999 {
		return (month != time.January || day != 1) &&
			(month != time.December || day != 25 && day != 31)
	}

	switch {
	case month == time.January && day == 1,
		month == time.May && day == 1,
		month == time.December && (day == 25 || day == 26 || year == 2001 && day == 31):
		return false
	case month == time.March || month == time.April:
		easter := easterSunday(year)

		return date.YearDay() != easter.AddDate(0, 0, -2).YearDay() &&
			date.YearDay() != easter.AddDate(0, 0, 1).YearDay()
	default:
		return true
	}
}

// easterSunday uses the Meeus/Jones/Butcher Gregorian computus.
func easterSunday(year int) time.Time {
	a := year % 19
	b, c := year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	days := h + l - 7*m + 114

	return time.Date(year, time.Month(days/31), days%31+1, 0, 0, 0, 0, time.UTC)
}
