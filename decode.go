package gerrit

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// xssiPrefix is prepended by Gerrit to every JSON response to defeat
// cross-site script inclusion (JSON hijacking). It must be stripped before the
// body can be decoded.
var xssiPrefix = []byte(")]}'")

// stripXSSI removes Gerrit's magic prefix (and the following newline, if any)
// from a response body. It is safe to call on bodies that do not carry it.
func stripXSSI(b []byte) []byte {
	if bytes.HasPrefix(b, xssiPrefix) {
		b = b[len(xssiPrefix):]
		// Gerrit follows the prefix with a newline.
		if len(b) > 0 && b[0] == '\n' {
			b = b[1:]
		}
	}
	return b
}

// decodeJSON unmarshals an already XSSI-stripped body into v. A nil v or an
// empty body is treated as success (e.g. for endpoints with no content).
func decodeJSON(body []byte, v any) error {
	if v == nil || len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("gerrit: decode response: %w", err)
	}
	return nil
}

// decodeBase64Content decodes the base64-encoded text returned by Gerrit's file
// and commit-message content endpoints.
func decodeBase64Content(body []byte) ([]byte, error) {
	s := string(bytes.TrimSpace(body))
	// Gerrit uses standard base64 for content payloads.
	out, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		// Some deployments emit URL-safe base64; fall back before failing.
		if out2, err2 := base64.URLEncoding.DecodeString(s); err2 == nil {
			return out2, nil
		}
		return nil, fmt.Errorf("gerrit: decode base64 content: %w", err)
	}
	return out, nil
}
