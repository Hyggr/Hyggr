// Package matrixtest is a fake Synapse for tests: just the endpoints the Hyggr
// server uses, with users and rooms kept in memory.
package matrixtest

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Synapse is a running fake homeserver. Its fields can be read after requests
// to check what the server under test did.
type Synapse struct {
	URL    string
	Secret string

	mu     sync.Mutex
	nonces map[string]bool
	tokens map[string]session // access token → its login
	// openIDTokens are the OpenID tokens OpenIDToken issued: token → user ID.
	openIDTokens map[string]string
	nextID       int
	Users        map[string]*User // user ID → user
	Rooms        []Room           // createRoom request bodies, in order
	// Joined lists the rooms each user has joined, by user ID. A room's
	// creator joins it; Join adds others.
	Joined  map[string][]string
	Logouts int
	// LoginAddresses is the X-Forwarded-For of each login, in order.
	LoginAddresses []string
	// RateLimitLifted lists users whose rate limits were overridden.
	RateLimitLifted []string
	// TakenUsernames are reported as M_USER_IN_USE although nobody registered them.
	TakenUsernames map[string]bool
	// state holds each room's state events: room ID → "type\x00stateKey" → content.
	// createRoom fills it from initial_state; SetState changes it.
	state map[string]map[string]any
	// Media is the uploaded files, by mxc:// URL.
	Media map[string]Media
	// changes is every SetStateAs, in order; a sync's position is an index in it.
	changes []stateChange
}

// stateChange is a state event as a sync shows it.
type stateChange struct {
	roomID, eventType, stateKey, sender string
	content, prevContent                any
}

// Media is an uploaded file.
type Media struct {
	ContentType string
	Data        []byte
}

// session is the user and device an access token is for.
type session struct {
	userID, deviceID string
}

// User is a registered account.
type User struct {
	ID          string
	Password    string
	DisplayName string
	Admin       bool
	Devices     map[string]bool
	// Emails are the confirmed email addresses on the account.
	Emails []string
	// AccountData is the account's global account data, by type.
	AccountData map[string]any
}

// Room is a createRoom request as the server sent it.
type Room struct {
	ID      string
	Creator string
	Body    map[string]any
}

// ServerName is the fake homeserver's server name.
const ServerName = "test.local"

