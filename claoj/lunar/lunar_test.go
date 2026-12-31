package lunar

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func solar(t *testing.T, d Date, leap bool) string {
	t.Helper()
	day, ok := d.Solar(leap)
	require.True(t, ok, "%v", d)
	return day.Format(time.DateOnly)
}

// The months of a year reach exactly to the next one, so no line can be off by a day alone.
func TestYearsJoin(t *testing.T) {
	for i, y := range years {
		require.Len(t, y.months, map[bool]int{false: 12, true: 13}[y.leap > 0], y.firstDay)
		require.Equal(t, FirstYear+i, calendar[i][0].start.Year(), y.firstDay)
		if i+1 < len(years) {
			last := calendar[i][len(calendar[i])-1]
			require.Equal(t, years[i+1].firstDay, last.start.AddDate(0, 0, last.days).Format(time.DateOnly), y.firstDay)
		}
	}
}

// The days the site used before the table, 2027 to 2040: Tet, Gio To (10/3) and Trung Thu (15/8).
func TestFestivals(t *testing.T) {
	for i, want := range [][3]string{
		{"2027-02-06", "2027-04-16", "2027-09-15"}, {"2028-01-26", "2028-04-04", "2028-10-03"},
		{"2029-02-13", "2029-04-23", "2029-09-22"}, {"2030-02-02", "2030-04-12", "2030-09-12"},
		{"2031-01-23", "2031-04-01", "2031-10-01"}, {"2032-02-11", "2032-04-19", "2032-09-19"},
		{"2033-01-31", "2033-04-09", "2033-09-08"}, {"2034-02-19", "2034-04-28", "2034-09-26"},
		{"2035-02-08", "2035-04-17", "2035-09-16"}, {"2036-01-28", "2036-04-06", "2036-10-04"},
		{"2037-02-15", "2037-04-24", "2037-09-24"}, {"2038-02-04", "2038-04-13", "2038-09-13"},
		{"2039-01-24", "2039-04-03", "2039-10-02"}, {"2040-02-12", "2040-04-20", "2040-09-20"},
	} {
		y := 2027 + i
		require.Equal(t, want, [3]string{solar(t, Date{y, 1, 1}, false), solar(t, Date{y, 3, 10}, false), solar(t, Date{y, 8, 15}, false)})
	}
	// Years in which China celebrates a day later.
	require.Equal(t, "2007-02-17", solar(t, Date{2007, 1, 1}, false))
	require.Equal(t, "2053-02-18", solar(t, Date{2053, 1, 1}, false))
}

func TestLeapMonths(t *testing.T) {
	want := map[int]int{2028: 5, 2031: 3, 2033: 11, 2036: 6, 2039: 5, 2042: 2, 2044: 7, 2047: 5, 2050: 3,
		2052: 8, 2055: 6, 2058: 4, 2061: 3, 2063: 7, 2066: 5, 2069: 4, 2071: 8, 2074: 6,
		2077: 4, 2080: 3, 2082: 7, 2085: 5, 2088: 4, 2090: 8, 2093: 6, 2096: 4, 2099: 2}
	for y := 2027; y <= LastYear; y++ {
		require.Equal(t, want[y], years[y-FirstYear].leap, y)
	}
	require.Equal(t, "2028-05-28", solar(t, Date{2028, 5, 5}, false))
	require.Equal(t, "2028-06-27", solar(t, Date{2028, 5, 5}, true))
	require.Equal(t, "2028-04-04", solar(t, Date{2028, 3, 10}, true), "that month has no leap one")
}

func TestDayThirty(t *testing.T) {
	require.Equal(t, "2027-02-05", solar(t, Date{2026, 12, 30}, false), "12/2026 has 29 days")
	require.Equal(t, "2034-02-18", solar(t, Date{2033, 12, 30}, false))
}

func TestBothWays(t *testing.T) {
	for _, year := range calendar {
		for _, m := range year {
			for d := range m.days {
				day := m.start.AddDate(0, 0, d)
				date, ok := FromSolar(day)
				require.True(t, ok)
				require.Equal(t, [2]int{m.number, d + 1}, [2]int{date.Month, date.Day}, day)
				back, _ := date.Solar(m.leap)
				require.Equal(t, day, back)
			}
		}
	}
}

func TestOutsideTheTable(t *testing.T) {
	for _, d := range []Date{{1999, 12, 1}, {2100, 1, 1}, {2027, 0, 1}, {2027, 13, 1}, {2027, 1, 0}, {2027, 1, 31}} {
		_, ok := d.Solar(false)
		require.False(t, ok, "%v", d)
	}
	for _, day := range []string{"2000-02-04", "2101-01-01"} {
		at, _ := time.Parse(time.DateOnly, day)
		_, ok := FromSolar(at)
		require.False(t, ok, day)
	}
}
