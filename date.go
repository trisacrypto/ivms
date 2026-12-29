package ivms

import (
	"encoding/json"
	"fmt"
	"time"
)

// dateLayout is the YYYY-MM-DD format of the Date schema type.
const dateLayout = time.DateOnly

// Date is a day in the calendar year, written as YYYY-MM-DD. Only the year,
// month, and day of the embedded [time.Time] are encoded, as they appear in its
// own time zone. The zero value means no date, and encodes as an empty string.
//
// The embedded [time.Time] has its own text and JSON methods, which write a full
// timestamp, so each of them is replaced here.
type Date struct {
	time.Time
}

// NewDate returns the given day at midnight UTC. Values out of range are
// normalized as they are by [time.Date].
func NewDate(year int, month time.Month, day int) Date {
	return Date{Time: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// String returns the date as YYYY-MM-DD, or an empty string for the zero value.
func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return d.Format(dateLayout)
}

// AppendText appends the date to b, returning [ErrInvalidDate] if the year does
// not fit in four digits.
func (d Date) AppendText(b []byte) ([]byte, error) {
	if year := d.Year(); year < 0 || year > 9999 {
		return b, fmt.Errorf("%w: year %d is out of range", ErrInvalidDate, year)
	}
	return append(b, d.String()...), nil
}

// MarshalText encodes the date as [Date.AppendText] does.
func (d Date) MarshalText() ([]byte, error) {
	return d.AppendText(nil)
}

// UnmarshalText decodes a YYYY-MM-DD date, returning [ErrInvalidDate] if it is
// not a real calendar day. It also rejects 0001-01-01, which cannot be told
// apart from the zero value.
func (d *Date) UnmarshalText(text []byte) error {
	t, err := time.Parse(dateLayout, string(text))
	if err != nil || t.IsZero() {
		return fmt.Errorf("%w: %q", ErrInvalidDate, text)
	}

	d.Time = t
	return nil
}

// MarshalJSON encodes the date as a JSON string.
func (d Date) MarshalJSON() ([]byte, error) {
	text, err := d.MarshalText()
	if err != nil {
		return nil, err
	}
	return json.Marshal(string(text))
}

// UnmarshalJSON decodes a JSON string as [Date.UnmarshalText] does. A JSON null
// leaves the date unchanged.
func (d *Date) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidDate, err)
	}
	return d.UnmarshalText([]byte(text))
}

// dateToProto writes a date as the protocol buffer string. The zero date is an
// empty string. It returns [ErrInvalidDate] if the year does not fit in four
// digits.
func dateToProto(date Date) (string, error) {
	text, err := date.MarshalText()
	if err != nil {
		return "", err
	}
	return string(text), nil
}

// dateFromProto reads the protocol buffer string of a date. An empty string is
// the zero date, and any other string is parsed as [Date.UnmarshalText] does.
func dateFromProto(text string) (date Date, err error) {
	if text == "" {
		return Date{}, nil
	}
	err = date.UnmarshalText([]byte(text))
	return date, err
}
