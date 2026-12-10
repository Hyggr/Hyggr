package push

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSummarize(t *testing.T) {
	base := notification{EventID: "$e", RoomID: "!r", Sender: "@ann:x", SenderDisplayName: "Ann", RoomName: "Picnic"}
	tests := []struct {
		name    string
		typ     string
		content string // JSON; "" when left out
		want    string // "" for no notification
	}{
		{"text", "m.room.message", `{"msgtype": "m.text", "body": "See you there"}`, "Ann: See you there"},
		{"plugin with fallback", "m.room.message", `{"msgtype": "hyggr.wheel", "body": "Spun the wheel"}`, "Ann: Spun the wheel"},
		{"date changed", "m.room.message", `{"msgtype": "hyggr.event_change", "body": "Changed the date to Sat, 13 December at 18:00"}`, "Ann changed the date to Sat, 13 December at 18:00"},
		{"place removed", "m.room.message", `{"msgtype": "hyggr.event_change", "body": "Removed the place"}`, "Ann removed the place"},
		{"picture", "m.room.message", `{"msgtype": "m.image", "body": "IMG_1.jpg"}`, "Ann sent a picture"},
		{"edit", "m.room.message", `{"body": "* fixed", "m.relates_to": {"rel_type": "m.replace"}}`, ""},
		{"empty", "m.room.message", `{"msgtype": "m.text", "body": "  "}`, ""},
		{"content left out", "m.room.message", "", "Ann sent a message"},
		{"poll", "m.poll.start", `{}`, "Ann started a poll"},
		{"encrypted", "m.room.encrypted", `{"algorithm": "m.megolm.v1.aes-sha2"}`, "Ann sent a message"},
		{"encrypted edit", "m.room.encrypted", `{"m.relates_to": {"rel_type": "m.replace"}}`, ""},
		{"encrypted vote", "m.room.encrypted", `{"m.relates_to": {"rel_type": "m.reference"}}`, ""},
		{"encrypted reaction", "m.room.encrypted", `{"m.relates_to": {"rel_type": "m.annotation"}}`, ""},
		{"membership", "m.room.member", `{"membership": "invite"}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := base
			n.Type = tt.typ
			if tt.content != "" {
				if err := json.Unmarshal([]byte(tt.content), &n.Content); err != nil {
					t.Fatal(err)
				}
			}
			title, body, ok := summarize(n)
			if tt.want == "" {
				if ok {
					t.Fatalf("got %q, want no notification", body)
				}
				return
			}
			if !ok || title != "Picnic" || body != tt.want {
				t.Fatalf("got %q / %q (%v), want Picnic / %q", title, body, ok, tt.want)
			}
		})
	}

	n := base
	n.EventID = ""
	if _, _, ok := summarize(n); ok {
		t.Error("a badge-only update (no event) should not notify")
	}
	n = base
	n.Type, n.Content = "m.room.message", &content{Body: strings.Repeat("é", 500)}
	if _, body, _ := summarize(n); len([]rune(body)) != maxBodyRunes {
		t.Errorf("long text is %d characters, want %d", len([]rune(body)), maxBodyRunes)
	}
}

func TestIsPushService(t *testing.T) {
	for endpoint, want := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":            true,
		"https://updates.push.services.mozilla.com/wpush/v2": true,
		"https://web.push.apple.com/QGx":                     true,
		"https://wns2-db5p.notify.windows.com/w/?token=x":    true,
		"http://fcm.googleapis.com/fcm/send/abc":             false,
		"https://fcm.googleapis.com:8443/fcm/send/abc":       false,
		"https://user@fcm.googleapis.com/x":                  false,
		"https://fcm.googleapis.com.evil.example/x":          false,
		"https://127.0.0.1/x":                                false,
		"https://localhost/x":                                false,
		"not a url":                                          false,
	} {
		if got := IsPushService(endpoint); got != want {
			t.Errorf("IsPushService(%q) = %v, want %v", endpoint, got, want)
		}
	}
}

// subscriber is a browser's side of a push subscription.
type subscriber struct {
	key  *ecdh.PrivateKey
	auth []byte
}

func newSubscriber(t *testing.T) subscriber {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)
	return subscriber{key, auth}
}

func (s subscriber) device(endpoint string) device {
	d := device{AppID: AppID, Pushkey: base64.RawURLEncoding.EncodeToString(s.key.PublicKey().Bytes())}
	d.Data.Endpoint = endpoint
	d.Data.Auth = base64.RawURLEncoding.EncodeToString(s.auth)
	return d
}

// decrypt opens an aes128gcm push message (RFC 8188, RFC 8291), as the browser does.
func (s subscriber) decrypt(t *testing.T, body []byte) []byte {
	t.Helper()
	salt, idLen := body[:16], int(body[20])
	serverKey, err := ecdh.P256().NewPublicKey(body[21 : 21+idLen])
	if err != nil {
		t.Fatal(err)
	}
	shared, err := s.key.ECDH(serverKey)
	if err != nil {
		t.Fatal(err)
	}
	info := append([]byte("WebPush: info\x00"), s.key.PublicKey().Bytes()...)
	info = append(info, serverKey.Bytes()...)
	ikm, err := hkdf.Key(sha256.New, shared, s.auth, string(info), 32)
	if err != nil {
		t.Fatal(err)
	}
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, body[21+idLen:], nil)
	if err != nil {
		t.Fatalf("decrypting the push: %v", err)
	}
	if rs := binary.BigEndian.Uint32(body[16:20]); rs == 0 {
		t.Fatal("record size is 0")
	}
	// The last record ends with 0x02 and padding.
	return plain[:bytes.LastIndexByte(plain, 2)]
}

func newGateway(t *testing.T, push *httptest.Server) *Gateway {
	t.Helper()
	public, private, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	return &Gateway{
		PublicKey: public, PrivateKey: private, Contact: "https://hyggr.example",
		Client:  push.Client(),
		Allowed: func(endpoint string) bool { return strings.HasPrefix(endpoint, push.URL) },
	}
}

func post(t *testing.T, g *Gateway, n notification) []string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"notification": n})
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, Path, bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var res struct {
		Rejected []string `json:"rejected"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil || res.Rejected == nil {
		t.Fatalf("response %q: want a rejected list (%v)", rec.Body.String(), err)
	}
	return res.Rejected
}

func TestGatewayDelivers(t *testing.T) {
	sub := newSubscriber(t)
	got := make(chan []byte, 1)
	var header http.Header
	push := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header
		body, _ := io.ReadAll(r.Body)
		got <- body
		w.WriteHeader(http.StatusCreated)
	}))
	defer push.Close()
	g := newGateway(t, push)

	rejected := post(t, g, notification{
		EventID: "$e", RoomID: "!r:x", Type: "m.room.message", SenderDisplayName: "Ann", RoomName: "Picnic",
		Content: &content{MsgType: "m.text", Body: "Bring a blanket"},
		Devices: []device{sub.device(push.URL + "/sub1")},
	})
	if len(rejected) != 0 {
		t.Fatalf("rejected = %v, want none", rejected)
	}
	var p payload
	if err := json.Unmarshal(sub.decrypt(t, <-got), &p); err != nil {
		t.Fatal(err)
	}
	if p.Title != "Picnic" || p.Body != "Ann: Bring a blanket" || p.RoomID != "!r:x" || p.EventID != "$e" {
		t.Errorf("payload = %+v", p)
	}
	if header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(header.Get("Authorization"), "vapid t=") {
		t.Errorf("headers = %v", header)
	}
}

