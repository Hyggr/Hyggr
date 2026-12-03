package notify

import (
	"context"
	"errors"
	"net"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/matrix/matrixtest"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// memStore is Store in memory.
type memStore struct {
	position string
	changes  map[string]*pending
}

type pending struct {
	c   store.EventChange
	due time.Time
}

func (m *memStore) SyncPosition(context.Context) (string, error) { return m.position, nil }
func (m *memStore) SaveSyncPosition(_ context.Context, next string) error {
	m.position = next
	return nil
}

func (m *memStore) RecordChange(_ context.Context, roomID string, before store.When, by string, due time.Time) error {
	p := m.changes[roomID]
	if p == nil {
		p = &pending{c: store.EventChange{RoomID: roomID, Before: before}}
		m.changes[roomID] = p
	}
	if !slices.Contains(p.c.ChangedBy, by) {
		p.c.ChangedBy = append(p.c.ChangedBy, by)
	}
	p.due = due
	return nil
}

func (m *memStore) DueChanges(_ context.Context, now time.Time) ([]store.EventChange, error) {
	var due []store.EventChange
	for _, p := range m.changes {
		if !p.due.After(now) {
			due = append(due, p.c)
		}
	}
	return due, nil
}

func (m *memStore) DeleteChange(_ context.Context, roomID string) error {
	delete(m.changes, roomID)
	return nil
}

type sent struct{ to, subject, body string }

type fakeMail struct {
	sent []sent
	// down makes Send fail as when the mail server can't be reached.
	down bool
}

func (f *fakeMail) Send(_ context.Context, to, subject, body string) error {
	if f.down {
		return &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	}
	f.sent = append(f.sent, sent{to, subject, body})
	return nil
}

// world is an event, Movie night, organised by Olivia, and a notifier for it.
type world struct {
	t      *testing.T
	syn    *matrixtest.Synapse
	n      *Notifier
	mail   *fakeMail
	now    time.Time
	roomID string
}

const (
	olivia = "@olivia:" + matrixtest.ServerName
	mia    = "@mia:" + matrixtest.ServerName
	sam    = "@sam:" + matrixtest.ServerName
)

// newWorld makes the event with a date and place ("" for none).
func newWorld(t *testing.T, date, location string) *world {
	t.Helper()
	ctx := context.Background()
	syn := matrixtest.New(t, "secret")
	bot, err := matrix.NewBot(ctx, matrix.NewClient(syn.URL, "secret"), "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}
	for id, name := range map[string]string{olivia: "Olivia", mia: "Mia", sam: "Sam"} {
		syn.Users[id] = &matrixtest.User{ID: id, DisplayName: name, Emails: []string{strings.ToLower(name) + "@example.org"}}
	}
	roomID, err := bot.CreateEventRoom(ctx, config.Event{Title: "Movie night", Date: ref(date), Location: ref(location)}, olivia, false)
	if err != nil {
		t.Fatal(err)
	}
	syn.Join(olivia, roomID)
	syn.SetState(roomID, "m.room.member", olivia, map[string]string{"displayname": "Olivia"})
	w := &world{t: t, syn: syn, mail: &fakeMail{}, now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), roomID: roomID}
	loc, _ := time.LoadLocation("Europe/Copenhagen")
	w.n = &Notifier{
		Bot: bot, Store: &memStore{changes: map[string]*pending{}}, Mail: w.mail,
		PublicURL: "https://hyggr.example", Location: loc, Now: func() time.Time { return w.now },
	}
	w.step() // The first sync only finds its position.
	return w
}

func ref(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (w *world) step() {
	w.t.Helper()
	if err := w.n.step(context.Background(), 0); err != nil {
		w.t.Fatal(err)
	}
}

// set changes the event's date and place as by, and lets the notifier sync,
// as it does all the time.
func (w *world) set(by string, date, location string) {
	w.t.Helper()
	w.syn.SetStateAs(by, w.roomID, "hyggr.event", "", matrix.EventDetails{
		Title: "Movie night", Date: ref(date), Location: ref(location), Organizer: olivia,
	})
	w.step()
}

func (w *world) join(userID, name string) {
	w.syn.Join(userID, w.roomID)
	w.syn.SetState(w.roomID, "m.room.member", userID, map[string]string{"displayname": name})
}

func (w *world) later(d time.Duration) {
	w.now = w.now.Add(d)
	w.step()
}

func TestEmailsMembersOnceAfterTheLastChange(t *testing.T) {
	w := newWorld(t, "2026-12-12T18:00:00Z", "Olivia's place")
	w.join(mia, "Mia")

	w.set(olivia, "2026-12-13T17:00:00Z", "Olivia's place")
	w.later(4 * time.Minute)
	// Fixing the time restarts the wait.
	w.set(olivia, "2026-12-13T18:30:00Z", "Kino")
	w.later(4 * time.Minute)
	if len(w.mail.sent) != 0 {
		t.Fatalf("sent before the wait was over: %+v", w.mail.sent)
	}
	w.later(time.Minute)

	if len(w.mail.sent) != 1 || w.mail.sent[0].to != "mia@example.org" {
		t.Fatalf("sent = %+v, want one email to Mia", w.mail.sent)
	}
	m := w.mail.sent[0]
	if m.subject != "Movie night: the date and place changed" {
		t.Errorf("subject = %q", m.subject)
	}
	for _, want := range []string{
		"Olivia changed the date and place of Movie night.",
		"When: Sunday 13 December 2026 at 19:30\n  (was: Saturday 12 December 2026 at 19:00)",
		"Where: Kino\n  (was: Olivia's place)",
		"https://hyggr.example/event/" + url.PathEscape(w.roomID),
		"https://hyggr.example/account",
	} {
		if !strings.Contains(m.body, want) {
			t.Errorf("body has no %q:\n%s", want, m.body)
		}
	}
	w.later(time.Hour)
	if len(w.mail.sent) != 1 {
		t.Errorf("sent again: %+v", w.mail.sent[1:])
	}
}

func TestNoEmailWhenChangedBackOrTurnedOff(t *testing.T) {
	w := newWorld(t, "2026-12-12T18:00:00Z", "")
	w.join(mia, "Mia")
	w.join(sam, "Sam")
	w.syn.Users[sam].AccountData = map[string]any{"hyggr.notifications": map[string]bool{"eventChanges": false}}

	w.set(olivia, "2026-12-13T18:00:00Z", "")
	w.set(olivia, "2026-12-12T18:00:00Z", "")
	w.later(Delay)
	if len(w.mail.sent) != 0 {
		t.Fatalf("changed back, but sent %+v", w.mail.sent)
	}

	w.set(olivia, "", "")
	w.later(Delay)
	if len(w.mail.sent) != 1 || w.mail.sent[0].to != "mia@example.org" {
		t.Fatalf("sent = %+v, want only Mia (Sam turned them off)", w.mail.sent)
	}
	if !strings.Contains(w.mail.sent[0].body, "When: not decided yet\n  (was: Saturday 12 December 2026 at 19:00)") {
		t.Errorf("body:\n%s", w.mail.sent[0].body)
	}
}

func TestEveryChangerIsLeftOut(t *testing.T) {
	w := newWorld(t, "", "")
	w.join(mia, "Mia")
	w.join(sam, "Sam")
	w.set(olivia, "", "Kino")
	w.set(sam, "", "Cafe")
	w.later(Delay)
	if len(w.mail.sent) != 1 || w.mail.sent[0].to != "mia@example.org" {
		t.Fatalf("sent = %+v, want only Mia", w.mail.sent)
	}
	if !strings.HasPrefix(w.mail.sent[0].body, "Olivia and Sam changed the place of Movie night.") {
		t.Errorf("body:\n%s", w.mail.sent[0].body)
	}
}

func TestMailServerDownIsTriedAgain(t *testing.T) {
	w := newWorld(t, "", "")
	w.join(mia, "Mia")
	w.mail.down = true
	w.set(olivia, "", "Kino")
	w.later(Delay)
	w.mail.down = false
	w.later(time.Second)
	if len(w.mail.sent) != 1 || w.mail.sent[0].to != "mia@example.org" {
		t.Fatalf("sent = %+v, want one email to Mia once the mail server is back", w.mail.sent)
	}
}

func TestFormatWhen(t *testing.T) {
	loc, _ := time.LoadLocation("Europe/Copenhagen")
	for _, tc := range []struct {
		w    store.When
		want string
	}{
		{store.When{}, "not decided yet"},
		{store.When{Date: "2026-07-04T16:00:00Z"}, "Saturday 4 July 2026 at 18:00"},
		{store.When{Date: "2026-12-12T18:00:00Z", EndDate: "2026-12-12T21:00:00Z"}, "Saturday 12 December 2026 at 19:00–22:00"},
		{store.When{Date: "2026-12-12T18:00:00Z", EndDate: "2026-12-13T01:00:00Z"}, "Saturday 12 December 2026 at 19:00 until Sunday 13 December 2026 at 02:00"},
		{store.When{Date: "next week"}, "next week"},
	} {
		if got := formatWhen(tc.w, loc); got != tc.want {
			t.Errorf("formatWhen(%+v) = %q, want %q", tc.w, got, tc.want)
		}
	}
}

func TestMessageHeaders(t *testing.T) {
	msg := SMTP{From: "hyggr@hyggr.example"}.message("mia@example.org", "Møde: the date changed", "Hej\nmed æ")
	s := string(msg)
	for _, want := range []string{
		"From: \"Hyggr\" <hyggr@hyggr.example>\r\n",
		"To: mia@example.org\r\n",
		"Subject: =?utf-8?q?M=C3=B8de:_the_date_changed?=\r\n",
		"Content-Type: text/plain; charset=utf-8\r\n",
		"\r\n\r\nHej\r\nmed =C3=A6",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("message has no %q:\n%s", want, s)
		}
	}
}
