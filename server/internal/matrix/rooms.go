package matrix

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Hyggr/Hyggr/server/internal/config"
)

// OrganizerLevel is the power level needed to change an event's details,
// invite and remove people. The organiser who creates an event gets
// CreatorLevel, so they can also make others organisers.
const OrganizerLevel = 50

// CreatorLevel is the power level of the organiser who created an event. Only
// they may delete it.
const CreatorLevel = 100

// EventContent is the content of an event room's "hyggr.event" state event:
// when and where the event happens, and what Matrix has no standard event for.
// The title and description are the room's name and topic (see Event). Room
// state is not end-to-end encrypted, so the homeserver can read it (report §7).
type EventContent struct {
	Date      *string `json:"date"`
	EndDate   *string `json:"endDate"`
	Location  *string `json:"location"`
	Finalized bool    `json:"finalized"`
	// Version goes up when the date or place changes, so RSVPs given for an
	// older version can be shown as needing a new answer.
	Version   int    `json:"version"`
	Organizer string `json:"organizer"`
	// Icon names one of the web app's predefined event icons, shown when the
	// event has no picture. Empty for none.
	Icon string `json:"icon,omitempty"`
	// MaxParticipants is how many may take part, or nil for no limit. Those
	// who answered "can't go" count too.
	MaxParticipants *int `json:"maxParticipants,omitempty"`
}

// EventDetails is an event room's "hyggr.event" content, with the room's name
// and topic as its title and description.
type EventDetails struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	EventContent
}

// ShownTitle is an event's title as shown: a room without a name, e.g. one
// cleared in another Matrix app, gets a stand-in. The web app does the same.
func ShownTitle(title string) string {
	return cmp.Or(title, "Untitled event")
}

