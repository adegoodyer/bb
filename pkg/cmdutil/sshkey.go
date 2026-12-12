package cmdutil

import (
	"fmt"
	"strings"
)

// ShortSSHKey keeps an SSH public key's type and the ends of its base64 body,
// so key lists fit a terminal.
func ShortSSHKey(key string) string {
	typ, body, ok := strings.Cut(key, " ")
	if !ok {
		return key
	}
	body, _, _ = strings.Cut(body, " ")
	if len(body) <= 20 {
		return key
	}
	return fmt.Sprintf("%s %s…%s", typ, body[:10], body[len(body)-6:])
}