func TestGatewayRejects(t *testing.T) {
	sub := newSubscriber(t)
	calls := 0
	push := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if strings.HasSuffix(r.URL.Path, "/gone") {
			w.WriteHeader(http.StatusGone)
			return
		}
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer push.Close()
	g := newGateway(t, push)

	gone, busy, other := sub.device(push.URL+"/gone"), newSubscriber(t).device(push.URL+"/busy"), newSubscriber(t).device(push.URL+"/other")
	elsewhere, badKey := newSubscriber(t).device("https://10.0.0.1/x"), sub.device(push.URL+"/bad-key")
	other.AppID = "some.other.app"
	badKey.Pushkey = "not-a-key"
	rejected := post(t, g, notification{
		EventID: "$e", Type: "m.room.message", Content: &content{Body: "hi"},
		Devices: []device{gone, busy, elsewhere, other, badKey},
	})
	if want := []string{gone.Pushkey, elsewhere.Pushkey, badKey.Pushkey}; strings.Join(rejected, ",") != strings.Join(want, ",") {
		t.Errorf("rejected = %v, want %v: an expired subscription, one that isn't a push service, and one with a broken key", rejected, want)
	}
	if calls != 2 {
		t.Errorf("push service called %d times, want 2 (not for another app's pusher or another address)", calls)
	}

	calls = 0
	if rejected := post(t, g, notification{Type: "m.room.message", Devices: []device{busy}}); len(rejected) != 0 || calls != 0 {
		t.Errorf("a badge-only update: rejected %v after %d calls, want nothing sent", rejected, calls)
	}
}
