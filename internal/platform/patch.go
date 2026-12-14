package platform

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// Present lists the top-level keys of a PATCH body. A key left out leaves its field unchanged,
// one sent as null clears it: the parsed body alone cannot tell the two apart. The schema
// validator lets null through for any optional field, so required lists the fields that may be
// left out but never cleared; null for one of them is invalid_request.
func Present(raw []byte, required ...string) (map[string]bool, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	var bad []string
	for _, k := range required {
		if v, ok := m[k]; ok && bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			bad = append(bad, "body."+k)
		}
	}
	if bad != nil {
		return nil, &Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": bad}}
	}
	keys := make(map[string]bool, len(m))
	for k := range m {
		keys[k] = true
	}
	return keys, nil
}
