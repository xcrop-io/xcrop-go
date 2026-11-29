package xcrop

import (
	"context"
	"fmt"
	"strconv"
)

// InteractionCheck is the result of CheckRetweet / CheckReply / CheckQuote.
//
// The API names the answer per check (retweeted / replied / quoted). Found carries it under one
// name for all three; up to 1.3.0 Found was decoded from a "found" key the API never sends, so it
// was always false.
type InteractionCheck struct {
	// Found is set by the SDK from Retweeted, Replied or Quoted.
	Found bool `json:"-"`
	// Verified is Found AND every condition met (MinTags): gate on this one.
	Verified  bool   `json:"verified"`
	Retweeted bool   `json:"retweeted,omitempty"`
	Replied   bool   `json:"replied,omitempty"`
	Quoted    bool   `json:"quoted,omitempty"`
	TweetID   string `json:"tweetId,omitempty"`
	Username  string `json:"username"`
	CheckedAt string `json:"checkedAt,omitempty"`
	// Source (CheckRetweet): "reposts_tab" when found, else "none".
	Source string `json:"source,omitempty"`
	// Scanned says how far the check looked. A false answer means "not in the newest items X
	// served", not "never": CheckRetweet reads the account's newest reposts, and RepostsMore
	// true means older history was not read. For a post checked days later, match against
	// Tweets.GetRetweeters instead.
	Scanned      *CheckScanned `json:"scanned,omitempty"`
	TagsRequired int           `json:"tags_required,omitempty"`
	TagsFound    int           `json:"tags_found,omitempty"`
	TagsMet      bool          `json:"tags_met,omitempty"`
	ReplyTweet   *Tweet        `json:"replyTweet,omitempty"`
	QuoteTweet   *Tweet        `json:"quoteTweet,omitempty"`
}

// CheckScanned is InteractionCheck.Scanned.
type CheckScanned struct {
	Reposts      int    `json:"reposts,omitempty"`
	RepostsRead  string `json:"reposts_read,omitempty"`
	RepostsEnded bool   `json:"reposts_ended,omitempty"`
	RepostsMore  bool   `json:"reposts_more,omitempty"`
	Items        int    `json:"items,omitempty"`
	Own          int    `json:"own,omitempty"`
}

// CheckOptions are optional parameters for CheckReply / CheckQuote.
type CheckOptions struct {
	// MinTags (0-20) also requires that many @mentions in the reply or quote.
	MinTags int
}

// InteractionCheckResponse wraps an interaction check result.
type InteractionCheckResponse struct {
	Data InteractionCheck `json:"data"`
	Meta Meta             `json:"meta"`
}

// CheckRetweet checks if a user retweeted a tweet. It reads the account's newest reposts, which
// suits "verify right after the user clicked"; see InteractionCheck.Scanned for older posts.
func (s *TweetsService) CheckRetweet(ctx context.Context, tweetID, username string) (*InteractionCheck, error) {
	return s.interactionCheck(ctx, tweetID, username, "check-retweet", nil)
}

// CheckReply checks if a user replied to a tweet. opts may be nil.
func (s *TweetsService) CheckReply(ctx context.Context, tweetID, username string, opts ...*CheckOptions) (*InteractionCheck, error) {
	return s.interactionCheck(ctx, tweetID, username, "check-reply", opts)
}

// CheckQuote checks if a user quote-tweeted a tweet. opts may be nil.
func (s *TweetsService) CheckQuote(ctx context.Context, tweetID, username string, opts ...*CheckOptions) (*InteractionCheck, error) {
	return s.interactionCheck(ctx, tweetID, username, "check-quote", opts)
}

func (s *TweetsService) interactionCheck(ctx context.Context, tweetID, username, route string, opts []*CheckOptions) (*InteractionCheck, error) {
	if tweetID == "" {
		return nil, fmt.Errorf("xcrop: tweetId must not be empty")
	}
	if username == "" {
		return nil, fmt.Errorf("xcrop: username must not be empty")
	}
	query := map[string]string{"username": username}
	if len(opts) > 0 && opts[0] != nil && opts[0].MinTags > 0 {
		query["min_tags"] = strconv.Itoa(opts[0].MinTags)
	}
	var resp InteractionCheckResponse
	err := s.http.do(ctx, requestOptions{
		method: "GET",
		path:   "/tweets/" + tweetID + "/" + route,
		query:  query,
	}, &resp)
	if err != nil {
		return nil, err
	}
	d := &resp.Data
	d.Found = d.Retweeted || d.Replied || d.Quoted
	return d, nil
}
