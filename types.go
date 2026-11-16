package xcrop

import (
	"encoding/json"
	"time"
)

// Meta contains response metadata returned by the API.
type Meta struct {
	LatencyMs int    `json:"latency_ms"`
	Cached    bool   `json:"cached"`
	Total     int    `json:"total,omitempty"`
	Cursor    string `json:"cursor,omitempty"`
	HasNext   bool   `json:"has_next,omitempty"`

	// NextCursor and HasNextPage are the pagination keys the API sends today
	// (meta.next_cursor / meta.has_next_page). Cursor and HasNext are kept for
	// backward compatibility.
	NextCursor  string `json:"next_cursor,omitempty"`
	HasNextPage bool   `json:"has_next_page,omitempty"`

	// Sort is the sort actually applied (conversation endpoint).
	Sort string `json:"sort,omitempty"`
	// ThreadContext holds the tweets above a mid-thread tweet, oldest first
	// (conversation endpoint only; empty for a root tweet).
	ThreadContext []Tweet `json:"thread_context,omitempty"`
	// Note is a human-readable explanation the API attaches to some pages.
	Note string `json:"note,omitempty"`
	// Unavailable lists suspended/deactivated accounts among the not-found usernames of
	// Users.BatchGetWithMeta.
	Unavailable []UnavailableUser `json:"unavailable,omitempty"`
	// AsOf is when the trending list was taken (trending endpoint; may be empty).
	AsOf string `json:"as_of,omitempty"`
}

// UnavailableUser is a username the batch lookup could not return because the account is
// suspended or deactivated.
type UnavailableUser struct {
	Username string `json:"username"`
	Reason   string `json:"reason"`
}

