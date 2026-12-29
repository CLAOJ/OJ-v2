// Package lunar converts between solar days and the Vietnamese lunar calendar.
//
// The calendar is reckoned at UTC+7, so it differs from the Chinese one in some
// years: Tet 2030 is a day before the Chinese new year. About every third year has a
// leap month, which repeats the number of the month before it.
package lunar

import "time"

// FirstYear and LastYear are the lunar years the table covers.
const FirstYear, LastYear = 2000, 2099

// Date is a day of the lunar calendar. It does not say whether its month is the leap one.
type Date struct{ Year, Month, Day int }

// years has one line per lunar year from FirstYear: the solar day it starts on, its leap
// month (0 = none), and the length of each month in order, + for 30 days and - for 29.
// The leap month comes right after the month it repeats. Where the table comes from and
// what it was checked against: specs/004-lunar-calendar-toggle/research.md §1.
var years = [LastYear - FirstYear + 1]struct {
	firstDay string
	leap     int
	months   string
}{
	{"2000-02-05", 0, "++--+--+-++-"},
	{"2001-01-24", 4, "++-+-+--+-+-+"},
	{"2002-02-12", 0, "++-+-+--+-+-"},
	{"2003-02-01", 0, "++-++-+--+-+"},
	{"2004-01-22", 2, "-+-++-+-+-+-+"},
	{"2005-02-09", 0, "-+-+-++-+-+-"},
	{"2006-01-29", 7, "+-+--++-++-+-"},
	{"2007-02-17", 0, "+-+--+-+++-+"},
	{"2008-02-07", 0, "+--+--+-+-++"},
	{"2009-01-26", 5, "+-+-+--+-+-++"},
	{"2010-02-14", 0, "+-+-+--+-+-+"},
	{"2011-02-03", 0, "+-++-+--+-+-"},
	{"2012-01-23", 4, "+-++-+-+-+-+-"},
	{"2013-02-10", 0, "+-+-++-+-+-+"},
	{"2014-01-31", 9, "-+-+-+-++-+-+"},
	{"2015-02-19", 0, "-+--+-+++-+-"},
	{"2016-02-08", 0, "+-+--+-++-++"},
	{"2017-01-28", 6, "-+-+--+-+-+++"},
	{"2018-02-16", 0, "-+-+--+--+++"},
	{"2019-02-05", 0, "-++-+--+--++"},
	{"2020-01-25", 4, "-+++-+--+--++"},
	{"2021-02-12", 0, "-++-+-+-+-+-"},
	{"2022-02-01", 0, "+-+-++-+-+-+"},
	{"2023-01-22", 2, "-+--++-++-+-+"},
	{"2024-02-10", 0, "-+--+-++-++-"},
	{"2025-01-29", 6, "+-+--+-+-+++-"},
	{"2026-02-17", 0, "+-+--+--+++-"},
	{"2027-02-06", 0, "++-+--+--++-"},
	{"2028-01-26", 5, "+++-+--+--++-"},
	{"2029-02-13", 0, "++-+-+-+--+-"},
	{"2030-02-02", 0, "++-++-+-+-+-"},
	{"2031-01-23", 3, "-+-++-++-+-+-"},
	{"2032-02-11", 0, "-+-+-++-++-+"},
	{"2033-01-31", 11, "-+--+-+-+++-+"},
	{"2034-02-19", 0, "-+--+--+++-+"},
	{"2035-02-08", 0, "+-+--+--++-+"},
	{"2036-01-28", 6, "++-+--+--+-++"},
	{"2037-02-15", 0, "+-++--+--+-+"},
	{"2038-02-04", 0, "+-++-+-+--+-"},
	{"2039-01-24", 5, "++-++-+-+--+-"},
	{"2040-02-12", 0, "+-++-+-++-+-"},
	{"2041-02-01", 0, "-+-+-+-+++-+"},
	{"2042-01-22", 2, "-+--+-+-++-++"},
	{"2043-02-10", 0, "-+--+--++-++"},
	{"2044-01-30", 7, "+-+--+--+-+++"},
	{"2045-02-17", 0, "+-+--+--+-++"},
	{"2046-02-06", 0, "+-+-+-+--+-+"},
	{"2047-01-26", 5, "+-++-+-+--+-+"},
	{"2048-02-14", 0, "-++-++-+--+-"},
	{"2049-02-02", 0, "+-+-++-+-++-"},
	{"2050-01-23", 3, "-+-+-+-++-++-"},
	{"2051-02-11", 0, "-+-+--++-+++"},
	{"2052-02-01", 8, "-+--+--+-+++-"},
	{"2053-02-18", 0, "++--+--+-+++"},
	{"2054-02-08", 0, "-+-+-+--+-++"},
	{"2055-01-28", 6, "-++-+-+--+-+-"},
	{"2056-02-15", 0, "++-++-+--+-+"},
	{"2057-02-04", 0, "-+-++-+-+-+-"},
	{"2058-01-24", 4, "+-+-+-++-+-+-"},
	{"2059-02-12", 0, "+-+-+-+-++-+"},
	{"2060-02-02", 0, "-+-+--+-+++-"},
	{"2061-01-21", 3, "++--+--+-+++-"},
	{"2062-02-09", 0, "++--+--+-+-+"},
	{"2063-01-29", 7, "++-+-+--+-+-+"},
	{"2064-02-17", 0, "++-+-+--+-+-"},
	{"2065-02-05", 0, "++-++--+-+-+"},
	{"2066-01-26", 5, "-+-++-+-+-+-+"},
	{"2067-02-14", 0, "-+-+-++-+-+-"},
	{"2068-02-03", 0, "+-+--++-++-+"},
	{"2069-01-23", 4, "-+-+--+-+++-+"},
	{"2070-02-11", 0, "-+-+--+-+-++"},
	{"2071-01-31", 8, "+-+-+--+-+-++"},
	{"2072-02-19", 0, "+-+-+--+--++"},
	{"2073-02-07", 0, "+-++-+--+--+"},
	{"2074-01-27", 6, "+-++-+-+-+-+-"},
	{"2075-02-15", 0, "+-+-++-+-+-+"},
	{"2076-02-05", 0, "-+-+-+-++-+-"},
	{"2077-01-24", 4, "+-+--+-++-++-"},
	{"2078-02-12", 0, "+-+--+-+-+++"},
	{"2079-02-02", 0, "-+-+--+-+-++"},
	{"2080-01-22", 3, "+-+-+---+-+++"},
	{"2081-02-09", 0, "-++-+--+--++"},
	{"2082-01-29", 7, "-++-+-+-+--++"},
	{"2083-02-17", 0, "-++-+-+-+-+-"},
	{"2084-02-06", 0, "+-+-++-+-+-+"},
	{"2085-01-26", 5, "--+-++-+-++-+"},
	{"2086-02-14", 0, "--+-+-++-++-"},
	{"2087-02-03", 0, "+-+--+-+-+++"},
	{"2088-01-24", 4, "-+-+---+-+++-"},
	{"2089-02-10", 0, "++-+---+-++-"},
	{"2090-01-30", 8, "+++-+--+--+-+"},
	{"2091-02-18", 0, "++-+-+-+--+-"},
	{"2092-02-07", 0, "++-++-+-+--+"},
	{"2093-01-27", 6, "-+-++-++-+-+-"},
	{"2094-02-15", 0, "-+-+-++-++-+"},
	{"2095-02-05", 0, "--+-+-+-+++-"},
	{"2096-01-25", 4, "+-+--+--+++-+"},
	{"2097-02-12", 0, "+-+---+-++-+"},
	{"2098-02-01", 0, "++-+---+-+-+"},
	{"2099-01-21", 2, "++-+-+--+-+-+"},
}

