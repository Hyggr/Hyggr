// Package notify emails an event's members when its date or place changes. It
// follows the event rooms through the bot's sync, and emails a while after the
// last change, so fixing a typo doesn't send a second email.
package notify

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// Delay is how long after an event's last change its members are emailed.
const Delay = 5 * time.Minute

// syncTimeoutMS is how long a sync waits for something to happen. Below the
// Matrix client's HTTP timeout.
const syncTimeoutMS = 10_000

// Store is what the notifier keeps in Hyggr's database. *store.Store
// implements it.
type Store interface {
	SyncPosition(ctx context.Context) (string, error)
	SaveSyncPosition(ctx context.Context, next string) error
	RecordChange(ctx context.Context, roomID string, before store.When, by string, due time.Time) error
	DueChanges(ctx context.Context, now time.Time) ([]store.EventChange, error)
	DeleteChange(ctx context.Context, roomID string) error
}

// Mailer sends one plain-text email.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// Notifier emails members about changes to their events.
type Notifier struct {
	Bot   *matrix.Bot
	Store Store
	Mail  Mailer
	// PublicURL is where people open the web app, for the links in the email.
	PublicURL string
	// Location is the time zone dates are written in.
	Location *time.Location
	// Now is the clock; time.Now if nil.
	Now func() time.Time
}

// Run follows the rooms and sends the emails until ctx is cancelled.
func (n *Notifier) Run(ctx context.Context) {
	wait := time.Second
	for ctx.Err() == nil {
		if err := n.step(ctx, syncTimeoutMS); err != nil && ctx.Err() == nil {
			slog.Warn("event change emails", "err", err, "retry_in", wait)
			select {
			case <-ctx.Done():
			case <-time.After(wait):
			}
			wait = min(wait*2, time.Minute)
			continue
		}
		wait = time.Second
	}
}

// step syncs once, waiting up to timeoutMS for news, notes the changes it
// brings, and sends the emails that are due.
func (n *Notifier) step(ctx context.Context, timeoutMS int) error {
	since, err := n.Store.SyncPosition(ctx)
	if err != nil {
		return err
	}
	res, err := n.Bot.Sync(ctx, since, timeoutMS)
	if err != nil {
		return err
	}
	for _, c := range res.Changes {
		if c.Before == nil || whenOf(*c.Before) == whenOf(c.After) {
			continue
		}
		// Nobody to tell, e.g. a new event getting its date and place.
		alone, err := n.alone(ctx, c.RoomID, c.Sender)
		if err != nil {
			return err
		}
		if alone {
			continue
		}
		before := whenOf(*c.Before)
		if err := n.Store.RecordChange(ctx, c.RoomID, before.store(), c.Sender, n.now().Add(Delay)); err != nil {
			return err
		}
	}
	// Only once the changes are recorded, so a crash in between repeats them
	// rather than losing them.
	if err := n.Store.SaveSyncPosition(ctx, res.NextBatch); err != nil {
		return err
	}
	return n.sendDue(ctx)
}

// alone reports whether userID is the only one who has joined a room.
func (n *Notifier) alone(ctx context.Context, roomID, userID string) (bool, error) {
	members, err := n.Bot.JoinedMembers(ctx, roomID)
	if matrix.HasCode(err, "M_FORBIDDEN") {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	for id := range members {
		if id != userID {
			return false, nil
		}
	}
	return true, nil
}

func (n *Notifier) sendDue(ctx context.Context) error {
	due, err := n.Store.DueChanges(ctx, n.now())
	if err != nil {
		return err
	}
	for _, c := range due {
		if err := n.send(ctx, c); err != nil {
			// Left for the next step to try again.
			slog.Warn("emailing about an event change", "room_id", c.RoomID, "err", err)
			continue
		}
		if err := n.Store.DeleteChange(ctx, c.RoomID); err != nil {
			return err
		}
	}
	return nil
}

// send emails the members about one change, unless the date and place are
// back to what they were. It only fails for what's worth trying again, i.e.
// Synapse or the mail server not answering before anyone has been emailed: an
// address that refuses mail is logged and skipped.
func (n *Notifier) send(ctx context.Context, c store.EventChange) error {
	details, err := n.Bot.EventDetails(ctx, c.RoomID)
	if matrix.HasCode(err, "M_NOT_FOUND") || matrix.HasCode(err, "M_FORBIDDEN") {
		// Deleted, or the bot isn't in it any more.
		return nil
	}
	if err != nil {
		return err
	}
	before, after := fromStore(c.Before), whenOf(details)
	if before == after {
		return nil
	}
	members, err := n.Bot.JoinedMembers(ctx, c.RoomID)
	if matrix.HasCode(err, "M_NOT_FOUND") || matrix.HasCode(err, "M_FORBIDDEN") {
		return nil
	}
	if err != nil {
		return err
	}
	var changers []string
	for _, id := range c.ChangedBy {
		changers = append(changers, cmp.Or(members[id], id))
	}
	subject, body := message(email{
		title:      details.Title,
		changers:   changers,
		before:     before,
		after:      after,
		eventURL:   n.link("/event/" + url.PathEscape(c.RoomID)),
		accountURL: n.link("/account"),
		loc:        n.Location,
	})
	// Every address first, so Synapse not answering is tried again before
	// anyone has been emailed.
	var to []string
	for userID := range members {
		if slices.Contains(c.ChangedBy, userID) {
			continue
		}
		addresses, err := n.addresses(ctx, userID)
		if temporary(err) {
			return err
		}
		if err != nil {
			slog.Warn("emailing a member about an event change", "room_id", c.RoomID, "user_id", userID, "err", err)
			continue
		}
		to = append(to, addresses...)
	}
	sent := 0
	for _, address := range to {
		err := n.Mail.Send(ctx, address, subject, body)
		if err == nil {
			sent++
			continue
		}
		// Trying again later would email those already emailed a second time.
		if sent == 0 && temporary(err) {
			return err
		}
		slog.Warn("emailing a member about an event change", "room_id", c.RoomID, "err", err)
	}
	return nil
}

// addresses is where to email userID about changes: none if they've turned
// them off.
func (n *Notifier) addresses(ctx context.Context, userID string) ([]string, error) {
	settings, err := n.Bot.Notifications(ctx, userID)
	if err != nil {
		return nil, err
	}
	if settings.EventChanges != nil && !*settings.EventChanges {
		return nil, nil
	}
	return n.Bot.Emails(ctx, userID)
}

// temporary reports whether err is a server not answering (or failing on its
// side), which is worth trying again later.
func temporary(err error) bool {
	var netErr net.Error
	var mxErr *matrix.Error
	return errors.As(err, &netErr) || errors.As(err, &mxErr) && mxErr.Status >= 500
}

func (n *Notifier) now() time.Time {
	if n.Now != nil {
		return n.Now()
	}
	return time.Now()
}

func (n *Notifier) link(path string) string {
	return strings.TrimRight(n.PublicURL, "/") + path
}