// User represents an X/Twitter user profile.
type User struct {
	ID              string    `json:"id"`
	Username        string    `json:"username"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	Location        string    `json:"location"`
	URL             string    `json:"url"`
	ProfileImageURL string    `json:"profile_image_url"`
	BannerURL       string    `json:"banner_url"`
	Verified        bool      `json:"verified"`
	IsBlueVerified  bool      `json:"is_blue_verified"`
	Protected       bool      `json:"protected"`
	FollowersCount  int       `json:"followers_count"`
	FollowingCount  int       `json:"following_count"`
	TweetCount      int       `json:"tweet_count"`
	LikesCount      int       `json:"likes_count"`
	ListedCount     int       `json:"listed_count"`
	CreatedAt       time.Time `json:"created_at"`
	PinnedTweetID   string    `json:"pinned_tweet_id,omitempty"`

	// Fields as the API names them today. The older fields above are kept for
	// backward compatibility. Nullable: nil means X did not send it.
	Followers      *int     `json:"followers"`
	Following      *int     `json:"following"`
	TweetsCount    *int     `json:"tweets_count"`
	Listed         *int     `json:"listed"`
	VerifiedType   *string  `json:"verified_type"`
	ProfileImage   *string  `json:"profile_image"`
	Website        *string  `json:"website"`
	BannerImage    *string  `json:"banner_image"`
	MediaCount     *int     `json:"media_count"`
	CanDM          *bool    `json:"can_dm"`
	PinnedTweetIDs []string `json:"pinned_tweet_ids"`
	// Automated is X's "Automated by @owner" bot label; AutomatedBy is the owner handle.
	Automated   *bool        `json:"automated"`
	AutomatedBy *string      `json:"automated_by"`
	Affiliation *Affiliation `json:"affiliation"`
	// CommunityRole is "Admin", "Moderator" or "Member". Present on community
	// member/moderator rows only.
	CommunityRole *string `json:"community_role,omitempty"`
	// Unavailable is true on rows returned by include_unavailable=true for
	// suspended/deactivated accounts. Every other field of such a row is nil/zero
	// and the row is not billed.
	Unavailable       bool    `json:"unavailable,omitempty"`
	UnavailableReason *string `json:"unavailable_reason,omitempty"`
}

// Affiliation is the organisation badge shown on a profile.
type Affiliation struct {
	Label    *string `json:"label"`
	Username *string `json:"username"`
	BadgeURL *string `json:"badge_url"`
}

// Tweet represents an X/Twitter tweet.
type Tweet struct {
	ID               string     `json:"id"`
	Text             string     `json:"text"`
	AuthorID         string     `json:"author_id"`
	Author           *User      `json:"author,omitempty"`
	ConversationID   string     `json:"conversation_id"`
	InReplyToUserID  string     `json:"in_reply_to_user_id,omitempty"`
	InReplyToTweetID string     `json:"in_reply_to_tweet_id,omitempty"`
	ReferencedTweets []RefTweet `json:"referenced_tweets,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	Language         string     `json:"language"`
	Source           string     `json:"source"`
	LikeCount        int        `json:"like_count"`
	RetweetCount     int        `json:"retweet_count"`
	ReplyCount       int        `json:"reply_count"`
	QuoteCount       int        `json:"quote_count"`
	ViewCount        int        `json:"view_count"`
	BookmarkCount    int        `json:"bookmark_count"`
	IsRetweet        bool       `json:"is_retweet"`
	IsReply          bool       `json:"is_reply"`
	IsQuote          bool       `json:"is_quote"`
	Entities         *Entities  `json:"entities,omitempty"`
	Media            []Media    `json:"media,omitempty"`
	QuotedTweet      *Tweet     `json:"quoted_tweet,omitempty"`

	// Fields added in the API update of 16/11/2026. Nullable: nil means X did not send it.
	URL string `json:"url,omitempty"`
	// Lang is the post language code (the older Language field reads a different key).
	Lang *string `json:"lang"`
	// InReplyTo is set for replies only.
	InReplyTo *InReplyTo `json:"in_reply_to,omitempty"`
	// RetweetedTweet is the original post of a repost (one nesting level).
	RetweetedTweet *Tweet `json:"retweeted_tweet,omitempty"`
	// QuotedTweetID and RetweetedTweetID are set when the post quotes/reposts another.
	QuotedTweetID    *string `json:"quoted_tweet_id,omitempty"`
	RetweetedTweetID *string `json:"retweeted_tweet_id,omitempty"`
	// IsLongPost is true when Text carries a long post (over 280 chars) in full.
	IsLongPost bool `json:"is_long_post"`
	// PossiblySensitive and HasCommunityNotes are nil when X did not send them.
	PossiblySensitive *bool       `json:"possibly_sensitive"`
	HasCommunityNotes *bool       `json:"has_community_notes"`
	Edit              *TweetEdit  `json:"edit,omitempty"`
	Place             *TweetPlace `json:"place,omitempty"`
	Card              *TweetCard  `json:"card,omitempty"`
	// Metrics mirrors the API's nested metrics object.
	// On a repost, the top-level counts (Metrics and the *Count fields) are the ORIGINAL post's.
	Metrics *TweetMetrics `json:"metrics,omitempty"`

	// Fields added in the API update of 16/11/2026 (evening). Nullable: nil means X did not send it.
	// IsPinned: pinned on its author's profile. ConversationControlled / LimitedReply: reply restrictions.
	IsPinned               *bool `json:"is_pinned"`
	ConversationControlled *bool `json:"conversation_controlled"`
	LimitedReply           *bool `json:"limited_reply"`
	// DisplayTextRange is [start, end] of the visible text, or nil.
	DisplayTextRange []int `json:"display_text_range"`
	// Community is set when the post was made in a community.
	Community *TweetCommunity `json:"community"`
}

// TweetCommunity is the community a tweet was posted in.
type TweetCommunity struct {
	ID   *string `json:"id"`
	Name *string `json:"name"`
}

// InReplyTo describes the post a reply answers.
type InReplyTo struct {
	TweetID  *string `json:"tweet_id"`
	UserID   *string `json:"user_id"`
	Username *string `json:"username"`
}

