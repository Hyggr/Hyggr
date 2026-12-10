// Package store persists invite links and participant lists in Hyggr's
// PostgreSQL database. Matrix owns accounts, rooms and organiser permissions.
package store

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// ErrNotFound means a token is unknown or, for invites, revoked.
var ErrNotFound = errors.New("token not found")

// ErrExists means a row with the same key is already stored.
var ErrExists = errors.New("already exists")

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db *sql.DB
}

// Open connects to Hyggr's database and applies pending migrations.
// The caller should provide a startup timeout through ctx.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, errors.New("the Hyggr database URL must not be empty")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open Hyggr database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to Hyggr database: %w", err)
	}

	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	source, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}

	// Prevent multiple server instances from migrating simultaneously.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("create migration lock: %w", err)
	}

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		db,
		source,
		goose.WithSessionLocker(locker),
	)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate Hyggr database: %w", err)
	}

	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// CreateInvite stores a caller-generated, cryptographically random token.
// Existing tokens cannot be reassigned or revived.
func (s *Store) CreateInvite(
	ctx context.Context,
	roomID, token string,
) error {
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO invites (room_id, token) VALUES ($1, $2)`,
		roomID,
		token,
	)
	if err != nil {
		return fmt.Errorf("create invite: %w", err)
	}

	return nil
}

// LookupInvite returns the Matrix room ID for an active invite.
func (s *Store) LookupInvite(
	ctx context.Context,
	token string,
) (string, error) {
	var roomID string

	err := s.db.QueryRowContext(
		ctx,
		`SELECT room_id FROM invites WHERE token = $1 AND NOT revoked`,
		token,
	).Scan(&roomID)

	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("lookup invite: %w", err)
	}

	return roomID, nil
}

// RoomInvite returns the token of a room's newest active invite. A room
// without one, or whose invites are all revoked, gives ErrNotFound.
func (s *Store) RoomInvite(
	ctx context.Context,
	roomID string,
) (string, error) {
	var token string

	err := s.db.QueryRowContext(
		ctx,
		`SELECT token FROM invites
		 WHERE room_id = $1 AND NOT revoked
		 ORDER BY created_at DESC
		 LIMIT 1`,
		roomID,
	).Scan(&token)

	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("room invite: %w", err)
	}

	return token, nil
}

// RevokeInvites invalidates all currently active links for a room.
// The caller must check Matrix power levels before calling this method.
func (s *Store) RevokeInvites(
	ctx context.Context,
	roomID string,
) error {
	_, err := s.db.ExecContext(
		ctx,
		`UPDATE invites
		 SET revoked = TRUE
		 WHERE room_id = $1 AND NOT revoked`,
		roomID,
	)
	if err != nil {
		return fmt.Errorf("revoke invites: %w", err)
	}

	return nil
}

// Guest is the account made for one name on an event's participant list. Its
// password is derived from the shared secret, so it isn't stored.
type Guest struct {
	RoomID string
	Name   string
	UserID string
}

// SaveGuest stores a name on a room's participant list. A name already on it,
// or an account already saved, gives ErrExists. The caller must check first
// that the caller may add to the list: an organiser of the room, or someone
// with its invite link.
func (s *Store) SaveGuest(ctx context.Context, g Guest) error {
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO guests (room_id, name, matrix_user_id) VALUES ($1, $2, $3)`,
		g.RoomID,
		g.Name,
		g.UserID,
	)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return ErrExists
	}
	if err != nil {
		return fmt.Errorf("save guest: %w", err)
	}

	return nil
}

// RoomGuests returns the guests on a room's participant list, oldest first.
func (s *Store) RoomGuests(ctx context.Context, roomID string) ([]Guest, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT name, matrix_user_id FROM guests
		 WHERE room_id = $1
		 ORDER BY created_at, name`,
		roomID,
	)
	if err != nil {
		return nil, fmt.Errorf("room guests: %w", err)
	}
	defer rows.Close()

	guests := []Guest{}
	for rows.Next() {
		g := Guest{RoomID: roomID}
		if err := rows.Scan(&g.Name, &g.UserID); err != nil {
			return nil, fmt.Errorf("room guests: %w", err)
		}
		guests = append(guests, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("room guests: %w", err)
	}

	return guests, nil
}

// DeleteGuest takes a name off a room's participant list. It gives ErrNotFound
// if the name, by its account, isn't on it (e.g. someone else took it first).
func (s *Store) DeleteGuest(ctx context.Context, roomID, userID string) error {
	res, err := s.db.ExecContext(
		ctx,
		`DELETE FROM guests WHERE room_id = $1 AND matrix_user_id = $2`,
		roomID,
		userID,
	)
	if err != nil {
		return fmt.Errorf("delete guest: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete guest: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}

	return nil
}

// DeleteGuestAccount takes the name whose account is userID off its room's
// participant list, and returns it. It gives ErrNotFound if userID isn't a
// guest's account.
func (s *Store) DeleteGuestAccount(ctx context.Context, userID string) (Guest, error) {
	g := Guest{UserID: userID}
	err := s.db.QueryRowContext(
		ctx,
		`DELETE FROM guests WHERE matrix_user_id = $1 RETURNING room_id, name`,
		userID,
	).Scan(&g.RoomID, &g.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return Guest{}, ErrNotFound
	}
	if err != nil {
		return Guest{}, fmt.Errorf("delete guest account: %w", err)
	}

	return g, nil
}

// IsGuest reports whether userID is the account of a name on some event's
// participant list.
func (s *Store) IsGuest(ctx context.Context, userID string) (bool, error) {
	var guest bool
	err := s.db.QueryRowContext(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM guests WHERE matrix_user_id = $1)`,
		userID,
	).Scan(&guest)
	if err != nil {
		return false, fmt.Errorf("is guest: %w", err)
	}

	return guest, nil
}

