package xcrop

import (
	"context"
	"encoding/json"
	"io"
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

func TestWriteMethods(t *testing.T) {
	type call struct{ method, path, body string }
	var got []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, call{r.Method, r.URL.Path, string(b)})
		_, _ = w.Write([]byte(`{"success":true,"data":{"tweet_id":"5","bookmarked":true,"pinned":true,"already":true,"user_id":"9","username":"nasa","muted":true,"blocked":true,"updated":["name"],"recipient_id":"9","message_id":"m1","conversation_id":"c1","media_id":"77"},"meta":{"latency_ms":1}}`))
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL), WithMaxRetries(0))
	ctx := context.Background()

	if r, err := c.Tweets.Bookmark(ctx, "5"); err != nil || !r.Bookmarked || !r.Already {
		t.Fatalf("bookmark %+v %v", r, err)
	}
	_, _ = c.Tweets.Unbookmark(ctx, "5")
	_, _ = c.Tweets.Pin(ctx, "5")
	_, _ = c.Tweets.Unpin(ctx, "5")
	if r, err := c.Users.Mute(ctx, "nasa"); err != nil || r.Username == nil || *r.Username != "nasa" {
		t.Fatalf("mute %+v %v", r, err)
	}
	_, _ = c.Users.Unmute(ctx, "nasa")
	_, _ = c.Users.Block(ctx, "id:9")
	_, _ = c.Users.Unblock(ctx, "nasa")
	name := "New"
	if r, err := c.Account.UpdateProfile(ctx, &UpdateProfileParams{Name: &name}); err != nil || r.Updated[0] != "name" {
		t.Fatalf("profile %+v %v", r, err)
	}
	if r, err := c.DM.Send(ctx, &SendDMParams{Username: "nasa", Text: "hi"}); err != nil || *r.MessageID != "m1" {
		t.Fatalf("dm %+v %v", r, err)
	}
	if r, err := c.Media.Upload(ctx, &UploadMediaParams{Base64: "AAAA", MimeType: "image/png"}); err != nil || r.MediaID != "77" {
		t.Fatalf("media %+v %v", r, err)
	}
	_, _ = c.Tweets.CreateWithParams(ctx, &CreateTweetParams{Text: "x", CommunityID: "1493446837214187523", MediaIDs: []string{"77"}})

	want := []call{
		{"POST", "/tweets/5/bookmark", ""}, {"DELETE", "/tweets/5/bookmark", ""},
		{"POST", "/tweets/5/pin", ""}, {"DELETE", "/tweets/5/pin", ""},
		{"POST", "/users/nasa/mute", ""}, {"DELETE", "/users/nasa/mute", ""},
		{"POST", "/users/id:9/block", ""}, {"DELETE", "/users/nasa/block", ""},
		{"POST", "/account/profile", `{"name":"New"}`},
		{"POST", "/dm/send", `{"username":"nasa","text":"hi"}`},
		{"POST", "/media/upload", `{"base64":"AAAA","mime_type":"image/png"}`},
		{"POST", "/tweets/create", `{"text":"x","media_ids":["77"],"community_id":"1493446837214187523"}`},
	}
	if len(got) != len(want) {
		t.Fatalf("calls %d != %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("call %d: got %+v want %+v", i, got[i], want[i])
		}
	}
	if _, err := c.Account.UpdateProfile(ctx, &UpdateProfileParams{}); err == nil {
		t.Fatal("empty profile update must fail locally")
	}
}

func TestIncludeRepliesQuery(t *testing.T) {
	var raw []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw = append(raw, r.URL.Path+"?"+r.URL.RawQuery)
		_, _ = w.Write([]byte(`{"data":[],"meta":{}}`))
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL), WithMaxRetries(0))
	f := false
	_, _, _ = c.Tweets.GetQuotes(context.Background(), "1", &PaginationParams{IncludeReplies: &f})
	_, _, _ = c.Lists.GetTweets(context.Background(), "2", &PaginationParams{Count: 5})
	if raw[0] != "/tweets/1/quotes?include_replies=false" || raw[1] != "/lists/2/tweets?count=5" {
		t.Fatalf("queries: %v", raw)
	}
}

func TestWriteErrorCodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"error":"X refused this request","code":"X_REFUSED","x_reason":"not your tweet"}`))
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL), WithMaxRetries(0))
	_, err := c.Tweets.Pin(context.Background(), "1")
	if !HasCode(err, ErrCodeXRefused) || err.(*APIError).XReason != "not your tweet" {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestNewResponseFields(t *testing.T) {
	var tw Tweet
	raw := `{"id":"1","text":"x","created_at":"Sun Nov 15 00:33:08 +0000 2026",
	"author":{"id":"2","username":"a","created_at":"Mon Jan 02 15:04:05 +0000 2012","description":null,"following":5,"tweets_count":7,"can_dm":true,"pinned_tweet_ids":["1"],"banner_image":null,"likes_count":null},
	"is_pinned":true,"conversation_controlled":null,"limited_reply":false,"display_text_range":[0,12],"community":{"id":"9","name":"C"},
	"media":[{"type":"video","url":"u","alt_text":null,"media_key":"3_1","width":null,"video":{"duration_ms":1000,"aspect_ratio":[16,9],"variants":[{"bitrate":null,"content_type":"application/x-mpegURL","url":"m"},{"bitrate":832000,"content_type":"video/mp4","url":"v"}]}}],
	"place":{"id":"p","name":"N","place_type":"city","bounding_box":[[[1,2],[3,4]]]}}`
	if err := json.Unmarshal([]byte(raw), &tw); err != nil {
		t.Fatal(err)
	}
	if tw.Author.CreatedAt.Year() != 2012 || *tw.Author.Following != 5 || *tw.Author.CanDM != true ||
		*tw.IsPinned != true || tw.ConversationControlled != nil || tw.DisplayTextRange[1] != 12 || *tw.Community.Name != "C" ||
		*tw.Media[0].MediaKey != "3_1" || tw.Media[0].Video.Variants[0].Bitrate != nil || *tw.Media[0].Video.Variants[1].Bitrate != 832000 ||
		tw.Media[0].Video.AspectRatio[0] != 16 || *tw.Place.PlaceType != "city" || len(tw.Place.BoundingBox) == 0 {
		t.Fatalf("bad decode: %+v", tw)
	}
	var cm Community
	if err := json.Unmarshal([]byte(`{"id":"1","name":"c","rules":[{"id":"r1","name":"n","description":"d"}],"members_preview":[{"id":"5","username":"m","created_at":"Mon Jan 02 15:04:05 +0000 2012"}]}`), &cm); err != nil {
		t.Fatal(err)
	}
	if *cm.Rules[0].ID != "r1" || cm.MembersPreview[0].Username != "m" {
		t.Fatalf("community: %+v", cm)
	}
	var m Meta
	if err := json.Unmarshal([]byte(`{"unavailable":[{"username":"x","reason":"suspended"}],"as_of":"2026-11-16T10:00:00Z"}`), &m); err != nil || m.Unavailable[0].Reason != "suspended" || m.AsOf == "" {
		t.Fatalf("meta: %+v %v", m, err)
	}
}