// TweetMetrics is the nested engagement counters object of a tweet.
type TweetMetrics struct {
	Likes     int `json:"likes"`
	Retweets  int `json:"retweets"`
	Replies   int `json:"replies"`
	Quotes    int `json:"quotes"`
	Views     int `json:"views"`
	Bookmarks int `json:"bookmarks"`
}

// TweetEdit is the edit state of a tweet.
type TweetEdit struct {
	IsEdited      bool     `json:"is_edited"`
	EditTweetIDs  []string `json:"edit_tweet_ids"`
	EditableUntil *string  `json:"editable_until"`
}

// TweetPlace is the place attached to a tweet.
type TweetPlace struct {
	FullName    *string `json:"full_name"`
	Country     *string `json:"country"`
	CountryCode *string `json:"country_code"`
	ID          *string `json:"id"`
	Name        *string `json:"name"`
	PlaceType   *string `json:"place_type"`
	// BoundingBox is X's nested coordinate arrays, left undecoded.
	BoundingBox json.RawMessage `json:"bounding_box"`
}

// TweetCard is the link/poll card attached to a tweet.
type TweetCard struct {
	Name  *string `json:"name"`
	URL   *string `json:"url"`
	Title *string `json:"title"`
	// Poll lists the poll choices when the card is a poll, otherwise nil.
	Poll []PollChoice `json:"poll"`
}

// PollChoice is one choice of a poll card.
type PollChoice struct {
	Label string `json:"label"`
	Votes int    `json:"votes"`
}

// RefTweet represents a referenced tweet (replied_to, quoted, retweeted).
type RefTweet struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// Entities contains tweet entity annotations.
type Entities struct {
	URLs     []EntityURL     `json:"urls,omitempty"`
	Mentions []EntityMention `json:"mentions,omitempty"`
	Hashtags []EntityHashtag `json:"hashtags,omitempty"`
	// Symbols are cashtags (the text after the dollar sign).
	Symbols []string `json:"symbols,omitempty"`
}

// EntityURL represents a URL entity in a tweet.
type EntityURL struct {
	URL         string `json:"url"`
	ExpandedURL string `json:"expanded_url"`
	DisplayURL  string `json:"display_url"`
	Start       int    `json:"start"`
	End         int    `json:"end"`
}

// EntityMention represents a user mention entity.
type EntityMention struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	Username string `json:"username"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
}

// EntityHashtag represents a hashtag entity.
type EntityHashtag struct {
	Tag   string `json:"tag"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

// UnmarshalJSON accepts both the plain string form the API sends today ("bitcoin")
// and an object form ({"tag": "bitcoin", "start": 0, "end": 8}).
func (h *EntityHashtag) UnmarshalJSON(b []byte) error {
	var tag string
	if err := json.Unmarshal(b, &tag); err == nil {
		*h = EntityHashtag{Tag: tag}
		return nil
	}
	type plain EntityHashtag
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*h = EntityHashtag(p)
	return nil
}

