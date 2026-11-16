package xcrop

import (
	"encoding/json"
	"time"
)

// The API sends created_at in X's own format ("Wed Dec 19 20:20:32 +0000 2007") on users and tweets, and ISO 8601 on
// some objects (communities). time.Time only decodes RFC 3339, so before 1.2.0 every Users.Get and Tweets.Get failed
// with "failed to decode response: parsing time". The field type stays time.Time (no breaking change); these
// UnmarshalJSON methods read created_at as a string and accept both formats. An empty or null value leaves it zero.

var createdAtLayouts = []string{time.RFC3339Nano, time.RFC3339, time.RubyDate, "2006-01-02T15:04:05.000Z"}

func parseCreatedAt(s string) (time.Time, bool) {
	for _, layout := range createdAtLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// UnmarshalJSON decodes a User, accepting X's created_at format as well as RFC 3339.
func (u *User) UnmarshalJSON(b []byte) error {
	type alias User
	aux := struct {
		*alias
		CreatedAt *string `json:"created_at"`
	}{alias: (*alias)(u)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	if aux.CreatedAt != nil {
		if t, ok := parseCreatedAt(*aux.CreatedAt); ok {
			u.CreatedAt = t
		}
	}
	return nil
}

// UnmarshalJSON decodes a Tweet, accepting X's created_at format as well as RFC 3339.
func (t *Tweet) UnmarshalJSON(b []byte) error {
	type alias Tweet
	aux := struct {
		*alias
		CreatedAt *string `json:"created_at"`
	}{alias: (*alias)(t)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	if aux.CreatedAt != nil {
		if ts, ok := parseCreatedAt(*aux.CreatedAt); ok {
			t.CreatedAt = ts
		}
	}
	return nil
}