// month is one month of the calendar and the solar day it starts on.
type month struct {
	number, days int
	leap         bool
	start        time.Time
}

// calendar is years, with the start of every month worked out.
var calendar = func() (all [len(years)][]month) {
	for i, y := range years {
		start, err := time.Parse(time.DateOnly, y.firstDay)
		if err != nil {
			panic(err)
		}
		number := 0
		for j, length := range y.months {
			leap := y.leap > 0 && j == y.leap
			if !leap {
				number++
			}
			days := 29
			if length == '+' {
				days = 30
			}
			all[i] = append(all[i], month{number: number, days: days, leap: leap, start: start})
			start = start.AddDate(0, 0, days)
		}
	}
	return all
}()

// Solar is the solar day of d, at midnight UTC. Day 30 of a month with 29 days is its last
// day. With leap, the day is in the leap month if d.Month has one that year. It is false when
// the day does not exist or its year is not in the table.
func (d Date) Solar(leap bool) (time.Time, bool) {
	if d.Year < FirstYear || d.Year > LastYear || d.Month < 1 || d.Month > 12 || d.Day < 1 || d.Day > 30 {
		return time.Time{}, false
	}
	var found month
	for _, m := range calendar[d.Year-FirstYear] {
		if m.number == d.Month && (!m.leap || leap) {
			found = m
		}
	}
	return found.start.AddDate(0, 0, min(d.Day, found.days)-1), true
}

// FromSolar is the lunar date of a solar day given at midnight UTC. A day in a leap month
// gets the number of that month. It is false when the day is not in the table.
func FromSolar(day time.Time) (Date, bool) {
	for _, year := range []int{day.Year(), day.Year() - 1} { // a lunar year starts in January or February
		if year < FirstYear || year > LastYear {
			continue
		}
		for _, m := range calendar[year-FirstYear] {
			if since := int(day.Sub(m.start).Hours() / 24); since >= 0 && since < m.days {
				return Date{Year: year, Month: m.number, Day: since + 1}, true
			}
		}
	}
	return Date{}, false
}
