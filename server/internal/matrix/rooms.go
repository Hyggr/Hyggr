package matrix

import (
	"context"

	"github.com/Hyggr/Hyggr/server/internal/config"
)

// OrganizerLevel is the power level needed to change an event's details,
// invite and remove people. The organiser who creates an event gets 100, so
// they can also make others organisers (50).
const OrganizerLevel = 50

// EventDetails is the content of an event room's "hyggr.event" state event:
// what the event is, and when and where it happens. Room state is not
// end-to-end encrypted, so the homeserver can read it (report §7).
type EventDetails struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Date        *string `json:"date"`
	EndDate     *string `json:"endDate"`
	Location    *string `json:"location"`
	Finalized   bool    `json:"finalized"`
	// Version goes up when the date or place changes, so RSVPs given for an
	// older version can be shown as needing a new answer.
	Version   int    `json:"version"`
	Organizer string `json:"organizer"`
}

// InviteLink is the content of an event room's "hyggr.invite" state event: the
// link people can join the event with. The server sets it when it creates the
// room.
type InviteLink struct {
	Link string `json:"link"`
}

// CreateEventRoom creates the Matrix room for a new event, with its invite
// link, and invites the organiser, who then joins it from their own client. With encrypted, the
// room's messages are end-to-end encrypted; Matrix can't turn that off later.
func (b *Bot) CreateEventRoom(ctx context.Context, event config.Event, organizer, inviteLink string, encrypted bool) (roomID string, err error) {
	initialState := []map[string]any{
		{"type": "m.room.guest_access", "state_key": "", "content": map[string]string{"guest_access": "forbidden"}},
		{"type": "hyggr.event", "state_key": "", "content": EventDetails{Title: event.Title, Description: event.Description, Organizer: organizer}},
		{"type": "hyggr.invite", "state_key": "", "content": InviteLink{Link: inviteLink}},
	}
	if encrypted {
		initialState = append(initialState, map[string]any{
			"type": "m.room.encryption", "state_key": "",
			"content": map[string]string{"algorithm": "m.megolm.v1.aes-sha2"},
		})
	}

	var res struct {
		RoomID string `json:"room_id"`
	}
	err = b.do(ctx, "POST", "/_matrix/client/v3/createRoom", b.AccessToken, map[string]any{
		// Room version 12 regardless of the homeserver's default: there the bot,
		// as creator, has power above every level and must not be listed in
		// "users" below.
		"room_version":  "12",
		"preset":        "private_chat",
		"name":          event.Title,
		"invite":        []string{organizer},
		"initial_state": initialState,
		"power_level_content_override": map[string]any{
			"users":          map[string]int{organizer: 100},
			"users_default":  0,
			"events_default": 0,
			"state_default":  OrganizerLevel,
			"invite":         OrganizerLevel,
			"kick":           OrganizerLevel,
			"ban":            OrganizerLevel,
			"redact":         OrganizerLevel,
			"events": map[string]int{
				"hyggr.event": OrganizerLevel,
				// Only the bot sets it: a link only works once its token is saved.
				"hyggr.invite": 100,
				// Everyone answers for themselves: Matrix only lets a user set
				// state keys that are their own user ID.
				"hyggr.rsvp":           0,
				"m.room.name":          OrganizerLevel,
				"m.room.avatar":        OrganizerLevel,
				"m.room.power_levels":  100,
				"m.room.pinned_events": OrganizerLevel,
			},
		},
	}, &res)
	return res.RoomID, err
}
