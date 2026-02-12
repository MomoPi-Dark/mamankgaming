package logger

import "time"

/* =======================
   Time Format
======================= */

// TimeFormat defines the format for time representation in logs.
type TimeFormat string

const (
	Layout      TimeFormat = "01/02 03:04:05PM '06 -0700" // The reference time, in numerical order.
	ANSIC       TimeFormat = "Mon Jan _2 15:04:05 2006"
	UnixDate    TimeFormat = "Mon Jan _2 15:04:05 MST 2006"
	RubyDate    TimeFormat = "Mon Jan 02 15:04:05 -0700 2006"
	RFC822      TimeFormat = "02 Jan 06 15:04 MST"
	RFC822Z     TimeFormat = "02 Jan 06 15:04 -0700" // RFC822 with numeric zone
	RFC850      TimeFormat = "Monday, 02-Jan-06 15:04:05 MST"
	RFC1123     TimeFormat = "Mon, 02 Jan 2006 15:04:05 MST"
	RFC1123Z    TimeFormat = "Mon, 02 Jan 2006 15:04:05 -0700" // RFC1123 with numeric zone
	RFC3339     TimeFormat = "2006-01-02T15:04:05Z07:00"
	RFC3339Nano TimeFormat = "2006-01-02T15:04:05.999999999Z07:00"
	Kitchen     TimeFormat = "3:04PM" // Handy time stamps.
	Stamp       TimeFormat = "Jan _2 15:04:05"
	StampMilli  TimeFormat = "Jan _2 15:04:05.000"
	StampMicro  TimeFormat = "Jan _2 15:04:05.000000"
	StampNano   TimeFormat = "Jan _2 15:04:05.000000000"
	DateTime    TimeFormat = "2006-01-02 15:04:05"
	DateOnly    TimeFormat = "2006-01-02"
	TimeOnly    TimeFormat = "15:04:05"
)

func (tf TimeFormat) String() string {
	return string(tf)
}

func (tf TimeFormat) Now() string {
	return time.Now().Format(tf.String())
}

func (tf TimeFormat) Parse(value string) (time.Time, error) {
	return time.Parse(tf.String(), value)
}
