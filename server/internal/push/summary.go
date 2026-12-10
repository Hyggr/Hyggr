package push

import (
	"cmp"
	"strings"
	"unicode/utf8"
)

// maxBodyRunes keeps a notification's text short: push services limit the size
// of what they carry, and a notification only shows a few lines.
const maxBodyRunes = 200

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
		if relType(c) == "m.replace" {
			return "", "", false
		}
		switch str(c, "msgtype") {
		case "m.image":
			body = who + " sent a picture"
		case "m.video":
			body = who + " sent a video"
		case "m.audio":
			body = who + " sent an audio message"
		case "m.file":
			body = who + " sent a file"
		case "m.location":
			body = who + " shared a location"
		default:
			text := strings.TrimSpace(str(c, "body"))
			if text == "" {
				return "", "", false
			}
			body = who + ": " + text
		}
	case "m.poll.start", "org.matrix.msc3381.poll.start":
		body = who + " started a poll"
	case "m.room.encrypted":
		// The gateway can't read it. Relations stay readable, and edits and
		// references (such as poll votes) only update something already there.
		if rt := relType(c); rt == "m.replace" || rt == "m.reference" {
			return "", "", false
		}
		body = who + " sent a message"
	default:
		return "", "", false
	}
	return truncate(title, 100), truncate(body, maxBodyRunes), true
}

func relType(content map[string]any) string {
	rel, _ := content["m.relates_to"].(map[string]any)
	return str(rel, "rel_type")
}

func str(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}
