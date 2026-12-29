package ivms

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewDate(t *testing.T) {
	date := NewDate(1984, time.February, 29)

	require.Equal(t, time.Date(1984, time.February, 29, 0, 0, 0, 0, time.UTC), date.Time, "the date should be midnight UTC")
}

func TestDateString(t *testing.T) {
	require.Equal(t, "1984-02-09", NewDate(1984, time.February, 9).String(), "the date should be zero padded")
	require.Empty(t, Date{}.String(), "the zero value should be empty")

	// The day is taken from the time's own zone, not converted to UTC.
	east := time.FixedZone("east", 14*60*60)
	local := Date{Time: time.Date(2000, time.January, 1, 1, 30, 0, 0, east)}
	require.Equal(t, "2000-01-01", local.String(), "the day should be the one in the time's zone")
}

// TestDateEncoding covers every encoding method, so that none of the promoted
// [time.Time] methods writes a timestamp.
func TestDateEncoding(t *testing.T) {
	testCases := []struct {
		name string
		date Date
		want string
	}{
		{
			name: "date",
			date: NewDate(1984, time.February, 9),
			want: "1984-02-09",
		},
		{
			name: "time of day is dropped",
			date: Date{Time: time.Date(2001, time.December, 31, 23, 59, 59, 999, time.UTC)},
			want: "2001-12-31",
		},
		{
			name: "zero value",
			date: Date{},
			want: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			appended, err := tc.date.AppendText([]byte("on "))
			require.NoError(t, err, "the date should append")
			require.Equal(t, "on "+tc.want, string(appended), "the date should follow the existing bytes")

			text, err := tc.date.MarshalText()
			require.NoError(t, err, "the date should marshal as text")
			require.Equal(t, tc.want, string(text), "the text should be the date")

			data, err := json.Marshal(tc.date)
			require.NoError(t, err, "the date should marshal as JSON")
			require.Equal(t, `"`+tc.want+`"`, string(data), "the JSON should be the date string")
		})
	}

	t.Run("year out of range", func(t *testing.T) {
		for _, year := range []int{-1, 10000} {
			_, err := json.Marshal(NewDate(year, time.January, 1))
			require.ErrorIs(t, err, ErrInvalidDate, "year %d should not encode", year)
		}
	})
}

func TestDateUnmarshalJSON(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		var date Date
		require.NoError(t, json.Unmarshal([]byte(`"1984-02-29"`), &date), "a leap day should decode")
		require.Equal(t, NewDate(1984, time.February, 29), date, "the decoded date should match")
	})

	t.Run("null", func(t *testing.T) {
		date := NewDate(1984, time.February, 9)
		require.NoError(t, json.Unmarshal([]byte(`null`), &date), "null should decode")
		require.Equal(t, NewDate(1984, time.February, 9), date, "null should not change the date")
	})

	t.Run("invalid", func(t *testing.T) {
		inputs := []string{
			`""`,
			`"2026-02-29"`,
			`"2026-02-30"`,
			`"2026-13-01"`,
			`"2026-1-2"`,
			`"26-01-02"`,
			`"2026/01/02"`,
			`" 2026-01-02"`,
			`"2026-01-02T00:00:00Z"`,
			`"0001-01-01"`,
			`19840229`,
		}

		for _, input := range inputs {
			var date Date
			err := json.Unmarshal([]byte(input), &date)
			require.ErrorIs(t, err, ErrInvalidDate, "%s should be an invalid date", input)
			require.True(t, date.IsZero(), "%s should not set the date", input)
		}
	})
}

func TestDateToProto(t *testing.T) {
	t.Run("date", func(t *testing.T) {
		text, err := dateToProto(NewDate(1992, time.October, 4))
		require.NoError(t, err, "a date should convert")
		require.Equal(t, "1992-10-04", text, "the date should be written as YYYY-MM-DD")
	})

	t.Run("zero", func(t *testing.T) {
		text, err := dateToProto(Date{})
		require.NoError(t, err, "the zero date should convert")
		require.Empty(t, text, "the zero date should leave the field unset")
	})

	t.Run("year out of range", func(t *testing.T) {
		_, err := dateToProto(NewDate(10000, time.January, 1))
		require.ErrorIs(t, err, ErrInvalidDate, "a five digit year should be rejected")
	})
}

func TestDateFromProto(t *testing.T) {
	t.Run("date", func(t *testing.T) {
		date, err := dateFromProto("1992-10-04")
		require.NoError(t, err, "a date should convert")
		require.Equal(t, NewDate(1992, time.October, 4), date, "the date should be parsed")
	})

	t.Run("empty", func(t *testing.T) {
		date, err := dateFromProto("")
		require.NoError(t, err, "an unset field should convert")
		require.True(t, date.IsZero(), "an unset field should give the zero date")
	})

	t.Run("invalid", func(t *testing.T) {
		for _, text := range []string{"1992-13-01", "1992-02-30", "04/10/1992", "1992-10-04T00:00:00Z", "0001-01-01", " "} {
			_, err := dateFromProto(text)
			require.ErrorIs(t, err, ErrInvalidDate, "%q should be rejected", text)
		}
	})
}
