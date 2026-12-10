package push

import (
	"cmp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Hyggr/Hyggr/server/internal/text"
)

// maxTitleRunes and maxBodyRunes keep a notification short: push services
// limit the size of what they carry, and a notification only shows a few lines.
const (
	maxTitleRunes = 100
	maxBodyRunes  = 200
)

// sentFile is what a notification says for a message that's a file.
var sentFile = map[string]string{
	"m.image":    " sent a picture",
	"m.video":    " sent a video",
	"m.audio":    " sent an audio message",
	"m.file":     " sent a file",
	"m.location": " shared a location",
}

// summarize is the title and text of n's notification, or ok false for one that
// shouldn't be shown, such as an edit or a badge-only update.
func summarize(n notification) (title, body string, ok bool) {
	if n.EventID == "" {
		return "", "", false
	}
	who := cmp.Or(n.SenderDisplayName, n.Sender, "Someone")
	title = cmp.Or(n.RoomName, "Hyggr")
	c := n.Content
	switch n.Type {
	case "m.room.message":
		if c == nil {
			// A homeserver set not to include the content (push.include_content).
			body = who + " sent a message"
			break
		}
		if c.RelatesTo.RelType == "m.replace" {
			return "", "", false
		}
		if sent, ok := sentFile[c.MsgType]; ok {
			body = who + sent
			break
		}
		said := strings.TrimSpace(c.Body)
		if said == "" {
			return "", "", false
		}
		// A change message's body is what its sender did, e.g. "Changed the date to …".
		if c.MsgType == "hyggr.event_change" {
			first, size := utf8.DecodeRuneInString(said)
			body = who + " " + string(unicode.ToLower(first)) + said[size:]
			break
		}
		body = who + ": " + said
	case "m.poll.start", "org.matrix.msc3381.poll.start":
		body = who + " started a poll"
	case "m.room.encrypted":
		// The gateway can't read it. Relations stay readable, and edits,
		// reactions and references (such as poll votes) only update something
		// already there.
		if c == nil {
			body = who + " sent a message"
			break
		}
		if rt := c.RelatesTo.RelType; rt == "m.replace" || rt == "m.annotation" || rt == "m.reference" {
			return "", "", false
		}
		body = who + " sent a message"
	default:
		return "", "", false
	}
	return text.Truncate(title, maxTitleRunes), text.Truncate(body, maxBodyRunes), true
}
