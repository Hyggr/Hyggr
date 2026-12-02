// Package store persists invite links, participant lists and recovery references in Hyggr's
// PostgreSQL database. Matrix owns accounts, rooms and organiser permissions.
package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/base64"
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

// CreateRecovery stores a recovery reference and returns a URL-safe token.
// The caller handles the account/email binding and email delivery.
func (s *Store) CreateRecovery(
	ctx context.Context,
	userID, email string,
) (string, error) {
	var random [32]byte

	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("generate recovery token: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(random[:])

	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO recovery (token, matrix_user_id, email)
		 VALUES ($1, $2, $3)`,
		token,
		userID,
		email,
	)
	if err != nil {
		return "", fmt.Errorf("create recovery: %w", err)
	}

	return token, nil
}

// LookupRecovery returns the Matrix user ID for a recovery token.
// Lookup does not consume or expire the token.
func (s *Store) LookupRecovery(
	ctx context.Context,
	token string,
) (string, error) {
	var userID string

	err := s.db.QueryRowContext(
		ctx,
		`SELECT matrix_user_id FROM recovery WHERE token = $1`,
		token,
	).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("lookup recovery: %w", err)
	}

	return userID, nil
}
