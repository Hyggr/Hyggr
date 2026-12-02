package notify

import (
	"fmt"
	"strings"
	"time"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// when is an event's date and place, as values so two can be compared.
type when struct {
	date, endDate, location string
}

func whenOf(d matrix.EventDetails) when {
	return when{deref(d.Date), deref(d.EndDate), deref(d.Location)}
}

func fromStore(w store.When) when {
	return when{deref(w.Date), deref(w.EndDate), deref(w.Location)}
}

func (w when) store() store.When {
	return store.When{Date: ref(w.date), EndDate: ref(w.endDate), Location: ref(w.location)}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ref(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// email is what an email about a change says.
type email struct {
	title                string
	changers             []string
	before, after        when
	eventURL, accountURL string
	loc                  *time.Location
}

// message is the subject and plain-text body of an email about a change.
func message(e email) (subject, body string) {
	dateChanged := e.before.date != e.after.date || e.before.endDate != e.after.endDate
	placeChanged := e.before.location != e.after.location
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
	fmt.Fprintf(&b, "Where: %s\n", place(e.after.location))
	if placeChanged {
		fmt.Fprintf(&b, "  (was: %s)\n", place(e.before.location))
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
func formatWhen(w when, loc *time.Location) string {
	if w.date == "" {
		return "not decided yet"
	}
	start, err := time.Parse(time.RFC3339, w.date)
	if err != nil {
		return w.date
	}
	start = start.In(loc)
	const day, clock = "Monday 2 January 2006", "15:04"
	s := start.Format(day + " at " + clock)
	end, err := time.Parse(time.RFC3339, w.endDate)
	if w.endDate == "" || err != nil {
		return s
	}
	end = end.In(loc)
	if end.Format(day) == start.Format(day) {
		return s + "–" + end.Format(clock)
	}
	return s + " until " + end.Format(day+" at "+clock)
}
