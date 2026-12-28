package runtime

import "time"

var (
	_TimeLayouts = []string{
		time.DateTime, // 2006-01-02 15:04:05
		time.DateOnly, // 2006-01-02

		time.RFC3339Nano, // 2006-01-02T15:04:05.999999999Z07:00
		time.RFC3339,     // 2006-01-02T15:04:05Z07:00
		time.RFC1123Z,    // Mon, 02 Jan 2006 15:04:05 -0700
		time.RFC1123,     // Mon, 02 Jan 2006 15:04:05 MST
		"Mon, 02 Jan 2006 15:04:05",
		"Mon, 02 Jan 2006",
		"Mon, 02 Jan 2006 15:04:05 -0700 (MST)",
		"Mon, 02 Jan 2006 15:04:05 (MST)",
		"Mon, 02 Jan 2006 15:04 -0700",
		"Mon, 02 Jan 2006 15:04 MST",
		"Mon, 02 Jan 2006 15:04 -0700 (MST)",

		time.RFC822Z, // 02 Jan 06 15:04 -0700
		time.RFC822,  // 02 Jan 06 15:04 MST
		"02 Jan 06 15:04:05",
		"02 Jan 06",
		"02 Jan 06 15:4:5 MST",

		"2 Jan 2006 15:04:05 -0700",
		"2 Jan 2006 15:04:05 MST",
		"2 Jan 2006 15:04:05",
		"2 Jan 2006",
		"2 Jan 2006 15:04:05 -0700 (MST)",

		"02 Jan 2006 15:04:05 -0700",
		"02 Jan 2006 15:04:05 MST",
		"02 Jan 2006 15:04:05",
		"02 Jan 2006",
		"02 Jan 2006 15:04:05 -0700 (MST)",
		"02 Jan 2006 15:04 MST",

		"02 January 2006 15:04",
		"02 January 2006",

		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 MST",
		"Mon, 2 Jan 2006 15:04:05",
		"Mon, 2 Jan 2006",
		"Mon, 2 Jan 2006 15:04:05 -0700 (MST)",

		"Monday, 02 Jan 2006 15:04:05 -0700",
		"Monday, 02 Jan 2006 15:04 -0700",
		"Monday, 02 Jan 2006",

		"Mon, 02 Jan 06 15:04:05 MST",
		"Mon, 2 Jan 15:04:05 MST 2006",
		time.RubyDate, // Mon Jan 02 15:04:05 -0700 2006
		time.UnixDate, // Mon Jan _2 15:04:05 MST 2006
		time.ANSIC,    // Mon Jan _2 15:04:05 2006
		time.RFC850,   // Monday, 02-Jan-06 15:04:05 MST
		time.Layout,   // 01/02 03:04:05PM '06 -0700
		time.TimeOnly, // 15:04:05
		time.Kitchen,  // 3:04PM
	}
)

func parseTimeString(s string) (time.Time, bool) {
	for _, layout := range _TimeLayouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