// SyncPosition is where the server's sync with Synapse got to, or "" before
// the first sync.
func (s *Store) SyncPosition(ctx context.Context) (string, error) {
	var next string
	err := s.db.QueryRowContext(ctx, `SELECT next_batch FROM sync_position`).Scan(&next)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("sync position: %w", err)
	}
	return next, nil
}

// SaveSyncPosition remembers where the sync got to.
func (s *Store) SaveSyncPosition(ctx context.Context, next string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sync_position (next_batch) VALUES ($1)
		 ON CONFLICT (id) DO UPDATE SET next_batch = EXCLUDED.next_batch`,
		next)
	if err != nil {
		return fmt.Errorf("save sync position: %w", err)
	}
	return nil
}

// When is an event's date and place, "" while not decided.
type When struct {
	Date, EndDate, Location string
}

// EventChange is an event whose date or place changed: what they were before,
// and who changed them.
type EventChange struct {
	RoomID    string
	Before    When
	ChangedBy []string
}

// RecordChange notes that by changed an event's date or place, and sends the
// email at due. A change to an event that already has one waiting keeps that
// one's date and place from before, adds by, and moves it to due.
func (s *Store) RecordChange(ctx context.Context, roomID string, before When, by string, due time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO event_changes (room_id, old_date, old_end_date, old_location, changed_by, due_at)
		 VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, ''), ARRAY[$5], $6)
		 ON CONFLICT (room_id) DO UPDATE SET
		   changed_by = CASE WHEN $5 = ANY(event_changes.changed_by)
		     THEN event_changes.changed_by ELSE event_changes.changed_by || $5 END,
		   due_at = EXCLUDED.due_at`,
		roomID, before.Date, before.EndDate, before.Location, by, due)
	if err != nil {
		return fmt.Errorf("record change: %w", err)
	}
	return nil
}

// DueChanges is the changes whose email is due at now.
func (s *Store) DueChanges(ctx context.Context, now time.Time) ([]EventChange, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT room_id, COALESCE(old_date, ''), COALESCE(old_end_date, ''), COALESCE(old_location, ''),
		   array_to_json(changed_by)
		 FROM event_changes WHERE due_at <= $1 ORDER BY due_at`,
		now)
	if err != nil {
		return nil, fmt.Errorf("due changes: %w", err)
	}
	defer rows.Close()
	var changes []EventChange
	for rows.Next() {
		var c EventChange
		var by []byte
		if err := rows.Scan(&c.RoomID, &c.Before.Date, &c.Before.EndDate, &c.Before.Location, &by); err != nil {
			return nil, fmt.Errorf("due changes: %w", err)
		}
		if err := json.Unmarshal(by, &c.ChangedBy); err != nil {
			return nil, fmt.Errorf("due changes: %w", err)
		}
		changes = append(changes, c)
	}
	return changes, rows.Err()
}

// DeleteChange forgets an event's change once it's been handled.
func (s *Store) DeleteChange(ctx context.Context, roomID string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM event_changes WHERE room_id = $1`, roomID); err != nil {
		return fmt.Errorf("delete change: %w", err)
	}
	return nil
}

// VAPIDKeys returns the key pair this server signs push notifications with.
// The first call stores the pair generate makes; later calls, and servers
// starting at the same time, get that one.
func (s *Store) VAPIDKeys(ctx context.Context, generate func() (public, private string, err error)) (public, private string, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT public_key, private_key FROM vapid_keys`).Scan(&public, &private)
	if err == nil {
		return public, private, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", "", fmt.Errorf("read VAPID keys: %w", err)
	}
	newPublic, newPrivate, err := generate()
	if err != nil {
		return "", "", fmt.Errorf("generate VAPID keys: %w", err)
	}
	// Another server may have stored its pair since: keep that one.
	err = s.db.QueryRowContext(ctx,
		`INSERT INTO vapid_keys (public_key, private_key) VALUES ($1, $2)
		 ON CONFLICT (id) DO UPDATE SET id = vapid_keys.id
		 RETURNING public_key, private_key`,
		newPublic, newPrivate).Scan(&public, &private)
	if err != nil {
		return "", "", fmt.Errorf("save VAPID keys: %w", err)
	}
	return public, private, nil
}
