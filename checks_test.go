package xcrop

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Shapes copied from the live API (29/11/2026). Up to 1.3.0 Found decoded a "found" key the API
// never sends, so every check read false.
func TestInteractionChecksSetFound(t *testing.T) {
	var lastQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastQuery = r.URL.Path + "?" + r.URL.RawQuery
		switch r.URL.Path {
		case "/tweets/1/check-retweet":
			_, _ = w.Write([]byte(`{"data":{"retweeted":true,"verified":true,"username":"jack","source":"reposts_tab","scanned":{"reposts":20,"reposts_read":"ok","reposts_more":true}},"meta":{}}`))
		case "/tweets/1/check-reply":
			_, _ = w.Write([]byte(`{"data":{"replied":true,"verified":false,"tags_required":2,"tags_found":1,"tags_met":false,"username":"jack"},"meta":{}}`))
		default:
			_, _ = w.Write([]byte(`{"data":{"quoted":false,"verified":false,"username":"jack"},"meta":{}}`))
		}
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL), WithMaxRetries(0))
	ctx := context.Background()

	rt, err := c.Tweets.CheckRetweet(ctx, "1", "jack")
	if err != nil || !rt.Found || !rt.Verified || rt.Scanned == nil || !rt.Scanned.RepostsMore {
		t.Fatalf("retweet: %+v err=%v", rt, err)
	}
	rp, err := c.Tweets.CheckReply(ctx, "1", "jack", &CheckOptions{MinTags: 2})
	if err != nil || !rp.Found || rp.Verified || rp.TagsFound != 1 {
		t.Fatalf("reply: %+v err=%v", rp, err)
	}
	if lastQuery != "/tweets/1/check-reply?min_tags=2&username=jack" {
		t.Fatalf("reply query: %s", lastQuery)
	}
	qt, err := c.Tweets.CheckQuote(ctx, "1", "jack")
	if err != nil || qt.Found {
		t.Fatalf("quote: %+v err=%v", qt, err)
	}
}
