package notify

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// whenOf is an event's date and place.
func whenOf(d matrix.EventDetails) store.When {
	return store.When{Date: deref(d.Date), EndDate: deref(d.EndDate), Location: deref(d.Location)}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// maxTitleRunes keeps the subject line short: other Matrix apps let people
// give a room a name of any length.
const maxTitleRunes = 100

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// email is what an email about a change says.
type email struct {
	title                string
	changers             []string
	before, after        store.When
	eventURL, accountURL string
	loc                  *time.Location
}

// message is the subject and plain-text body of an email about a change.
func message(e email) (subject, body string) {
	dateChanged := e.before.Date != e.after.Date || e.before.EndDate != e.after.EndDate
	placeChanged := e.before.Location != e.after.Location
	what := "date and place"
	switch {
	case !placeChanged:
		what = "date"
	case !dateChanged:
		what = "place"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s changed the %s of %s.\n\n", names(e.changers), what, e.title)
	fmt.Fprintf(&b, "When: %s\n", formatWhen(e.after, e.loc))
	if dateChanged {
		fmt.Fprintf(&b, "  (was: %s)\n", formatWhen(e.before, e.loc))
	}
	fmt.Fprintf(&b, "Where: %s\n", place(e.after.Location))
	if placeChanged {
		fmt.Fprintf(&b, "  (was: %s)\n", place(e.before.Location))
	}
	fmt.Fprintf(&b, "\nSee the event: %s\n\n", e.eventURL)
	fmt.Fprintf(&b, "You get this email because you're in %s on Hyggr. You can turn these emails off on your account page: %s\n", e.title, e.accountURL)
	return fmt.Sprintf("%s: the %s changed", e.title, what), b.String()
}

// names is "Anna", "Anna and Sam" or "Anna, Sam and Ole".
func names(ns []string) string {
	switch len(ns) {
	case 0:
		return "An organiser"
	case 1:
		return ns[0]
	}
	return strings.Join(ns[:len(ns)-1], ", ") + " and " + ns[len(ns)-1]
}

func place(location string) string {
	if location == "" {
		return "not decided yet"
	}
	return location
}

// formatWhen writes an event's date, e.g. "Saturday 6 December 2026 at 19:00",
// with its end if it has one.
func formatWhen(w store.When, loc *time.Location) string {
	if w.Date == "" {
		return "not decided yet"
	}
	start, err := time.Parse(time.RFC3339, w.Date)
	if err != nil {
		return w.Date
	}
	start = start.In(loc)
	const day, clock = "Monday 2 January 2006", "15:04"
	s := start.Format(day + " at " + clock)
	end, err := time.Parse(time.RFC3339, w.EndDate)
	if w.EndDate == "" || err != nil {
		return s
	}
	end = end.In(loc)
	if end.Format(day) == start.Format(day) {
		return s + "–" + end.Format(clock)
	}
	return s + " until " + end.Format(day+" at "+clock)
}
