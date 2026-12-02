package matrix

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/url"
	"strconv"
)

// syncFilter keeps a sync to the changes of event details in the rooms the bot
// is in: nothing else is needed, and event rooms are busy with chat.
var syncFilter = mustJSON(map[string]any{
	"presence":     map[string]any{"types": []string{}},
	"account_data": map[string]any{"types": []string{}},
	"room": map[string]any{
		"state":        map[string]any{"types": []string{}},
		"ephemeral":    map[string]any{"types": []string{}},
		"account_data": map[string]any{"types": []string{}},
		"timeline":     map[string]any{"types": []string{"hyggr.event"}, "limit": 100},
	},
})

// firstSyncFilter leaves out every room: the first sync is only for its
// position, and the bot is in every event room ever made.
var firstSyncFilter = mustJSON(map[string]any{
	"presence":     map[string]any{"types": []string{}},
	"account_data": map[string]any{"types": []string{}},
	"room":         map[string]any{"rooms": []string{}},
})

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// DetailsChange is a change to an event room's "hyggr.event" state.
type DetailsChange struct {
	RoomID string
	Sender string
	// Before is nil when the room got its details for the first time.
	Before *EventDetails
	After  EventDetails
}

// SyncResult is what changed since the last sync.
type SyncResult struct {
	// NextBatch is where the next sync starts.
	NextBatch string
	Changes   []DetailsChange
}

// Sync waits up to timeoutMS for changes to event details in the bot's rooms
// since since (from a previous NextBatch; "" starts from now, without the
// rooms' history).
func (b *Bot) Sync(ctx context.Context, since string, timeoutMS int) (SyncResult, error) {
	q := url.Values{"filter": {firstSyncFilter}, "timeout": {"0"}}
	if since != "" {
		q.Set("filter", syncFilter)
		q.Set("since", since)
		q.Set("timeout", strconv.Itoa(timeoutMS))
	}
	var res struct {
		NextBatch string `json:"next_batch"`
		Rooms     struct {
			Join map[string]struct {
				Timeline struct {
					Events []struct {
						Type     string  `json:"type"`
						StateKey *string `json:"state_key"`
						Sender   string  `json:"sender"`
						// Decoded one by one, so one event with odd content
						// doesn't stop the sync.
						Content  json.RawMessage `json:"content"`
						Unsigned struct {
							PrevContent json.RawMessage `json:"prev_content"`
						} `json:"unsigned"`
					} `json:"events"`
				} `json:"timeline"`
			} `json:"join"`
		} `json:"rooms"`
	}
	if err := b.do(ctx, "GET", "/_matrix/client/v3/sync?"+q.Encode(), b.AccessToken, nil, &res); err != nil {
		return SyncResult{}, err
	}
	out := SyncResult{NextBatch: res.NextBatch}
	// The first sync is only for its position: its timeline is history.
	if since == "" {
		return out, nil
	}
	for roomID, room := range res.Rooms.Join {
		for _, e := range room.Timeline.Events {
			if e.Type != "hyggr.event" || e.StateKey == nil || *e.StateKey != "" {
				continue
			}
			var after EventDetails
			if err := json.Unmarshal(e.Content, &after); err != nil {
				slog.Warn("skipping event details that don't decode", "room_id", roomID, "err", err)
				continue
			}
			var before *EventDetails
			if len(e.Unsigned.PrevContent) > 0 && string(e.Unsigned.PrevContent) != "null" {
				before = new(EventDetails)
				if err := json.Unmarshal(e.Unsigned.PrevContent, before); err != nil {
					slog.Warn("skipping event details that don't decode", "room_id", roomID, "err", err)
					continue
				}
			}
			out.Changes = append(out.Changes, DetailsChange{
				RoomID: roomID, Sender: e.Sender, Before: before, After: after,
			})
		}
	}
	return out, nil
}

// JoinedMembers is the people who have joined a room, by user ID, with the
// name each goes by in it. The bot isn't one of them.
func (b *Bot) JoinedMembers(ctx context.Context, roomID string) (map[string]string, error) {
	var res struct {
		Joined map[string]struct {
			DisplayName string `json:"display_name"`
		} `json:"joined"`
	}
	path := "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) + "/joined_members"
	if err := b.do(ctx, "GET", path, b.AccessToken, nil, &res); err != nil {
		return nil, err
	}
	members := make(map[string]string, len(res.Joined))
	for userID, m := range res.Joined {
		if userID != b.UserID {
			members[userID] = m.DisplayName
		}
	}
	return members, nil
}

// Emails is the confirmed email addresses on an account.
func (b *Bot) Emails(ctx context.Context, userID string) ([]string, error) {
	var res struct {
		Threepids []struct {
			Medium  string `json:"medium"`
			Address string `json:"address"`
		} `json:"threepids"`
	}
	if err := b.do(ctx, "GET", "/_synapse/admin/v2/users/"+url.PathEscape(userID), b.AccessToken, nil, &res); err != nil {
		return nil, err
	}
	var emails []string
	for _, t := range res.Threepids {
		if t.Medium == "email" {
			emails = append(emails, t.Address)
		}
	}
	return emails, nil
}

// NotificationSettings is an account's "hyggr.notifications" account data,
// which the web app's Account page sets.
type NotificationSettings struct {
	// EventChanges is whether they get an email when an event's date or place
	// changes. Unset means yes.
	EventChanges *bool `json:"eventChanges"`
}

// Notifications reads an account's notification settings.
func (b *Bot) Notifications(ctx context.Context, userID string) (NotificationSettings, error) {
	var res struct {
		AccountData struct {
			Global struct {
				Notifications NotificationSettings `json:"hyggr.notifications"`
			} `json:"global"`
		} `json:"account_data"`
	}
	path := "/_synapse/admin/v1/users/" + url.PathEscape(userID) + "/accountdata"
	if err := b.do(ctx, "GET", path, b.AccessToken, nil, &res); err != nil {
		return NotificationSettings{}, err
	}
	return res.AccountData.Global.Notifications, nil
}
