package models

import (
	"bytes"
	"encoding/json"
	"strings"
)

// MetaDataLinkMap kept for backward compatibility with older clients.
// Current RegisterUser flow does not require this field.
type MetaDataLinkMap map[string]string

// UnmarshalJSON accepts a JSON object or a string for backward-compatible APIs.
func (m *MetaDataLinkMap) UnmarshalJSON(data []byte) error {
	if m == nil {
		return nil
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || string(data) == "null" {
		*m = nil
		return nil
	}
	if data[0] == '{' {
		var raw map[string]string
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
		*m = MetaDataLinkMap(raw)
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	s = strings.TrimSpace(s)
	if s == "" {
		*m = nil
		return nil
	}
	*m = MetaDataLinkMap{"default": s}
	return nil
}
