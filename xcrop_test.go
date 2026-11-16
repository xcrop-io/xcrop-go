package xcrop

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTweetDecodesNewShape(t *testing.T) {
	raw := `{"id":"1","text":"hi","url":"https://x.com/a/status/1","lang":"en","is_long_post":true,
	"in_reply_to":{"tweet_id":"0","user_id":null,"username":"b"},
	"entities":{"urls":[],"mentions":[{"id":"9","username":"b","name":"B"}],"hashtags":["btc"],"symbols":["ETH"]},
	"metrics":{"likes":1,"quotes":2},"retweeted_tweet":{"id":"2","text":"orig"},
	"edit":{"is_edited":false,"edit_tweet_ids":["1"],"editable_until":null},
	"card":{"name":"poll2choice_text_only","poll":[{"label":"a","votes":3}]}}`
	var tw Tweet
	if err := json.Unmarshal([]byte(raw), &tw); err != nil {
		t.Fatal(err)
	}
	if tw.Entities.Hashtags[0].Tag != "btc" || tw.Entities.Symbols[0] != "ETH" || tw.Metrics.Quotes != 2 ||
		!tw.IsLongPost || *tw.InReplyTo.Username != "b" || tw.RetweetedTweet.ID != "2" || tw.Card.Poll[0].Votes != 3 {
		t.Fatalf("bad decode: %+v", tw)
	}
}

func TestErrorCodesAndReason(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"error":"User is suspended","code":"USER_SUSPENDED","reason":"suspended"}`))
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL), WithMaxRetries(0))
	_, err := c.Users.Get(context.Background(), UserID("44196397"))
	if !IsUserSuspended(err) || IsUserUnavailable(err) || !IsNotFound(err) {
		t.Fatalf("unexpected: %v", err)
	}
	if err.(*APIError).Reason != "suspended" {
		t.Fatal("reason not parsed")
	}
}

func TestQueryAndPaginationNextCursor(t *testing.T) {
	var queries []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Path+"?"+r.URL.RawQuery)
		if r.URL.Query().Get("cursor") == "" {
			_, _ = w.Write([]byte(`{"data":["1","2"],"meta":{"has_next_page":true,"next_cursor":"c2"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":["3"],"meta":{"has_next_page":false}}`))
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL), WithMaxRetries(0))
	ids, err := c.Users.ListFollowingIDs(context.Background(), "nasa", &PaginationParams{Count: 2, Since: "2026-01-01"}).Collect()
	if err != nil || len(ids) != 3 {
		t.Fatalf("ids=%v err=%v", ids, err)
	}
	if queries[0] != "/users/nasa/following-ids?count=2&since=2026-01-01" {
		t.Fatalf("query: %s", queries[0])
	}
}

// Before 1.2.0 every Users.Get / Tweets.Get failed: the API sends created_at in X's format and time.Time only
// decodes RFC 3339 ("parsing time ... cannot parse ... as 2006"). Measured live 16/11 on users/nasa and a tweet.
func TestCreatedAtXFormat(t *testing.T) {
	var u User
	if err := json.Unmarshal([]byte(`{"id":"11348282","username":"NASA","created_at":"Wed Dec 19 20:20:32 +0000 2007"}`), &u); err != nil {
		t.Fatalf("user decode: %v", err)
	}
	if u.CreatedAt.Year() != 2007 || u.Username != "NASA" {
		t.Fatalf("user created_at %v username %q", u.CreatedAt, u.Username)
	}
	var tw Tweet
	if err := json.Unmarshal([]byte(`{"id":"1","text":"x","created_at":"Sun Nov 15 00:33:08 +0000 2026","author":{"id":"2","created_at":"Mon Jan 02 15:04:05 +0000 2012"}}`), &tw); err != nil {
		t.Fatalf("tweet decode: %v", err)
	}
	if tw.CreatedAt.Year() != 2026 || tw.Author == nil || tw.Author.CreatedAt.Year() != 2012 {
		t.Fatalf("tweet created_at %v author %+v", tw.CreatedAt, tw.Author)
	}
	var iso User
	if err := json.Unmarshal([]byte(`{"id":"3","created_at":"2022-02-15T04:47:27.551Z"}`), &iso); err != nil || iso.CreatedAt.Year() != 2022 {
		t.Fatalf("iso created_at %v err %v", iso.CreatedAt, err)
	}
	var none User
	if err := json.Unmarshal([]byte(`{"id":"4","created_at":null}`), &none); err != nil || !none.CreatedAt.IsZero() {
		t.Fatalf("null created_at %v err %v", none.CreatedAt, err)
	}
}
