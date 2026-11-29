# xcrop-go

Go client library for the [XCROP API](https://xcrop.io), the X/Twitter data intelligence platform.

[![Go Reference](https://pkg.go.dev/badge/github.com/xcrop-io/xcrop-go.svg)](https://pkg.go.dev/github.com/xcrop-io/xcrop-go)

## Installation

```bash
go get github.com/xcrop-io/xcrop-go
```

Requires Go 1.21+. Zero external dependencies: it uses only the standard library.

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/xcrop-io/xcrop-go"
)

func main() {
    client := xcrop.NewClient("xc_live_your_api_key")
    ctx := context.Background()

    // Get a user profile
    user, err := client.Users.Get(ctx, "elonmusk")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("%s has %d followers\n", user.Name, user.FollowersCount)
}
```

## Features

- **58 API endpoints**: users, tweets, search, lists, communities, trending, account monitoring, write operations, interaction checks, eligibility checks
- **Auto-retry**: exponential backoff on 429 (rate limit) and 5xx (server error), max 3 retries
- **Pagination iterator**: iterate through pages automatically with `Next()`/`Item()` pattern
- **Context support**: all methods accept `context.Context` for cancellation and timeouts
- **Configurable**: custom HTTP client, base URL, timeout, max retries
- **Typed errors**: `*xcrop.APIError` with status code, message, and error code
- **Zero dependencies**: only Go standard library

Rate limits are per API key, by plan: **60 req/min (Starter)**, **600 req/min (Basic)**, **1,200 req/min (Pro)**, **600 req/min (PAYG)**. All 58 endpoints, including Write API and interaction/eligibility checks, are available on every plan, including the free Starter tier; plans differ only by monthly credits, rate limit, and credit price.

## Usage

### Client Options

```go
// Default client
client := xcrop.NewClient("xc_live_...")

// With options
client := xcrop.NewClient("xc_live_...",
    xcrop.WithTimeout(10 * time.Second),
    xcrop.WithMaxRetries(5),
    xcrop.WithBaseURL("https://custom.api.com/v2"),
    xcrop.WithHTTPClient(&http.Client{Transport: customTransport}),
)
```

### Users

```go
// Get user profile
user, err := client.Users.Get(ctx, "elonmusk")

// Get user tweets (single page)
tweets, meta, err := client.Users.GetTweets(ctx, "elonmusk", &xcrop.PaginationParams{
    Count: 50,
})

// Get followers
followers, meta, err := client.Users.GetFollowers(ctx, "elonmusk", &xcrop.PaginationParams{
    Count: 100,
})

// Batch lookup (max 100 usernames)
users, err := client.Users.BatchGet(ctx, []string{"elonmusk", "jack", "vaborCFA"})

// Check follow relationship between two users
rel, err := client.Users.CheckFollow(ctx, "elonmusk", "jack")
fmt.Println(rel.SourceFollowsTarget) // true/false

// Other user endpoints
mentions, meta, err := client.Users.GetMentions(ctx, "elonmusk", params)
replies, meta, err := client.Users.GetReplies(ctx, "elonmusk", params)
media, meta, err := client.Users.GetMedia(ctx, "elonmusk", params)
verified, meta, err := client.Users.GetVerifiedFollowers(ctx, "elonmusk", params)
following, meta, err := client.Users.GetFollowing(ctx, "elonmusk", params)
ids, meta, err := client.Users.GetFollowerIDs(ctx, "elonmusk", &xcrop.PaginationParams{Count: 5000})
followingIDs, meta, err := client.Users.GetFollowingIDs(ctx, "elonmusk", &xcrop.PaginationParams{Count: 5000})

// Numeric ids work wherever a username does (an id survives a rename)
user, err := client.Users.Get(ctx, xcrop.UserID("44196397")) // "id:44196397"
byID, err := client.Users.BatchGetByIDs(ctx, []string{"44196397", "783214"}) // ids as strings, max 100

// Also return suspended/deactivated accounts as rows with Unavailable set (not billed)
followers, meta, err := client.Users.GetFollowers(ctx, "nasa", &xcrop.PaginationParams{
    Count: 100, IncludeUnavailable: true,
})
for _, f := range followers {
    if f.Unavailable {
        if f.UnavailableReason != nil {
            fmt.Println(f.ID, *f.UnavailableReason)
        }
    }
}

// Time window on mentions (unix seconds or ISO date)
mentions, meta, err = client.Users.GetMentions(ctx, "elonmusk", &xcrop.PaginationParams{
    Since: "2026-11-01", Until: "2026-11-15",
})

// Eligibility checks for giveaway/airdrop gating
qa, err := client.Users.CheckQualifiedAccount(ctx, "elonmusk", 100, 30) // min 100 followers, 30 days old
qn, err := client.Users.CheckQualifiedName(ctx, "elonmusk", "Musk", "anywhere")
```

### Tweets

```go
// Get a single tweet
tweet, err := client.Tweets.Get(ctx, "1234567890")

// Get conversation thread
replies, meta, err := client.Tweets.GetConversation(ctx, "1234567890", &xcrop.PaginationParams{
    Count: 50,
})

// Conversation sort: "latest" (default) | "relevance" | "likes"; optional since/until window.
// meta.ThreadContext holds the tweets above a mid-thread tweet (oldest first).
replies, meta, err = client.Tweets.GetConversation(ctx, "1234567890", &xcrop.PaginationParams{
    Sort: "likes", Since: "2026-11-01",
})
fmt.Println(meta.Sort, len(meta.ThreadContext))

// Get quote tweets (also accepts Since / Until)
quotes, meta, err := client.Tweets.GetQuotes(ctx, "1234567890", params)

// Who reposted a tweet (1 credit per user)
retweeters, meta, err := client.Tweets.GetRetweeters(ctx, "1234567890", &xcrop.PaginationParams{Count: 100})

// New tweet fields: URL, Lang, InReplyTo, QuotedTweet, RetweetedTweet, IsLongPost
// (Text is the full long post), Entities.Symbols, PossiblySensitive, Edit,
// HasCommunityNotes, Place, Card, Metrics.Quotes
fmt.Println(tweet.URL, tweet.IsLongPost)
if tweet.Metrics != nil {
    fmt.Println(tweet.Metrics.Quotes)
}

// Batch lookup (max 100 IDs)
tweets, err := client.Tweets.BatchGet(ctx, []string{"123", "456", "789"})
```

### Search

```go
// Search tweets
tweets, meta, err := client.Search.Tweets(ctx, &xcrop.SearchParams{
    Query:           "bitcoin",
    Count:           50,
    Sort:            "popular",  // "latest" or "popular"
    Lang:            "en",
    MinLikes:        100,
    MinRetweets:     10,
    ExcludeReplies:  true,
    ExcludeRetweets: true,
    Since:           "2024-01-01",
    Until:           "2024-12-31",
})

// Search users
users, meta, err := client.Search.Users(ctx, &xcrop.UserSearchParams{
    Query: "crypto",
    Count: 20,
})

// Paginate through search results
iter := client.Search.TweetsPaginate(ctx, &xcrop.SearchParams{
    Query: "ethereum",
    Count: 100,
})
for iter.Next() {
    fmt.Println(iter.Item().Text)
}
```

### Pagination

All list endpoints have both single-page (`Get*`) and iterator (`List*`) variants.

```go
// Iterator pattern: automatically fetches next pages
iter := client.Users.ListTweets(ctx, "elonmusk", &xcrop.PaginationParams{Count: 100})
for iter.Next() {
    tweet := iter.Item()
    fmt.Println(tweet.Text)
}
if err := iter.Err(); err != nil {
    log.Fatal(err)
}

// Collect all items at once (caution with large datasets)
allTweets, err := client.Users.ListTweets(ctx, "elonmusk", &xcrop.PaginationParams{
    Count: 100,
}).Collect()

// Manual pagination with cursors
tweets, meta, err := client.Users.GetTweets(ctx, "elonmusk", &xcrop.PaginationParams{
    Count: 50,
})
// Next page:
if meta.HasNext {
    nextPage, meta, err := client.Users.GetTweets(ctx, "elonmusk", &xcrop.PaginationParams{
        Count:  50,
        Cursor: meta.Cursor,
    })
}
```

### Lists

```go
tweets, meta, err := client.Lists.GetTweets(ctx, "1234567890", params)
members, meta, err := client.Lists.GetMembers(ctx, "1234567890", params)
subscribers, meta, err := client.Lists.GetSubscribers(ctx, "1234567890", params)
```

### Communities

Community endpoints are live. X serves whole pages, so members and moderators may return more rows than `Count` (treat it as a minimum). `Community.MembersPreview` is a `[]User`.

```go
community, err := client.Communities.Get(ctx, "1708766018985501165")

tweets, meta, err := client.Communities.GetTweets(ctx, "1708766018985501165", &xcrop.CommunityListParams{
    Count: 20,
    Sort:  "latest", // tweets: "latest" only
})

members, meta, err := client.Communities.GetMembers(ctx, "1708766018985501165", &xcrop.CommunityListParams{
    Count: 20,
    Sort:  "default", // members and moderators: "default" | "name"
})

// Moderators (X's members list never includes them); rows carry CommunityRole
mods, meta, err := client.Communities.GetModerators(ctx, "1708766018985501165", &xcrop.CommunityListParams{
    Count: 20,
    Sort:  "name",
})
if len(mods) > 0 && mods[0].CommunityRole != nil {
    fmt.Println(*mods[0].CommunityRole) // "Admin" | "Moderator"
}
```

### Trending & Account Monitoring

```go
// Trending topics
topics, err := client.Trending.Get(ctx)
for _, t := range topics {
    fmt.Printf("#%d %s\n", t.Rank, t.Name) // Rank is X's order, 1-based; Volume is always nil
}

// Account monitoring: track key accounts via tweets/mentions/replies polling
// or the real-time stream (see below), and gate campaigns with the eligibility
// checks under client.Users (CheckQualifiedAccount / CheckQualifiedName).
```

### Write Operations

Requires a connected X account via `Account.Connect()`.

```go
// Connect your X account
_, err := client.Account.Connect(ctx, &xcrop.ConnectParams{
    Username:   "your_username",
    Password:   "your_password",
    TOTPSecret: "OPTIONAL_2FA_SECRET",
})

// Check connection status
status, err := client.Account.Status(ctx)
fmt.Println(status.Connected, status.Username)

// Create a tweet
result, err := client.Tweets.Create(ctx, "Hello from XCROP Go SDK!")
fmt.Println(result.TweetID)

// Reply, quote, delete
client.Tweets.Reply(ctx, "1234567890", "Great point!")
client.Tweets.Quote(ctx, "1234567890", "This is interesting")
client.Tweets.Delete(ctx, result.TweetID)

// Like, retweet
client.Tweets.Like(ctx, "1234567890")
client.Tweets.Unlike(ctx, "1234567890")
client.Tweets.Retweet(ctx, "1234567890")
client.Tweets.Unretweet(ctx, "1234567890")

// Follow, unfollow
client.Users.Follow(ctx, "elonmusk")
client.Users.Unfollow(ctx, "elonmusk")

// Credit balance (free call): plan allowance + top-up
credits, err := client.Account.Credits(ctx)
fmt.Println(credits.TotalRemaining, credits.PlanRemaining, credits.TopupRemaining)

// Disconnect when done
client.Account.Disconnect(ctx)
```

### Write API

Every call below needs a connected X account (`Account.Connect`), a key with write permission and a paid plan. Each costs 100 credits flat. Toggle results carry `Already` (true when X said the state was already that).

```go
// Bookmark / pin (pin works on your own posts only; another account's post is 400 X_REFUSED)
b, err := client.Tweets.Bookmark(ctx, "1234567890")   // b.Bookmarked, b.Already
client.Tweets.Unbookmark(ctx, "1234567890")
client.Tweets.Pin(ctx, "1234567890")
client.Tweets.Unpin(ctx, "1234567890")

// Mute / block by handle or "id:<digits>"
client.Users.Mute(ctx, "someone")
client.Users.Unmute(ctx, "someone")
client.Users.Block(ctx, "id:44196397")
client.Users.Unblock(ctx, "someone")

// Edit the profile: only non-nil fields change (name 50, description 160, location 30, url 100 chars)
name, bio := "New name", "New bio"
res, err := client.Account.UpdateProfile(ctx, &xcrop.UpdateProfileParams{Name: &name, Description: &bio})
fmt.Println(res.Updated)

// Direct message
dm, err := client.DM.Send(ctx, &xcrop.SendDMParams{Username: "someone", Text: "hello"})
if xcrop.HasCode(err, xcrop.ErrCodeDMNotAllowed) { /* recipient's DM settings refuse this account */ }

// Upload media, then tweet with it, optionally into a community.
// CommunityID is a STRING of digits; community posts are limited to 280 characters.
up, err := client.Media.Upload(ctx, &xcrop.UploadMediaParams{Base64: b64, MimeType: "image/png"}) // max 5 MB decoded
post, err := client.Tweets.CreateWithParams(ctx, &xcrop.CreateTweetParams{
    Text:        "Hello",
    MediaIDs:    []string{up.MediaID},
    CommunityID: "1493446837214187523",
})

// Leave replies out of quotes and list tweets (IncludeReplies nil = API default, true)
no := false
quotes, meta, err := client.Tweets.GetQuotes(ctx, "1234567890", &xcrop.PaginationParams{IncludeReplies: &no})
```

Write errors expose `APIError.Code` (`ErrCodeXRefused`, `ErrCodeNotFound`, `ErrCodeUserSuspended`, `ErrCodeDMNotAllowed`, `ErrCodeNoXAccount`, `ErrCodeBadCommunityID`, `ErrCodePermissionDenied`, `ErrCodePlanUpgradeRequired`, `ErrCodeSessionExpired`) and `APIError.XReason` (X's own wording on NOT_FOUND and X_REFUSED).

### Interaction & Eligibility Checks

Check if a user performed specific interactions on a tweet, or whether an account meets campaign eligibility criteria. Does not require a connected account: it uses pool accounts.

```go
// Check if user retweeted
check, err := client.Tweets.CheckRetweet(ctx, "1234567890", "elonmusk")
fmt.Println(check.Found)   // true or false (always false before 1.3.1)
fmt.Println(check.Scanned) // how far the check looked

// Check reply, quote; MinTags also requires that many @mentions
reply, _ := client.Tweets.CheckReply(ctx, "1234567890", "elonmusk", &xcrop.CheckOptions{MinTags: 2})
fmt.Println(reply.Verified) // Found AND MinTags met: gate on this
client.Tweets.CheckQuote(ctx, "1234567890", "elonmusk")

// Check follow relationship between two users
client.Users.CheckFollow(ctx, "elonmusk", "jack")

// Eligibility gating (giveaway/airdrop/campaign verification)
client.Users.CheckQualifiedAccount(ctx, "elonmusk", 100, 30) // min followers, min account age (days)
client.Users.CheckQualifiedName(ctx, "elonmusk", "Musk", "anywhere")
```

### Error Handling

```go
user, err := client.Users.Get(ctx, "nonexistent_user")
if err != nil {
    if xcrop.IsNotFound(err) {
        fmt.Println("User not found")
    } else if xcrop.IsUserSuspended(err) {
        fmt.Println("Account is suspended") // code USER_SUSPENDED
    } else if xcrop.IsRateLimited(err) {
        fmt.Println("Rate limited (retries exhausted)")
    } else if xcrop.IsUnauthorized(err) {
        fmt.Println("Invalid API key")
    } else if apiErr, ok := err.(*xcrop.APIError); ok {
        fmt.Printf("API error: %s (code=%s, reason=%s, status=%d)\n",
            apiErr.Message, apiErr.Code, apiErr.Reason, apiErr.StatusCode)
    } else {
        fmt.Printf("Network/other error: %v\n", err)
    }
}
```

Error codes are exported as constants: `ErrCodeNotFound`, `ErrCodeUserSuspended`, `ErrCodeUserUnavailable` (404s, with `Reason` such as `suspended` or `deactivated`), `ErrCodeBadCommunityID`, `ErrCodeBadTimeWindow`, `ErrCodeBadUserID`, `ErrCodeBadSort` (400s) and `ErrCodeInternalError` (500). Use `xcrop.HasCode(err, code)`, `IsUserSuspended(err)` or `IsUserUnavailable(err)` to test them.

### Context & Cancellation

```go
// With timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

user, err := client.Users.Get(ctx, "elonmusk")

// With cancellation
ctx, cancel := context.WithCancel(context.Background())
go func() {
    time.Sleep(2 * time.Second)
    cancel() // Cancel all in-flight requests
}()

iter := client.Users.ListFollowers(ctx, "elonmusk", &xcrop.PaginationParams{Count: 200})
for iter.Next() {
    // Will stop when context is cancelled
}
```

## API Reference

Full API documentation: [https://xcrop.io/docs](https://xcrop.io/docs)

### Services

| Service | Description |
|---------|-------------|
| `client.Users` | User profiles, tweets, followers, follower IDs, following, following IDs, mentions, replies, media, verified-followers, batch (usernames or ids), check-follow, follow/unfollow, mute/unmute, block/unblock, eligibility checks (qualified-account, qualified-name) |
| `client.Tweets` | Single tweet, conversation, quotes, retweeters, batch, create/reply/quote/delete, like/unlike, retweet/unretweet, bookmark/unbookmark, pin/unpin, interaction checks (retweet/reply/quote) |
| `client.Search` | Tweet search, user search |
| `client.Lists` | List tweets, members, subscribers |
| `client.Communities` | Community details, tweets, members, moderators |
| `client.Trending` | Trending topics |
| `client.Account` | Connect/disconnect X account, check status, credit balance, profile update, for account monitoring and Write API |
| `client.DM` | Send a direct message |
| `client.Media` | Upload an image, GIF or short video for a tweet |
| `client.Stream` | SSE real-time stream |

### Rate Limits & Pricing

| Plan | Rate limit | Notes |
|------|------------|-------|
| Starter (free) | 60 req/min | Every endpoint available, limited monthly credits |
| Basic | 600 req/min | |
| Pro | 1,200 req/min | |
| Pay-as-you-go | 600 req/min | |

Every plan can call every endpoint, Write API and interaction/eligibility checks included. Plans differ only by monthly credits, rate limit, and credit price. See [https://xcrop.io/pricing](https://xcrop.io/pricing) for current credit rates.

Billing accepts crypto (USDT/USDC on BEP-20, SOL, POL). Card payments via Stripe are coming soon.

### Real-time Stream (SSE)

```go
// Connect to real-time stream
resp, err := client.Stream.Connect(ctx, &xcrop.StreamParams{
    Keywords:  []string{"bitcoin", "ethereum"},
    Usernames: []string{"elonmusk"},
})
if err != nil {
    log.Fatal(err)
}
defer resp.Body.Close()

scanner := bufio.NewScanner(resp.Body)
for scanner.Scan() {
    line := scanner.Text()
    if strings.HasPrefix(line, "data: ") {
        fmt.Println(line[6:])
    }
}
```

## Changes in 1.3.1

- Fixed: `InteractionCheck.Found` was always false (it decoded a `found` key the API never sends); it now carries `retweeted` / `replied` / `quoted`. New fields `Verified`, `Retweeted`, `Replied`, `Quoted`, `Source`, `Scanned`, `Tags*`, `ReplyTweet`, `QuoteTweet`
- New: optional `&CheckOptions{MinTags}` on `CheckReply` / `CheckQuote`
- Docs: rate limits per plan corrected (Basic 600, Pro 1,200, Pay-as-you-go 600 req/min); examples repo linked

## Changes in 1.3.0

- New Write API (11 endpoints, 47 to 58 in total): `Tweets.Bookmark/Unbookmark/Pin/Unpin`, `Users.Mute/Unmute/Block/Unblock`, `Account.UpdateProfile`, `DM.Send`, `Media.Upload`
- New: `Tweets.CreateWithParams` with `CreateTweetParams{Text, MediaIDs, CommunityID}`; `PaginationParams.IncludeReplies` (`*bool`, quotes and list tweets); `Users.BatchGetWithMeta` (`Meta.Unavailable`); `Trending.GetWithMeta` (`Meta.AsOf`)
- New response fields (nullable, pointers): `Tweet.IsPinned/ConversationControlled/LimitedReply/DisplayTextRange/Community`, `Media.MediaKey/DisplayURL/ExpandedURL/Video`, `TweetPlace.ID/Name/PlaceType/BoundingBox`, `CommunityRule.ID`; tweet `Author` now fills the fuller profile fields the API sends
- New error codes: `ErrCodeXRefused`, `ErrCodeDMNotAllowed`, `ErrCodeNoXAccount`, `ErrCodePermissionDenied`, `ErrCodePlanUpgradeRequired`, `ErrCodeSessionExpired`; `APIError.XReason`
- Fixed: `Community.MembersPreview` is now `[]User` (was `[]json.RawMessage`; the route only went live on 16/11/2026 and sends user objects)
- Docs: user replies return exactly `Count` rows and may give an opaque `xo1.` cursor (pass it back unchanged); followers and following come newest first; on a repost the top-level counts are the original post's

## Changes in 1.2.0

- New: `Tweets.ListRetweeters`, `Users.ListFollowingIDs`, `Users.BatchGetByIDs`, `Communities.ListModerators`, `Account.Credits`, `xcrop.UserID`
- New params on `PaginationParams`: `Since`, `Until`, `Sort`, `IncludeUnavailable`
- New error helpers: `IsUserSuspended`, `IsUserUnavailable`, `HasCode`, and the `ErrCode*` constants
- Fixed: `Users.Get` and `Tweets.Get` failed to decode because `created_at` arrives in X's format (`Wed Dec 19 20:20:32 +0000 2007`); `CreatedAt` stays a `time.Time` and now accepts both that format and RFC 3339 (a missing or unrecognised value leaves it zero; check `CreatedAt.IsZero()`)
- Fixed: iterators stopped after the first page (they now read `meta.next_cursor` / `meta.has_next_page`)
- Fixed: tweets with hashtags failed to decode (the API sends hashtags as plain strings)

## Examples

Runnable scripts (followers to CSV, giveaway check, keyword monitor, reposters) in JavaScript and Python: [xcrop-io/xcrop-examples](https://github.com/xcrop-io/xcrop-examples)

## License

MIT