// CreateEventRoom creates the Matrix room for a new event and invites the
// organiser, who then joins it from their own client. With encrypted, the
// room's messages are end-to-end encrypted; Matrix can't turn that off later.
func (b *Bot) CreateEventRoom(ctx context.Context, event config.Event, organizer string, encrypted bool) (roomID string, err error) {
	initialState := []map[string]any{
		{"type": "m.room.guest_access", "state_key": "", "content": map[string]string{"guest_access": "forbidden"}},
		{"type": "hyggr.event", "state_key": "", "content": EventContent{
			Date: event.Date, Location: event.Location, Organizer: organizer,
		}},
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
	body := map[string]any{
		// Room version 12 regardless of the homeserver's default: there the bot,
		// as creator, has power above every level and must not be listed in
		// "users" below.
		"room_version":  "12",
		"preset":        "private_chat",
		"name":          event.Title,
		"invite":        []string{organizer},
		"initial_state": initialState,
		"power_level_content_override": map[string]any{
			"users":          map[string]int{organizer: CreatorLevel},
			"users_default":  0,
			"events_default": 0,
			"state_default":  OrganizerLevel,
			"invite":         OrganizerLevel,
			"kick":           OrganizerLevel,
			"ban":            OrganizerLevel,
			"redact":         OrganizerLevel,
			"events": map[string]int{
				"hyggr.event": OrganizerLevel,
				// Everyone answers for themselves: Matrix only lets a user set
				// state keys that are their own user ID.
				"hyggr.rsvp":           0,
				"m.room.name":          OrganizerLevel,
				"m.room.topic":         OrganizerLevel,
				"m.room.avatar":        OrganizerLevel,
				"m.room.power_levels":  CreatorLevel,
				"m.room.pinned_events": OrganizerLevel,
			},
		},
	}
	if event.Description != "" {
		body["topic"] = event.Description
	}
	err = b.do(ctx, "POST", "/_matrix/client/v3/createRoom", b.AccessToken, body, &res)
	return res.RoomID, err
}

// RoomState reads the content of one state event in a room the bot is in, such
// as ("hyggr.event", "") or ("m.room.member", userID), into out. A state event
// the room doesn't have gives an *Error with the code "M_NOT_FOUND".
func (b *Bot) RoomState(ctx context.Context, roomID, eventType, stateKey string, out any) error {
	path := "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) +
		"/state/" + url.PathEscape(eventType) + "/" + url.PathEscape(stateKey)
	return b.do(ctx, "GET", path, b.AccessToken, nil, out)
}

// EventContent reads an event room's "hyggr.event" state.
func (b *Bot) EventContent(ctx context.Context, roomID string) (EventContent, error) {
	var d EventContent
	err := b.RoomState(ctx, roomID, "hyggr.event", "", &d)
	return d, err
}

// EventDetails reads an event room's details, title and description, in one
// request. A room without "hyggr.event" gives an *Error with the code
// "M_NOT_FOUND", as for one the bot can't read.
func (b *Bot) EventDetails(ctx context.Context, roomID string) (EventDetails, error) {
	state, err := b.AllState(ctx, roomID)
	if err != nil {
		return EventDetails{}, err
	}
	var d EventDetails
	isEvent := false
	for _, ev := range state {
		if ev.StateKey != "" {
			continue
		}
		switch ev.Type {
		case "hyggr.event":
			isEvent = json.Unmarshal(ev.Content, &d.EventContent) == nil
		case "m.room.name":
			var n struct {
				Name string `json:"name"`
			}
			_ = json.Unmarshal(ev.Content, &n)
			d.Title = strings.TrimSpace(n.Name)
		case "m.room.topic":
			var t struct {
				Topic string `json:"topic"`
			}
			_ = json.Unmarshal(ev.Content, &t)
			d.Description = strings.TrimSpace(t.Topic)
		}
	}
	if !isEvent {
		return EventDetails{}, &Error{Status: http.StatusNotFound, Code: "M_NOT_FOUND"}
	}
	return d, nil
}

// MemberName is the name userID goes by in a room, or "" if they have none.
func (b *Bot) MemberName(ctx context.Context, roomID, userID string) (string, error) {
	var m struct {
		DisplayName string `json:"displayname"`
	}
	err := b.RoomState(ctx, roomID, "m.room.member", userID, &m)
	return m.DisplayName, err
}

// MemberNames is the names the people who have joined a room go by in it.
func (b *Bot) MemberNames(ctx context.Context, roomID string) ([]string, error) {
	members, err := b.JoinedMembers(ctx, roomID)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(members))
	for _, name := range members {
		if name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// Membership is userID's membership of a room ("join", "invite", "leave",
// "ban", ...), or "" if they have never had one.
func (b *Bot) Membership(ctx context.Context, roomID, userID string) (string, error) {
	var m struct {
		Membership string `json:"membership"`
	}
	err := b.RoomState(ctx, roomID, "m.room.member", userID, &m)
	if HasCode(err, "M_NOT_FOUND") {
		return "", nil
	}
	return m.Membership, err
}

// Invite invites userID to a room, unless they're already invited or in it.
func (b *Bot) Invite(ctx context.Context, roomID, userID string) error {
	membership, err := b.Membership(ctx, roomID, userID)
	if err != nil {
		return err
	}
	if membership == "invite" || membership == "join" {
		return nil
	}
	path := "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) + "/invite"
	return b.do(ctx, "POST", path, b.AccessToken, map[string]string{"user_id": userID}, nil)
}

// Kick removes userID from a room, or withdraws their invitation. They can
// join again if invited again.
func (b *Bot) Kick(ctx context.Context, roomID, userID string) error {
	path := "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) + "/kick"
	return b.do(ctx, "POST", path, b.AccessToken, map[string]string{"user_id": userID}, nil)
}

// StateEvent is one of a room's current state events.
type StateEvent struct {
	Type     string          `json:"type"`
	StateKey string          `json:"state_key"`
	Content  json.RawMessage `json:"content"`
}

// AllState is all of a room's current state.
func (b *Bot) AllState(ctx context.Context, roomID string) ([]StateEvent, error) {
	var events []StateEvent
	path := "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) + "/state"
	err := b.do(ctx, "GET", path, b.AccessToken, nil, &events)
	return events, err
}

// PowerLevel is userID's power level in a room, from its m.room.power_levels.
// It doesn't know about room version 12's creators, who are above every level,
// but in event rooms the only creator is the bot.
func (b *Bot) PowerLevel(ctx context.Context, roomID, userID string) (int, error) {
	var pl struct {
		Users        map[string]int `json:"users"`
		UsersDefault int            `json:"users_default"`
	}
	if err := b.RoomState(ctx, roomID, "m.room.power_levels", "", &pl); err != nil {
		return 0, err
	}
	if level, ok := pl.Users[userID]; ok {
		return level, nil
	}
	return pl.UsersDefault, nil
}

// DeleteRoom removes everyone from a room and purges it from the homeserver,
// with Synapse's admin API. It returns once the room is gone.
func (b *Bot) DeleteRoom(ctx context.Context, roomID string) error {
	path := "/_synapse/admin/v1/rooms/" + url.PathEscape(roomID)
	return b.do(ctx, "DELETE", path, b.AccessToken, map[string]bool{"purge": true}, nil)
}

// RoomPicture is the room's picture (its avatar) as an mxc:// URL, or "" if it
// has none.
func (b *Bot) RoomPicture(ctx context.Context, roomID string) (string, error) {
	var a struct {
		URL string `json:"url"`
	}
	err := b.RoomState(ctx, roomID, "m.room.avatar", "", &a)
	if HasCode(err, "M_NOT_FOUND") {
		return "", nil
	}
	return a.URL, err
}

// maxPicture is the largest picture DownloadPicture reads. The web app lets
// organisers upload at most 10 MB, and a thumbnail is smaller.
const maxPicture = 10 << 20

// DownloadPicture fetches an mxc:// picture from the homeserver, scaled to
// about width × height. It returns the image and its content type.
func (b *Bot) DownloadPicture(ctx context.Context, mxc string, width, height int) ([]byte, string, error) {
	serverAndID, ok := strings.CutPrefix(mxc, "mxc://")
	server, mediaID, ok2 := strings.Cut(serverAndID, "/")
	if !ok || !ok2 || server == "" || mediaID == "" {
		return nil, "", fmt.Errorf("matrix: not a picture address: %q", mxc)
	}
	// Synapse only serves media to signed-in users, so this goes through the
	// authenticated media API with the bot's token.
	path := fmt.Sprintf("/_matrix/client/v1/media/thumbnail/%s/%s?width=%d&height=%d&method=scale",
		url.PathEscape(server), url.PathEscape(mediaID), width, height)
	req, err := http.NewRequestWithContext(ctx, "GET", b.baseURL+path, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+b.AccessToken)
	res, err := b.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("matrix: downloading %s: %w", mxc, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return nil, "", &Error{Status: res.StatusCode, Message: res.Status}
	}
	img, err := io.ReadAll(io.LimitReader(res.Body, maxPicture))
	if err != nil {
		return nil, "", fmt.Errorf("matrix: downloading %s: %w", mxc, err)
	}
	return img, res.Header.Get("Content-Type"), nil
}
