//go:build database

package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Tests use a unique schema and remove only that schema, preserving all other
// data in the supplied development/test database. No Synapse database is used.
func testDatabase(t *testing.T) (context.Context, string) {
	t.Helper()
	dsn := os.Getenv("HYGGR_TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("set HYGGR_TEST_DATABASE_URL to a disposable Hyggr PostgreSQL database")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatal("HYGGR_TEST_DATABASE_URL must be a postgres:// or postgresql:// URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatal(err)
	}
	schema := "hyggr_test_" + hex.EncodeToString(random[:])
	if _, err := db.ExecContext(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		if _, err := db.ExecContext(cleanupCtx, `DROP SCHEMA "`+schema+`" CASCADE`); err != nil {
			t.Errorf("remove test schema: %v", err)
		}
	})
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return ctx, u.String()
}

func openTestStore(t *testing.T, ctx context.Context, dsn string) *Store {
	t.Helper()
	s, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestInviteLifecycle(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)
	for token, room := range map[string]string{"first": "!one:example.org", "second": "!one:example.org", "other": "!two:example.org"} {
		if err := s.CreateInvite(ctx, room, token); err != nil {
			t.Fatal(err)
		}
		if got, err := s.LookupInvite(ctx, token); err != nil || got != room {
			t.Fatalf("LookupInvite = %q, %v; want %q", got, err, room)
		}
	}
	if err := s.CreateInvite(ctx, "!two:example.org", "first"); err == nil {
		t.Fatal("duplicate token overwrote an invite")
	}
	if got, err := s.LookupInvite(ctx, "first"); err != nil || got != "!one:example.org" {
		t.Fatalf("duplicate changed original invite: %q, %v", got, err)
	}
	if got, err := s.RoomInvite(ctx, "!two:example.org"); err != nil || got != "other" {
		t.Fatalf("RoomInvite = %q, %v; want other", got, err)
	}
	if _, err := s.RoomInvite(ctx, "!absent:example.org"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("RoomInvite(absent) = %v; want ErrNotFound", err)
	}
	for range 2 {
		if err := s.RevokeInvites(ctx, "!one:example.org"); err != nil {
			t.Fatal(err)
		}
	}
	for _, token := range []string{"first", "second", "missing", "' OR TRUE --"} {
		if _, err := s.LookupInvite(ctx, token); !errors.Is(err, ErrNotFound) {
			t.Fatalf("LookupInvite(%q) = %v; want ErrNotFound", token, err)
		}
	}
	if got, err := s.LookupInvite(ctx, "other"); err != nil || got != "!two:example.org" {
		t.Fatalf("revocation affected another room: %q, %v", got, err)
	}
	if err := s.CreateInvite(ctx, "!one:example.org", "first"); err == nil {
		t.Fatal("revoked token was reused")
	}
	if err := s.CreateInvite(ctx, "!one:example.org", "new"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LookupInvite(ctx, "new"); err != nil {
		t.Fatal("new invite after revocation:", err)
	}
	if got, err := s.RoomInvite(ctx, "!one:example.org"); err != nil || got != "new" {
		t.Fatalf("RoomInvite after revocation = %q, %v; want new", got, err)
	}
	if err := s.RevokeInvites(ctx, "!absent:example.org"); err != nil {
		t.Fatal(err)
	}
	var revoked bool
	var created time.Time
	if err := s.db.QueryRowContext(ctx, `SELECT revoked, created_at FROM invites WHERE token = 'first'`).Scan(&revoked, &created); err != nil || !revoked || created.IsZero() {
		t.Fatalf("invite defaults/revocation: revoked=%v created=%v err=%v", revoked, created, err)
	}
}

func TestRestart(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)
	if err := s.CreateInvite(ctx, "!persist:example.org", "persisted"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = openTestStore(t, ctx, dsn) // Reruns startup migrations without losing data.
	if got, err := s.LookupInvite(ctx, "persisted"); err != nil || got != "!persist:example.org" {
		t.Fatalf("LookupInvite after restart = %q, %v", got, err)
	}
	var versions int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM goose_db_version WHERE version_id = 1 AND is_applied`).Scan(&versions); err != nil || versions != 1 {
		t.Fatalf("migration applied %d times, err=%v", versions, err)
	}
}

func TestSchemaConstraints(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)
	for _, in := range [][2]string{{"", "token"}, {"!room:example.org", ""}} {
		if err := s.CreateInvite(ctx, in[0], in[1]); err == nil {
			t.Fatalf("invalid invite accepted: %q", in)
		}
	}
}

func TestConcurrentStartup(t *testing.T) {
	ctx, dsn := testDatabase(t)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			s, err := Open(ctx, dsn)
			if err != nil {
				t.Errorf("concurrent Open: %v", err)
				return
			}
			defer s.Close()
			if _, err := s.LookupInvite(ctx, "missing"); !errors.Is(err, ErrNotFound) {
				t.Errorf("schema not ready: %v", err)
			}
		})
	}
	wg.Wait()
}

func TestDeleteGuest(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)
	for _, g := range []Guest{
		{RoomID: "!one:example.org", Name: "Alfred P.", UserID: "@alfred-p:example.org"},
		{RoomID: "!one:example.org", Name: "Bo", UserID: "@bo:example.org"},
	} {
		if err := s.SaveGuest(ctx, g); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteGuest(ctx, "!one:example.org", "@alfred-p:example.org"); err != nil {
		t.Fatal(err)
	}
	guests, err := s.RoomGuests(ctx, "!one:example.org")
	if err != nil || len(guests) != 1 || guests[0].Name != "Bo" {
		t.Fatalf("RoomGuests = %+v, %v; want only Bo", guests, err)
	}
	// Gone already, or in another room.
	for _, room := range []string{"!one:example.org", "!two:example.org"} {
		if err := s.DeleteGuest(ctx, room, "@alfred-p:example.org"); !errors.Is(err, ErrNotFound) {
			t.Errorf("DeleteGuest(%s) = %v; want ErrNotFound", room, err)
		}
	}
	// The name can be put on the list again.
	if err := s.SaveGuest(ctx, Guest{RoomID: "!one:example.org", Name: "Alfred P.", UserID: "@alfred-p2:example.org"}); err != nil {
		t.Errorf("adding the name again: %v", err)
	}
}

func TestDeleteGuestAccount(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)
	anna := Guest{RoomID: "!one:example.org", Name: "Anna", UserID: "@anna:example.org"}
	if err := s.SaveGuest(ctx, anna); err != nil {
		t.Fatal(err)
	}
	if got, err := s.DeleteGuestAccount(ctx, anna.UserID); err != nil || got != anna {
		t.Fatalf("DeleteGuestAccount = %+v, %v; want %+v", got, err, anna)
	}
	if guests, err := s.RoomGuests(ctx, anna.RoomID); err != nil || len(guests) != 0 {
		t.Fatalf("RoomGuests = %+v, %v; want none", guests, err)
	}
	if _, err := s.DeleteGuestAccount(ctx, anna.UserID); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting again = %v; want ErrNotFound", err)
	}
}

func TestEventChanges(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)

	if pos, err := s.SyncPosition(ctx); err != nil || pos != "" {
		t.Fatalf("first SyncPosition = %q, %v", pos, err)
	}
	for _, next := range []string{"s1", "s2"} {
		if err := s.SaveSyncPosition(ctx, next); err != nil {
			t.Fatal(err)
		}
	}
	if pos, err := s.SyncPosition(ctx); err != nil || pos != "s2" {
		t.Fatalf("SyncPosition = %q, %v", pos, err)
	}

	date, place := "2026-12-12T18:00:00Z", "Kino"
	t0 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	// A second change keeps the first one's "before", adds who made it, and
	// moves the email later.
	if err := s.RecordChange(ctx, "!a:x", When{Date: date, Location: place}, "@olivia:x", t0.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordChange(ctx, "!a:x", When{}, "@sam:x", t0.Add(8*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordChange(ctx, "!a:x", When{}, "@olivia:x", t0.Add(9*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if due, err := s.DueChanges(ctx, t0.Add(8*time.Minute)); err != nil || len(due) != 0 {
		t.Fatalf("due before the last change's time: %+v, %v", due, err)
	}
	due, err := s.DueChanges(ctx, t0.Add(9*time.Minute))
	if err != nil || len(due) != 1 {
		t.Fatalf("DueChanges = %+v, %v", due, err)
	}
	c := due[0]
	if c.RoomID != "!a:x" || c.Before != (When{Date: date, Location: place}) ||
		strings.Join(c.ChangedBy, ",") != "@olivia:x,@sam:x" {
		t.Fatalf("change = %+v", c)
	}
	if err := s.DeleteChange(ctx, "!a:x"); err != nil {
		t.Fatal(err)
	}
	if due, _ := s.DueChanges(ctx, t0.Add(time.Hour)); len(due) != 0 {
		t.Fatalf("still due after DeleteChange: %+v", due)
	}
}

func TestVAPIDKeys(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)
	calls := 0
	generate := func() (string, string, error) {
		calls++
		return "public" + strconv.Itoa(calls), "private" + strconv.Itoa(calls), nil
	}
	pub, priv, err := s.VAPIDKeys(ctx, generate)
	if err != nil || pub != "public1" || priv != "private1" {
		t.Fatalf("first call = %q, %q, %v; want the generated pair", pub, priv, err)
	}
	pub, priv, err = s.VAPIDKeys(ctx, generate)
	if err != nil || pub != "public1" || priv != "private1" || calls != 1 {
		t.Fatalf("second call = %q, %q, %v after %d generations; want the stored pair", pub, priv, err, calls)
	}
	if _, _, err := s.VAPIDKeys(ctx, func() (string, string, error) { return "", "", errors.New("no") }); err != nil {
		t.Fatalf("a stored pair needs no generating, got %v", err)
	}
}
