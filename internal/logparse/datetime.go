package logparse

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// strftimeToGo converts the subset of strftime specifiers used by GoAccess
// into a Go time layout.
func strftimeToGo(layout string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(layout); i++ {
		if layout[i] != '%' {
			b.WriteByte(layout[i])
			continue
		}
		if i+1 >= len(layout) {
			return "", fmt.Errorf("trailing %% in layout %q", layout)
		}
		i++
		switch layout[i] {
		case '%':
			b.WriteByte('%')
		case 'Y':
			b.WriteString("2006")
		case 'y':
			b.WriteString("06")
		case 'm':
			b.WriteString("01")
		case 'd':
			b.WriteString("02")
		case 'e':
			b.WriteString("_2")
		case 'b':
			b.WriteString("Jan")
		case 'B':
			b.WriteString("January")
		case 'H':
			b.WriteString("15")
		case 'I':
			b.WriteString("03")
		case 'M':
			b.WriteString("04")
		case 'S':
			b.WriteString("05")
		case 'z':
			b.WriteString("-0700")
		case 'Z':
			b.WriteString("MST")
		case 'f':
			b.WriteString("000000")
		case '*':
			b.WriteString("000")
		case 'T':
			b.WriteString("15:04:05")
		case 'F':
			b.WriteString("2006-01-02")
		case 'j':
			b.WriteString("002")
		case 'p':
			b.WriteString("PM")
		case 'a':
			b.WriteString("Mon")
		case 'A':
			b.WriteString("Monday")
		default:
			return "", fmt.Errorf("unsupported strftime specifier %%%c", layout[i])
		}
	}
	return b.String(), nil
}

func strftimeRegex(layout string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(layout); i++ {
		if layout[i] != '%' {
			b.WriteString(regexp.QuoteMeta(string(layout[i])))
			continue
		}
		if i+1 >= len(layout) {
			return "", fmt.Errorf("trailing %% in layout %q", layout)
		}
		i++
		switch layout[i] {
		case '%':
			b.WriteString("%")
		case 'Y':
			b.WriteString(`\d{4}`)
		case 'y':
			b.WriteString(`\d{2}`)
		case 'm':
			b.WriteString(`\d{2}`)
		case 'd':
			b.WriteString(`\d{2}`)
		case 'e':
			b.WriteString(`\s?\d{1,2}`)
		case 'b':
			b.WriteString(`[A-Za-z]{3}`)
		case 'B':
			b.WriteString(`[A-Za-z]+`)
		case 'H':
			b.WriteString(`\d{2}`)
		case 'I':
			b.WriteString(`\d{2}`)
		case 'M':
			b.WriteString(`\d{2}`)
		case 'S':
			b.WriteString(`\d{2}`)
		case 'z':
			b.WriteString(`[+-]\d{4}`)
		case 'Z':
			b.WriteString(`[A-Za-z/_+-]+`)
		case 'f':
			b.WriteString(`\d{1,6}`)
		case '*':
			b.WriteString(`\d{1,3}`)
		case 'T':
			b.WriteString(`\d{2}:\d{2}:\d{2}`)
		case 'F':
			b.WriteString(`\d{4}-\d{2}-\d{2}`)
		case 'j':
			b.WriteString(`\d{3}`)
		case 'p':
			b.WriteString(`[APap][Mm]`)
		case 'a':
			b.WriteString(`[A-Za-z]{3}`)
		case 'A':
			b.WriteString(`[A-Za-z]+`)
		default:
			return "", fmt.Errorf("unsupported strftime specifier %%%c", layout[i])
		}
	}
	return b.String(), nil
}

func parseCustomTime(date, tm, datetime string, opts Options, loc *time.Location) (time.Time, error) {
	if datetime != "" {
		if opts.DatetimeFormat == "" {
			for _, l := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05.999999Z07:00", "2006-01-02 15:04:05"} {
				if t, err := time.ParseInLocation(l, datetime, loc); err == nil {
					return t.UTC(), nil
				}
			}
			return time.Time{}, fmt.Errorf("custom format uses %%x but datetime_format is empty and %q is not RFC3339", datetime)
		}
		layout, err := strftimeToGo(opts.DatetimeFormat)
		if err != nil {
			return time.Time{}, err
		}
		return parseInLocation(layout, datetime, loc)
	}
	if date == "" {
		return time.Time{}, fmt.Errorf("custom format line has no date")
	}
	dateLayout, err := strftimeToGo(opts.DateFormat)
	if err != nil {
		return time.Time{}, err
	}
	if tm == "" {
		return parseInLocation(dateLayout, date, loc)
	}
	timeLayout, err := strftimeToGo(opts.TimeFormat)
	if err != nil {
		return time.Time{}, err
	}
	return parseInLocation(dateLayout+" "+timeLayout, date+" "+tm, loc)
}

func parseInLocation(layout, value string, loc *time.Location) (time.Time, error) {
	t, err := time.ParseInLocation(layout, value, loc)
	if err != nil {
		// An explicit offset in the value/layout is handled by time.Parse.
		if t2, err2 := time.Parse(layout, value); err2 == nil {
			return t2.UTC(), nil
		}
		return time.Time{}, fmt.Errorf("parse time %q with layout %q: %w", value, layout, err)
	}
	return t.UTC(), nil
}