// Media represents a media attachment on a tweet.
type Media struct {
	Type       string `json:"type"`
	URL        string `json:"url"`
	PreviewURL string `json:"preview_url"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	DurationMs int    `json:"duration_ms,omitempty"`
	AltText    string `json:"alt_text,omitempty"`
	// VideoURL is the playable video file for video/GIF media.
	VideoURL string `json:"video_url,omitempty"`

	// Fields added in the API update of 16/11/2026 (evening). Nullable.
	MediaKey    *string     `json:"media_key"`
	DisplayURL  *string     `json:"display_url"`
	ExpandedURL *string     `json:"expanded_url"`
	Video       *MediaVideo `json:"video"`
}

// MediaVideo describes a video or GIF attachment.
type MediaVideo struct {
	DurationMs *int `json:"duration_ms"`
	// AspectRatio is [width, height], or nil.
	AspectRatio []int          `json:"aspect_ratio"`
	Variants    []VideoVariant `json:"variants"`
}

// VideoVariant is one encoding of a video. Bitrate is nil for the m3u8 playlist.
type VideoVariant struct {
	Bitrate     *int    `json:"bitrate"`
	ContentType *string `json:"content_type"`
	URL         *string `json:"url"`
}

// TrendingTopic represents a trending topic.
type TrendingTopic struct {
	Name          string `json:"name"`
	URL           string `json:"url"`
	TweetCount    int    `json:"tweet_count"`
	DomainContext string `json:"domain_context,omitempty"`
	// Rank is X's own order, 1-based.
	Rank int `json:"rank,omitempty"`
	// Query is the search query for the topic.
	Query string `json:"query,omitempty"`
	// Volume is always nil: X no longer publishes trend post counts.
	Volume *int `json:"volume"`
}

// Relationship represents the follow relationship between two users, as returned by
// GET /users/check-follow.
type Relationship struct {
	Source              string `json:"source"`
	Target              string `json:"target"`
	SourceFollowsTarget bool   `json:"source_follows_target"`
	TargetFollowsSource bool   `json:"target_follows_source"`
}

// QualifiedAccountResult represents the result of a check-qualified-account eligibility
// check (minimum followers + minimum account age). Used for giveaway/airdrop gating.
type QualifiedAccountResult struct {
	Qualified      bool `json:"qualified"`
	Followers      int  `json:"followers"`
	AccountAgeDays int  `json:"accountAgeDays"`
}

// QualifiedNameResult represents the result of a check-qualified-name eligibility check
// (display name contains required text at a given position). Used for giveaway gating.
type QualifiedNameResult struct {
	Qualified bool   `json:"qualified"`
	Name      string `json:"name"`
}

// Community represents an X/Twitter Community.
type Community struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MemberCount int    `json:"member_count,omitempty"`

	// Fields below are nullable: nil means X did not send it.
	ModeratorCount *int            `json:"moderator_count"`
	CreatedAt      *string         `json:"created_at"`
	JoinPolicy     *string         `json:"join_policy"`
	InvitesPolicy  *string         `json:"invites_policy"`
	IsNSFW         *bool           `json:"is_nsfw"`
	Question       *string         `json:"question"`
	Topic          *CommunityTopic `json:"topic"`
	SearchTags     []string        `json:"search_tags"`
	BannerImage    *string         `json:"banner_image"`
	Rules          []CommunityRule `json:"rules"`
	Creator        *User           `json:"creator"`
	Admin          *User           `json:"admin"`
	// MembersPreview is a sample of member profiles. Before 1.3.0 this was typed
	// []json.RawMessage (the route only went live on 16/11/2026 and sends user objects).
	MembersPreview []User  `json:"members_preview"`
	URL            *string `json:"url"`
}

// CommunityTopic is the topic a community is filed under.
type CommunityTopic struct {
	ID   *string `json:"id"`
	Name *string `json:"name"`
}

// CommunityRule is one rule of a community.
type CommunityRule struct {
	ID          *string `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
}

// AccountCredits is the credit balance returned by GET /account/credits (free call).
// TotalRemaining is the plan allowance left plus the separate top-up balance.
type AccountCredits struct {
	Plan               string `json:"plan"`
	PlanCredits        int    `json:"plan_credits"`
	PlanUsed           int    `json:"plan_used"`
	PlanRemaining      int    `json:"plan_remaining"`
	TopupRemaining     int    `json:"topup_remaining"`
	TotalRemaining     int    `json:"total_remaining"`
	PeriodStart        string `json:"period_start"`
	PeriodEnd          string `json:"period_end"`
	RateLimitPerMinute int    `json:"rate_limit_per_minute"`
}

// AccountStatus represents the connected X account status.
type AccountStatus struct {
	Connected bool   `json:"connected"`
	Username  string `json:"username,omitempty"`
	UserID    string `json:"user_id,omitempty"`
}