// New starts a fake Synapse with the given registration shared secret. It stops
// when the test ends.
func New(t *testing.T, secret string) *Synapse {
	t.Helper()
	s := &Synapse{
		Secret:         secret,
		nonces:         map[string]bool{},
		tokens:         map[string]session{},
		openIDTokens:   map[string]string{},
		Users:          map[string]*User{},
		Joined:         map[string][]string{},
		TakenUsernames: map[string]bool{},
		state:          map[string]map[string]any{},
		Media:          map[string]Media{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /_synapse/admin/v1/register", s.nonce)
	mux.HandleFunc("POST /_synapse/admin/v1/register", s.register)
	mux.HandleFunc("POST /_matrix/client/v3/login", s.login)
	mux.HandleFunc("POST /_matrix/client/v3/logout", s.auth(s.logout))
	mux.HandleFunc("GET /_matrix/client/v3/account/whoami", s.auth(s.whoami))
	mux.HandleFunc("POST /_matrix/client/v3/createRoom", s.auth(s.createRoom))
	mux.HandleFunc("GET /_matrix/client/v3/joined_rooms", s.auth(s.joinedRooms))
	mux.HandleFunc("POST /_synapse/admin/v1/users/{userID}/override_ratelimit", s.auth(s.overrideRatelimit))
	mux.HandleFunc("GET /_matrix/client/v3/rooms/{roomID}/state/{type}/{key...}", s.auth(s.roomState))
	mux.HandleFunc("GET /_matrix/client/v3/rooms/{roomID}/state/{type}", s.auth(s.roomState))
	mux.HandleFunc("POST /_matrix/client/v3/rooms/{roomID}/invite", s.auth(s.invite))
	mux.HandleFunc("POST /_matrix/client/v3/rooms/{roomID}/kick", s.auth(s.kick))
	mux.HandleFunc("GET /_matrix/client/v3/rooms/{roomID}/state", s.auth(s.allState))
	mux.HandleFunc("GET /_matrix/client/v3/rooms/{roomID}/joined_members", s.auth(s.joinedMembers))
	mux.HandleFunc("GET /_matrix/client/v1/media/thumbnail/{server}/{mediaID}", s.auth(s.thumbnail))
	mux.HandleFunc("DELETE /_synapse/admin/v1/rooms/{roomID}", s.auth(s.deleteRoom))
	mux.HandleFunc("POST /_synapse/admin/v1/reset_password/{userID}", s.auth(s.resetPassword))
	mux.HandleFunc("GET /_synapse/admin/v2/users/{userID}/devices", s.auth(s.devices))
	mux.HandleFunc("POST /_synapse/admin/v2/users/{userID}/delete_devices", s.auth(s.deleteDevices))
	mux.HandleFunc("GET /_matrix/client/v3/sync", s.auth(s.sync))
	mux.HandleFunc("GET /_synapse/admin/v2/users/{userID}", s.auth(s.adminUser))
	mux.HandleFunc("GET /_synapse/admin/v1/users/{userID}/accountdata", s.auth(s.accountData))
	mux.HandleFunc("GET /_matrix/federation/v1/openid/userinfo", s.openIDUserinfo)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// User returns the user with this ID, or nil.
func (s *Synapse) User(id string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Users[id]
}

// TokenOwner returns the user an access token belongs to, or "".
func (s *Synapse) TokenOwner(token string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokens[token].userID
}

func (s *Synapse) nonce(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	n := fmt.Sprintf("nonce%d", s.nextID)
	s.nonces[n] = true
	write(w, 200, map[string]string{"nonce": n})
}

func (s *Synapse) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nonce, Username, Password, Displayname, Mac string
		Admin                                       bool
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fail(w, 400, "M_NOT_JSON", "bad JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.nonces[in.Nonce] {
		fail(w, 400, "M_UNKNOWN", "unrecognised nonce")
		return
	}
	delete(s.nonces, in.Nonce)

	flag := "notadmin"
	if in.Admin {
		flag = "admin"
	}
	mac := hmac.New(sha1.New, []byte(s.Secret))
	mac.Write([]byte(strings.Join([]string{in.Nonce, in.Username, in.Password, flag}, "\x00")))
	if !hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(in.Mac)) {
		fail(w, 403, "M_FORBIDDEN", "HMAC incorrect")
		return
	}

	id := "@" + in.Username + ":" + ServerName
	if s.Users[id] != nil || s.TakenUsernames[in.Username] {
		fail(w, 400, "M_USER_IN_USE", "User ID already taken.")
		return
	}
	u := &User{ID: id, Password: in.Password, DisplayName: in.Displayname, Admin: in.Admin, Devices: map[string]bool{}}
	s.Users[id] = u
	write(w, 200, s.newSessionLocked(u, ""))
}

func (s *Synapse) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Type       string `json:"type"`
		Identifier struct {
			User string `json:"user"`
		} `json:"identifier"`
		Password string `json:"password"`
		DeviceID string `json:"device_id"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || in.Type != "m.login.password" {
		fail(w, 400, "M_UNKNOWN", "bad login")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LoginAddresses = append(s.LoginAddresses, r.Header.Get("X-Forwarded-For"))
	u := s.Users["@"+in.Identifier.User+":"+ServerName]
	if u == nil || u.Password != in.Password {
		fail(w, 403, "M_FORBIDDEN", "Invalid username or password")
		return
	}
	write(w, 200, s.newSessionLocked(u, in.DeviceID))
}

func (s *Synapse) newSessionLocked(u *User, deviceID string) map[string]string {
	s.nextID++
	if deviceID == "" {
		deviceID = fmt.Sprintf("DEVICE%d", s.nextID)
	}
	token := fmt.Sprintf("token%d", s.nextID)
	u.Devices[deviceID] = true
	s.tokens[token] = session{u.ID, deviceID}
	return map[string]string{"user_id": u.ID, "access_token": token, "device_id": deviceID}
}

// auth rejects requests without a valid access token and passes the caller's
// user ID on.
func (s *Synapse) auth(next func(w http.ResponseWriter, r *http.Request, userID string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		userID := s.TokenOwner(token)
		if userID == "" {
			fail(w, 401, "M_UNKNOWN_TOKEN", "Invalid access token")
			return
		}
		next(w, r, userID)
	}
}

func (s *Synapse) logout(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	s.Logouts++
	write(w, 200, map[string]any{})
}

func (s *Synapse) whoami(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	device := s.tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")].deviceID
	write(w, 200, map[string]any{"user_id": userID, "device_id": device, "is_guest": false})
}

func (s *Synapse) createRoom(w http.ResponseWriter, r *http.Request, userID string) {
	var body map[string]any
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		fail(w, 400, "M_NOT_JSON", "bad JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	id := fmt.Sprintf("!room%d:%s", s.nextID, ServerName)
	s.Rooms = append(s.Rooms, Room{ID: id, Creator: userID, Body: body})
	s.Joined[userID] = append(s.Joined[userID], id)
	s.state[id] = map[string]any{}
	if initial, ok := body["initial_state"].([]any); ok {
		for _, e := range initial {
			e, _ := e.(map[string]any)
			typ, _ := e["type"].(string)
			key, _ := e["state_key"].(string)
			s.state[id][typ+"\x00"+key] = e["content"]
		}
	}
	// As Synapse does, name and topic become state events.
	if name, ok := body["name"]; ok {
		s.state[id]["m.room.name\x00"] = map[string]any{"name": name}
	}
	if topic, ok := body["topic"]; ok {
		s.state[id]["m.room.topic\x00"] = map[string]any{"topic": topic}
	}
	// Synapse merges the override into the preset's power levels; the
	// override alone is enough for the tests.
	if pl, ok := body["power_level_content_override"]; ok {
		s.state[id]["m.room.power_levels\x00"] = pl
	}
	write(w, 200, map[string]string{"room_id": id})
}

// SetState sets a state event in a room, as if a member had sent it.
func (s *Synapse) SetState(roomID, eventType, stateKey string, content any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state[roomID] == nil {
		s.state[roomID] = map[string]any{}
	}
	s.state[roomID][eventType+"\x00"+stateKey] = content
}

// SetStateAs is SetState sent by sender, as a client would: syncs show it,
// with the content it replaced.
func (s *Synapse) SetStateAs(sender, roomID, eventType, stateKey string, content any) {
	s.mu.Lock()
	prev := s.state[roomID][eventType+"\x00"+stateKey]
	s.changes = append(s.changes, stateChange{roomID, eventType, stateKey, sender, content, prev})
	s.mu.Unlock()
	s.SetState(roomID, eventType, stateKey, content)
}

// State returns a state event's content in a room, or nil if it has none.
func (s *Synapse) State(roomID, eventType, stateKey string) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state[roomID][eventType+"\x00"+stateKey]
}

// invite lets members of a room invite someone, which sets their m.room.member
// to "invite". It doesn't check power levels.
func (s *Synapse) invite(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		UserID string `json:"user_id"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.UserID == "" {
		fail(w, 400, "M_NOT_JSON", "bad JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID := r.PathValue("roomID")
	if !slices.Contains(s.Joined[userID], roomID) {
		fail(w, 403, "M_FORBIDDEN", "You aren't a member of the room")
		return
	}
	if slices.Contains(s.Joined[body.UserID], roomID) {
		fail(w, 403, "M_FORBIDDEN", body.UserID+" is already in the room.")
		return
	}
	s.state[roomID]["m.room.member\x00"+body.UserID] = map[string]any{"membership": "invite"}
	write(w, 200, map[string]any{})
}

// kick lets members of a room remove someone from it, or withdraw their
// invitation. It doesn't check power levels.
func (s *Synapse) kick(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		UserID string `json:"user_id"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.UserID == "" {
		fail(w, 400, "M_NOT_JSON", "bad JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID := r.PathValue("roomID")
	if !slices.Contains(s.Joined[userID], roomID) {
		fail(w, 403, "M_FORBIDDEN", "You aren't a member of the room")
		return
	}
	s.Joined[body.UserID] = slices.DeleteFunc(s.Joined[body.UserID], func(id string) bool { return id == roomID })
	s.state[roomID]["m.room.member\x00"+body.UserID] = map[string]any{"membership": "leave"}
	write(w, 200, map[string]any{})
}

// allState serves a room's state events to members of the room. Those who
// joined with Join get a "join" membership event, whatever was set before.
func (s *Synapse) allState(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID := r.PathValue("roomID")
	if !slices.Contains(s.Joined[userID], roomID) {
		fail(w, 403, "M_FORBIDDEN", "You aren't a member of the room")
		return
	}
	events := []map[string]any{}
	joined := map[string]bool{}
	for member, rooms := range s.Joined {
		if slices.Contains(rooms, roomID) {
			joined[member] = true
			events = append(events, map[string]any{"type": "m.room.member", "state_key": member, "content": map[string]any{"membership": "join"}})
		}
	}
	for key, content := range s.state[roomID] {
		typ, stateKey, _ := strings.Cut(key, "\x00")
		if typ == "m.room.member" && joined[stateKey] {
			continue
		}
		events = append(events, map[string]any{"type": typ, "state_key": stateKey, "content": content})
	}
	write(w, 200, events)
}

// roomState serves a state event to members of the room.
func (s *Synapse) roomState(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID := r.PathValue("roomID")
	if !slices.Contains(s.Joined[userID], roomID) {
		fail(w, 403, "M_FORBIDDEN", "You aren't a member of the room")
		return
	}
	content, ok := s.state[roomID][r.PathValue("type")+"\x00"+r.PathValue("key")]
	if !ok {
		fail(w, 404, "M_NOT_FOUND", "Event not found")
		return
	}
	write(w, 200, content)
}

// thumbnail serves an uploaded file as it is.
func (s *Synapse) thumbnail(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	m, ok := s.Media["mxc://"+r.PathValue("server")+"/"+r.PathValue("mediaID")]
	s.mu.Unlock()
	if !ok {
		fail(w, 404, "M_NOT_FOUND", "Not found")
		return
	}
	w.Header().Set("Content-Type", m.ContentType)
	w.Write(m.Data)
}

// Join makes userID a member of roomID, as if they had joined it from their
// own client.
func (s *Synapse) Join(userID, roomID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Joined[userID] = append(s.Joined[userID], roomID)
}

// joinedMembers lists a room's joined members, with the display name from
// their m.room.member state, if set, to members of the room.
func (s *Synapse) joinedMembers(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID := r.PathValue("roomID")
	if !slices.Contains(s.Joined[userID], roomID) {
		fail(w, 403, "M_FORBIDDEN", "You aren't a member of the room")
		return
	}
	joined := map[string]any{}
	for member, rooms := range s.Joined {
		if !slices.Contains(rooms, roomID) {
			continue
		}
		var m struct {
			DisplayName string `json:"displayname"`
		}
		// Tests set state as any type that encodes to the event's JSON.
		if raw, err := json.Marshal(s.state[roomID]["m.room.member\x00"+member]); err == nil {
			json.Unmarshal(raw, &m)
		}
		joined[member] = map[string]any{"display_name": m.DisplayName}
	}
	write(w, 200, map[string]any{"joined": joined})
}

func (s *Synapse) joinedRooms(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rooms := s.Joined[userID]
	if rooms == nil {
		rooms = []string{}
	}
	write(w, 200, map[string]any{"joined_rooms": rooms})
}

func (s *Synapse) overrideRatelimit(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.requireAdminLocked(w, userID) {
		return
	}
	s.RateLimitLifted = append(s.RateLimitLifted, r.PathValue("userID"))
	write(w, 200, map[string]any{})
}

// deleteRoom lets server admins delete a room: everyone leaves it and its
// state is gone.
func (s *Synapse) deleteRoom(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.requireAdminLocked(w, userID) {
		return
	}
	roomID := r.PathValue("roomID")
	for user, rooms := range s.Joined {
		s.Joined[user] = slices.DeleteFunc(rooms, func(id string) bool { return id == roomID })
	}
	delete(s.state, roomID)
	write(w, 200, map[string]any{"kicked_users": []string{}})
}

// requireAdminLocked writes a 403 and returns false unless caller is a
// server admin.
func (s *Synapse) requireAdminLocked(w http.ResponseWriter, caller string) bool {
	if u := s.Users[caller]; u == nil || !u.Admin {
		fail(w, 403, "M_FORBIDDEN", "You are not a server admin")
		return false
	}
	return true
}

// adminUserLocked returns the user an admin request is about, or writes the
// error and returns nil.
func (s *Synapse) adminUserLocked(w http.ResponseWriter, r *http.Request, caller string) *User {
	if !s.requireAdminLocked(w, caller) {
		return nil
	}
	u := s.Users[r.PathValue("userID")]
	if u == nil {
		fail(w, 404, "M_NOT_FOUND", "User not found")
	}
	return u
}

// resetPassword lets server admins set a user's password. The fake only
// supports keeping the user's devices signed in.
func (s *Synapse) resetPassword(w http.ResponseWriter, r *http.Request, userID string) {
	var in struct {
		NewPassword   string `json:"new_password"`
		LogoutDevices *bool  `json:"logout_devices"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || in.LogoutDevices == nil || *in.LogoutDevices {
		fail(w, 400, "M_UNKNOWN", "bad request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.adminUserLocked(w, r, userID)
	if u == nil {
		return
	}
	u.Password = in.NewPassword
	write(w, 200, map[string]any{})
}

func (s *Synapse) devices(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.adminUserLocked(w, r, userID)
	if u == nil {
		return
	}
	devices := []map[string]string{}
	for id := range u.Devices {
		devices = append(devices, map[string]string{"device_id": id, "user_id": u.ID})
	}
	write(w, 200, map[string]any{"devices": devices, "total": len(devices)})
}

// deleteDevices signs a user out on the listed devices.
func (s *Synapse) deleteDevices(w http.ResponseWriter, r *http.Request, userID string) {
	var in struct {
		Devices []string `json:"devices"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fail(w, 400, "M_NOT_JSON", "bad JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.adminUserLocked(w, r, userID)
	if u == nil {
		return
	}
	for _, id := range in.Devices {
		delete(u.Devices, id)
	}
	for token, login := range s.tokens {
		if login.userID == u.ID && !u.Devices[login.deviceID] {
			delete(s.tokens, token)
		}
	}
	write(w, 200, map[string]any{})
}

// OpenIDToken issues an OpenID token for userID, as
// /_matrix/client/v3/user/{userId}/openid/request_token would for them.
func (s *Synapse) OpenIDToken(userID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	token := fmt.Sprintf("openid%d", s.nextID)
	s.openIDTokens[token] = userID
	return token
}

// openIDUserinfo says who an OpenID token belongs to, as the federation API
// does for other servers.
func (s *Synapse) openIDUserinfo(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	userID, ok := s.openIDTokens[r.URL.Query().Get("access_token")]
	if !ok {
		fail(w, 401, "M_UNKNOWN_TOKEN", "Access Token unknown or expired")
		return
	}
	write(w, 200, map[string]string{"sub": userID})
}

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, code, msg string) {
	write(w, status, map[string]string{"errcode": code, "error": msg})
}

// sync returns the state changes since the position in "since" in the rooms
// the caller has joined, without waiting. With no "since" it only gives the
// position.
func (s *Synapse) sync(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := fmt.Sprint(len(s.changes))
	join := map[string]any{}
	if since := r.URL.Query().Get("since"); since != "" {
		var from int
		fmt.Sscan(since, &from)
		events := map[string][]any{}
		for _, c := range s.changes[min(from, len(s.changes)):] {
			if !slices.Contains(s.Joined[userID], c.roomID) {
				continue
			}
			e := map[string]any{"type": c.eventType, "state_key": c.stateKey, "sender": c.sender, "content": c.content}
			if c.prevContent != nil {
				e["unsigned"] = map[string]any{"prev_content": c.prevContent}
			}
			events[c.roomID] = append(events[c.roomID], e)
		}
		for roomID, es := range events {
			join[roomID] = map[string]any{"timeline": map[string]any{"events": es}}
		}
	}
	write(w, 200, map[string]any{"next_batch": next, "rooms": map[string]any{"join": join}})
}

func (s *Synapse) adminUser(w http.ResponseWriter, r *http.Request, caller string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.adminUserLocked(w, r, caller)
	if u == nil {
		return
	}
	threepids := []map[string]string{}
	for _, e := range u.Emails {
		threepids = append(threepids, map[string]string{"medium": "email", "address": e})
	}
	write(w, 200, map[string]any{"name": u.ID, "threepids": threepids})
}

func (s *Synapse) accountData(w http.ResponseWriter, r *http.Request, caller string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.adminUserLocked(w, r, caller)
	if u == nil {
		return
	}
	global := u.AccountData
	if global == nil {
		global = map[string]any{}
	}
	write(w, 200, map[string]any{"account_data": map[string]any{"global": global, "rooms": map[string]any{}}})
}
