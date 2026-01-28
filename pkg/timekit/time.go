package timekit

import (
	"fmt"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

//
// ────────────────────────────────────────────────
//   🧩 SECTION 1 — STRING / RFC3339 CONVERSIONS
// ────────────────────────────────────────────────
//

// FormatTimeRFC3339 formats a time.Time into RFC3339 string or returns empty string for zero time.
func FormatTimeRFC3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// StringToTime parses a date-time string using multiple layouts
// and converts result to UTC. Returns zero time if parsing fails.
func StringToTime(input string) time.Time {
	if input == "" {
		return time.Time{}
	}

	layouts := []string{
		time.RFC3339,
		time.RFC3339Nano,
		time.DateTime,                   // "2006-01-02 15:04:05"
		time.DateOnly,                   // "2006-01-02"
		"2006-01-02T15:04:05",           // ISO-like
		"2006-01-02 15:04:05.999999999", // SQL nano
		"2006-01-02T15:04:05.999999999", // ISO nano
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, input); err == nil {
			return t.UTC()
		}

		// for layouts without tz data, parse as UTC explicitly
		if t, err := time.ParseInLocation(layout, input, time.UTC); err == nil {
			return t.UTC()
		}
	}

	return time.Time{}
}

// PointerStringToPointerTime safely converts *string to *time.Time (RFC3339).
func PointerStringToPointerTime(input *string) *time.Time {
	if input == nil {
		return nil
	}
	output, _ := time.Parse(time.RFC3339, *input)
	output = output.UTC()
	return &output
}

//
// ────────────────────────────────────────────────
//   🕰 SECTION 2 — TIME CONVERSIONS (UNIX / LOCAL / TEHRAN)
// ────────────────────────────────────────────────
//

// ToLocalTehran converts UTC time to Asia/Tehran timezone.
func ToLocalTehran(t time.Time) time.Time {
	return t.In(ptime.Iran())
}

// NowTehran returns current time in Tehran timezone.
func NowTehran() time.Time {
	return NowUTC().In(ptime.Iran())
}

// NowUTC returns current time in UTC.
func NowUTC() time.Time {
	return time.Now().UTC()
}

// UnixToTime converts a Unix timestamp (seconds) to UTC time.
func UnixToTime(unix int64) time.Time {
	return time.Unix(unix, 0).UTC()
}

// TimeToUnixMilli converts time.Time to milliseconds since epoch.
func TimeToUnixMilli(t time.Time) int64 {
	return t.UnixNano() / int64(time.Millisecond)
}

//
// ────────────────────────────────────────────────
//   ⏳ SECTION 3 — DURATION & DIFFERENCE HELPERS
// ────────────────────────────────────────────────
//

// DiffInMinutes returns difference between two times in minutes.
func DiffInMinutes(t1, t2 time.Time) int64 {
	return int64(t2.Sub(t1).Minutes())
}

// DiffInHours returns difference between two times in hours.
func DiffInHours(t1, t2 time.Time) int64 {
	return int64(t2.Sub(t1).Hours())
}

// HasPassed returns true if given time is before now.
func HasPassed(t time.Time) bool {
	return time.Now().After(t)
}

// AddDays adds N days to the given time.
func AddDays(t time.Time, days int) time.Time {
	return t.Add(time.Duration(days) * 24 * time.Hour)
}

//
// ────────────────────────────────────────────────
//   🗓 SECTION 4 — PERSIAN DATE HELPERS
// ────────────────────────────────────────────────
//

// StringToPersianTimeInt converts a date string to Persian YYYYMMDD format as int64.
func StringToPersianTimeInt(input string) int64 {
	inpT := StringToTime(input)
	if inpT.IsZero() {
		return 0
	}
	bth := ptime.New(inpT)
	return int64(bth.Year()*10000 + int(bth.Month())*100 + bth.Day())
}

// PersianDateString returns Persian date (e.g. "1403/08/17").
func PersianDateString(t time.Time) string {
	p := ptime.New(t)
	return fmt.Sprintf("%04d/%02d/%02d", p.Year(), p.Month(), p.Day())
}

// PersianDateTimeString returns Persian date with time (e.g. "1403/08/17 14:32").
func PersianDateTimeString(t time.Time) string {
	p := ptime.New(t)
	return fmt.Sprintf("%04d/%02d/%02d %02d:%02d", p.Year(), p.Month(), p.Day(), t.Hour(), t.Minute())
}

//
// ────────────────────────────────────────────────
//   ✅ SECTION 5 — VALIDATION / CHECK HELPERS
// ────────────────────────────────────────────────
//

// IsZeroOrExpired returns true if time is zero or already passed.
func IsZeroOrExpired(t time.Time) bool {
	return t.IsZero() || time.Now().After(t)
}

// IsToday checks whether the given time is on the same day as now.
func IsToday(t time.Time) bool {
	now := time.Now()
	y1, m1, d1 := now.Date()
	y2, m2, d2 := t.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// IsSameDay checks whether two times are on the same calendar day.
func IsSameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

//
// ────────────────────────────────────────────────
//   📆 SECTION 6 — RANGE & ROUNDING HELPERS
// ────────────────────────────────────────────────
//

// StartOfDay returns the time at 00:00:00 of the given day.
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// EndOfDay returns the time at 23:59:59 of the given day.
func EndOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 23, 59, 59, int(time.Second-time.Nanosecond), t.Location())
}

// TruncateToMinute rounds time to the nearest minute.
func TruncateToMinute(t time.Time) time.Time {
	return t.Truncate(time.Minute)
}

//
// ────────────────────────────────────────────────
//   ⏰ SECTION 7 — MISC UTILS (WAIT / FORMATTERS)
// ────────────────────────────────────────────────
//

// SleepUntil blocks until the given time.
func SleepUntil(t time.Time) {
	dur := time.Until(t)
	if dur > 0 {
		time.Sleep(dur)
	}
}

// HumanizeDuration converts a duration to a human-readable string (e.g., "2h 3m 5s").
func HumanizeDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

//
// ────────────────────────────────
// ⏱️ Timing / Random Delays
// ────────────────────────────────
//

// RandomDelay sleeps for a random duration between minMS and maxMS milliseconds.
func RandomDelay(minMS, maxMS int) {
	if maxMS <= minMS {
		return
	}
	delay := minMS + int(time.Now().UnixNano()%int64(maxMS-minMS))
	time.Sleep(time.Duration(delay) * time.Millisecond)
}

// RandomDuration returns a random time.Duration between min and max milliseconds.
func RandomDuration(minMS, maxMS int) time.Duration {
	if maxMS <= minMS {
		return time.Duration(minMS) * time.Millisecond
	}
	delay := minMS + int(time.Now().UnixNano()%int64(maxMS-minMS))
	return time.Duration(delay) * time.Millisecond
}

//
// ────────────────────────────────────────────────
//   ⏰ SECTION 8 — REMAINING DURATION HELPERS
// ────────────────────────────────────────────────
//

// DurationUntilEndOfDayUTC returns duration from now (UTC) until 23:59:59 UTC.
func DurationUntilEndOfDayUTC() time.Duration {
	now := NowUTC()
	endOfDay := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC)
	return time.Until(endOfDay)
}

// DurationUntilEndOfDayTehran returns duration from now (Tehran time) until 23:59:59 Tehran local time.
func DurationUntilEndOfDayTehran() time.Duration {
	y, m, d := NowTehran().Date()
	endOfDayTehran := time.Date(y, m, d, 23, 59, 59, int(time.Second-time.Nanosecond), ptime.Iran())
	return time.Until(endOfDayTehran)
}