// InteractionCheck represents the result of an interaction check.
type InteractionCheck struct {
	Found    bool   `json:"found"`
	TweetID  string `json:"tweet_id,omitempty"`
	Username string `json:"username"`
}

// List represents an X/Twitter list.
type List struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	MemberCount   int    `json:"member_count"`
	FollowerCount int    `json:"follower_count"`
	Private       bool   `json:"private"`
	Owner         *User  `json:"owner,omitempty"`
}

// WriteResult represents the result of a write operation.
type WriteResult struct {
	Success bool   `json:"success"`
	TweetID string `json:"tweet_id,omitempty"`
	Message string `json:"message,omitempty"`
	// ID, Text and URL are what tweets/create answers with.
	ID   string `json:"id,omitempty"`
	Text string `json:"text,omitempty"`
	URL  string `json:"url,omitempty"`
}

// PaginationParams specifies pagination options for list endpoints.
//
// Sort, Since, Until and IncludeUnavailable are optional and only honored by the
// endpoints that support them (the API rejects or ignores them elsewhere):
//   - Sort: tweet conversation ("latest" default, "relevance", "likes"; "popular"
//     and "engagement" mean relevance); user tweets, user mentions, quotes and
//     list tweets ("latest" or "popular"); followers ("default", "followers", "name").
//   - Since / Until (unix seconds or ISO date): user mentions, tweet quotes,
//     tweet conversation, list tweets.
//   - IncludeUnavailable: followers, following, verified-followers. Also returns
//     suspended/deactivated accounts as rows with User.Unavailable set (not billed).
//
// Member and moderator pages may return more rows than Count: X serves whole pages, so
// treat Count as a minimum there. User replies return exactly Count rows; their next
// cursor may be an opaque string starting "xo1." that you pass back unchanged.
type PaginationParams struct {
	Count  int
	Cursor string

	Sort               string
	Since              string
	Until              string
	IncludeUnavailable bool
	// IncludeReplies is honored by tweet quotes and list tweets only. nil keeps the API
	// default (true); a pointer to false leaves replies out.
	IncludeReplies *bool
}

// SearchParams specifies parameters for tweet search.
type SearchParams struct {
	Query           string `json:"query"`
	Count           int    `json:"count,omitempty"`
	Sort            string `json:"sort,omitempty"`
	Cursor          string `json:"cursor,omitempty"`
	Lang            string `json:"lang,omitempty"`
	MinLikes        int    `json:"min_likes,omitempty"`
	MinRetweets     int    `json:"min_retweets,omitempty"`
	ExcludeReplies  bool   `json:"exclude_replies,omitempty"`
	ExcludeRetweets bool   `json:"exclude_retweets,omitempty"`
	Since           string `json:"since,omitempty"`
	Until           string `json:"until,omitempty"`
}

// UserSearchParams specifies parameters for user search.
type UserSearchParams struct {
	Query string `json:"query"`
	Count int    `json:"count,omitempty"`
}

// ConnectParams specifies parameters for connecting an X account.
type ConnectParams struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	TOTPSecret string `json:"totp_secret,omitempty"`
}

// String returns a string representation of ConnectParams with sensitive fields redacted. (#9)
func (p ConnectParams) String() string {
	totp := ""
	if p.TOTPSecret != "" {
		totp = ", TOTPSecret: [REDACTED]"
	}
	return "ConnectParams{Username: " + p.Username + ", Password: [REDACTED]" + totp + "}"
}

// GoString returns a Go-syntax representation with sensitive fields redacted. (#9)
func (p ConnectParams) GoString() string {
	totp := ""
	if p.TOTPSecret != "" {
		totp = ", TOTPSecret: \"[REDACTED]\""
	}
	return "xcrop.ConnectParams{Username: \"" + p.Username + "\", Password: \"[REDACTED]\"" + totp + "}"
}
