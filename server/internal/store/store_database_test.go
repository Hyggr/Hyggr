//go:build database

package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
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

func TestRecoveryAndRestart(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)
	token, err := s.CreateRecovery(ctx, "@alice:example.org", "alice@example.org")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != 32 {
		t.Fatalf("recovery token is not 32 URL-safe random bytes: %v", err)
	}
	second, err := s.CreateRecovery(ctx, "@alice:example.org", "alice@example.org")
	if err != nil || second == token {
		t.Fatalf("new recovery token = %q, %v", second, err)
	}
	if _, err := s.CreateRecovery(ctx, "@bob:example.org", "alice@example.org"); err != nil {
		t.Fatal("email should not be globally unique:", err)
	}
	var email string
	var created time.Time
	if err := s.db.QueryRowContext(ctx, `SELECT email, created_at FROM recovery WHERE token = $1`, token).Scan(&email, &created); err != nil || email != "alice@example.org" || created.IsZero() {
		t.Fatalf("recovery fields: email=%q created=%v err=%v", email, created, err)
	}
	if err := s.CreateInvite(ctx, "!persist:example.org", "persisted"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = openTestStore(t, ctx, dsn) // Reruns startup migrations without losing data.
	for _, value := range []string{token, second, token} {
		if got, err := s.LookupRecovery(ctx, value); err != nil || got != "@alice:example.org" {
			t.Fatalf("LookupRecovery after restart = %q, %v", got, err)
		}
	}
	if got, err := s.LookupInvite(ctx, "persisted"); err != nil || got != "!persist:example.org" {
		t.Fatalf("LookupInvite after restart = %q, %v", got, err)
	}
	if _, err := s.LookupRecovery(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing recovery: %v", err)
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
	for _, in := range [][2]string{{"", "alice@example.org"}, {"@alice:example.org", ""}} {
		if _, err := s.CreateRecovery(ctx, in[0], in[1]); err == nil {
			t.Fatalf("invalid recovery accepted: %q", in)
		}
	}
	token, err := s.CreateRecovery(ctx, "@alice:example.org", "alice@example.org")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO recovery (token, matrix_user_id, email) VALUES ($1, $2, $3)`, token, "@bob:example.org", "bob@example.org"); err == nil {
		t.Fatal("duplicate recovery token accepted")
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

func TestClaimGuest(t *testing.T) {
	ctx, dsn := testDatabase(t)
	s := openTestStore(t, ctx, dsn)
	const room = "!one:example.org"
	for _, g := range []Guest{
		{RoomID: room, Name: "Alfred P.", UserID: "@alfred-p:example.org"},
		{RoomID: room, Name: "Bo", UserID: "@bo:example.org"},
		{RoomID: "!two:example.org", Name: "Cleo", UserID: "@cleo:example.org"},
	} {
		if err := s.SaveGuest(ctx, g); err != nil {
			t.Fatal(err)
		}
	}

	// Claiming again, by the same account, is fine.
	for range 2 {
		if err := s.ClaimGuest(ctx, room, "@alfred-p:example.org", "@alfred:example.org"); err != nil {
			t.Fatal(err)
		}
	}
	guests, err := s.RoomGuests(ctx, room)
	if err != nil || len(guests) != 2 || guests[0].ClaimedBy != "@alfred:example.org" || guests[1].ClaimedBy != "" {
		t.Fatalf("RoomGuests = %+v, %v", guests, err)
	}

	// A name claimed by someone else, a second name for the same account, and
	// a name in another room are all refused.
	for _, c := range []struct{ room, guest, claimer string }{
		{room, "@alfred-p:example.org", "@sam:example.org"},
		{room, "@bo:example.org", "@alfred:example.org"},
		{room, "@cleo:example.org", "@sam:example.org"},
	} {
		if err := s.ClaimGuest(ctx, c.room, c.guest, c.claimer); !errors.Is(err, ErrExists) {
			t.Errorf("ClaimGuest(%s by %s) = %v; want ErrExists", c.guest, c.claimer, err)
		}
	}
	// The same account can claim a name in another event.
	if err := s.ClaimGuest(ctx, "!two:example.org", "@cleo:example.org", "@alfred:example.org"); err != nil {
		t.Errorf("claim in another room: %v", err)
	}
}
