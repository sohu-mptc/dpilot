package timeutils

/*
 * ## conversion between time object and int64
 * ## time -> int64
 * now := time.Now()
 * ts := now.UnixNano()
 *
 * ## int64 -> time
 * now2 := time.Unix(0, ts)
 *
 */

import "time"

type TimeUtils interface {
	NowInMs() int64
	NowInSec() int64
}

type TimeUtilsImpl struct {
}

func (m *TimeUtilsImpl) NowInMs() int64 {
	return NowInMs()
}

func (m *TimeUtilsImpl) NowInSec() int64 {
	return NowInSec()
}

type TimeUtilsCustom struct {
	TimeInMs  int64
	TimeInSec int64
}

func (m *TimeUtilsCustom) NowInMs() int64 {
	return m.TimeInMs
}

func (m *TimeUtilsCustom) NowInSec() int64 {
	return m.TimeInSec
}

func NowInMs() int64 {
	return time.Now().UnixNano() / 1e6
}

func NowInSec() int64 {
	return time.Now().UnixNano() / 1e9
}

func NowInFormattedDate() string {
	return time.Now().Format(time.DateOnly)
}

func NowInFormattedTime() string {
	return time.Now().Format("2006-01-02 15:04:05.999")
}

func Format(t time.Time) string {
	return t.Format("2006-01-02 15:04:05.999999999 -0700 MST")
}

func FormatDateTime(t time.Time) string {
	return t.Format(time.DateTime)
}

func FormatHour(t time.Time) string {
	return t.Format("2006-01-02 15")
}

func FormatMilli(timeMs int64) string {
	t := time.UnixMilli(timeMs).UTC()
	return t.Format("2006-01-02 15:04:05")
}

func ParseMilli(timeString string) int64 {
	parsedTime, err := time.Parse(time.RFC3339, timeString)
	if err != nil {
		return 0
	}
	return parsedTime.UnixMilli()
}

func BeforeByDays(days int) string {
	now := time.Now()
	before := now.AddDate(0, 0, -days)
	return FormatDateTime(before)
}

// return timeSec, timeMs, timeReadable
func GetSlsLogTime() (int64, int64, string) {
	ts := time.Now()
	timeMs := ts.UnixNano() / 1e6
	timeSec := ts.UnixNano() / 1e9

	TimeFormat := "2006-01-02 15:04:05.000000"
	timeReadable := ts.Format(TimeFormat)
	return timeSec, timeMs, timeReadable
}

func GenerateCurrentTimeByPyForm(format string, timezone string) (string, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return "", err
	}
	currentTime := time.Now().In(loc)
	format = convertPyFormat(format)
	datetime := currentTime.Format(format)
	return datetime, nil
}

func GenerateCurrentTimestamp(datetime string, timezone string) (int64, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return int64(0), err
	}
	currentTime, err := time.ParseInLocation(time.DateTime, datetime, loc)
	if err != nil {
		return int64(0), err
	}
	return currentTime.Unix(), nil
}

func convertPyFormat(format string) string {
	if format == "%Y-%m-%d %H:%M:%S" {
		return time.DateTime
	}
	if format == "%Y-%m-%d" {
		return time.DateOnly
	}
	if format == "%H:%M:%S" {
		return time.TimeOnly
	}
	return time.RFC3339
}
