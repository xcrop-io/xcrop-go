package xcrop

import (
	"context"
	"fmt"
)

// Write API additions of 1.3.0 (bookmark, pin, mute, block, profile, DM, media upload).
// Every call needs a connected X account (Account.Connect), write permission and a paid plan,
// and costs 100 credits flat.

// TweetBookmarkResult is the data of Bookmark / Unbookmark. Already is true when X said the
// tweet was already in the requested state.
type TweetBookmarkResult struct {
	TweetID    string `json:"tweet_id"`
	Bookmarked bool   `json:"bookmarked"`
	Already    bool   `json:"already"`
}

// TweetPinResult is the data of Pin / Unpin.
type TweetPinResult struct {
	TweetID string `json:"tweet_id"`
	Pinned  bool   `json:"pinned"`
	Already bool   `json:"already"`
}

// UserMuteResult is the data of Mute / Unmute. Username is nil when the call used "id:<digits>".
type UserMuteResult struct {
	UserID   string  `json:"user_id"`
	Username *string `json:"username"`
	Muted    bool    `json:"muted"`
	Already  bool    `json:"already"`
}

// UserBlockResult is the data of Block / Unblock. Username is nil when the call used "id:<digits>".
type UserBlockResult struct {
	UserID   string  `json:"user_id"`
	Username *string `json:"username"`
	Blocked  bool    `json:"blocked"`
	Already  bool    `json:"already"`
}

// UpdateProfileParams are the profile fields to change. Only non-nil fields are sent; at least
// one is required. Limits: Name 50, Description 160, Location 30, URL 100 characters.
type UpdateProfileParams struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Location    *string `json:"location,omitempty"`
	URL         *string `json:"url,omitempty"`
}

// UpdateProfileResult lists the fields that were updated.
type UpdateProfileResult struct {
	Updated []string `json:"updated"`
}

// SendDMParams specifies a direct message. Set Username (handle, or "id:<digits>") or UserID.
type SendDMParams struct {
	Username string `json:"username,omitempty"`
	UserID   string `json:"user_id,omitempty"`
	// Text is the message, up to 10000 characters.
	Text string `json:"text"`
}

// SendDMResult is the data of DM.Send.
type SendDMResult struct {
	RecipientID    string  `json:"recipient_id"`
	Username       *string `json:"username"`
	MessageID      *string `json:"message_id"`
	ConversationID *string `json:"conversation_id"`
}

// UploadMediaParams specifies a media upload. Base64 is the file content (a
// "data:...;base64," prefix is accepted); MimeType is one of image/jpeg, image/png, image/webp,
// image/gif, video/mp4 (default image/jpeg). Max 5 MB decoded.
type UploadMediaParams struct {
	Base64   string `json:"base64"`
	MimeType string `json:"mime_type,omitempty"`
}

// UploadMediaResult is the data of Media.Upload; pass MediaID in CreateTweetParams.MediaIDs.
type UploadMediaResult struct {
	MediaID string `json:"media_id"`
}

// CreateTweetParams specifies a new tweet for TweetsService.CreateWithParams.
type CreateTweetParams struct {
	Text string `json:"text"`
	// MediaIDs come from Media.Upload.
	MediaIDs []string `json:"media_ids,omitempty"`
	// CommunityID posts into a community the connected account is a member of. It is a string
	// of digits (ids exceed 2^53). Community posts are limited to 280 characters.
	CommunityID string `json:"community_id,omitempty"`
}

type writeEnvelope[T any] struct {
	Data T    `json:"data"`
	Meta Meta `json:"meta"`
}

func doWrite[T any](ctx context.Context, h *httpClient, method, path string, body interface{}) (*T, error) {
	var resp writeEnvelope[T]
	if err := h.do(ctx, requestOptions{method: method, path: path, body: body}, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func requireID(name, v string) error {
	if v == "" {
		return fmt.Errorf("xcrop: %s must not be empty", name)
	}
	return nil
}

// CreateWithParams creates a tweet with optional media and community. Create(ctx, text) is
// the plain form. Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *TweetsService) CreateWithParams(ctx context.Context, params *CreateTweetParams) (*WriteResult, error) {
	if params == nil || params.Text == "" {
		return nil, fmt.Errorf("xcrop: tweet text must not be empty")
	}
	return doWrite[WriteResult](ctx, s.http, "POST", "/tweets/create", params)
}

// Bookmark bookmarks a tweet. Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *TweetsService) Bookmark(ctx context.Context, tweetID string) (*TweetBookmarkResult, error) {
	if err := requireID("tweetId", tweetID); err != nil {
		return nil, err
	}
	return doWrite[TweetBookmarkResult](ctx, s.http, "POST", "/tweets/"+tweetID+"/bookmark", nil)
}

// Unbookmark removes a bookmark. Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *TweetsService) Unbookmark(ctx context.Context, tweetID string) (*TweetBookmarkResult, error) {
	if err := requireID("tweetId", tweetID); err != nil {
		return nil, err
	}
	return doWrite[TweetBookmarkResult](ctx, s.http, "DELETE", "/tweets/"+tweetID+"/bookmark", nil)
}

// Pin pins one of your own tweets to your profile (another account's tweet answers 400
// X_REFUSED). Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *TweetsService) Pin(ctx context.Context, tweetID string) (*TweetPinResult, error) {
	if err := requireID("tweetId", tweetID); err != nil {
		return nil, err
	}
	return doWrite[TweetPinResult](ctx, s.http, "POST", "/tweets/"+tweetID+"/pin", nil)
}

// Unpin unpins a tweet from your profile. Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *TweetsService) Unpin(ctx context.Context, tweetID string) (*TweetPinResult, error) {
	if err := requireID("tweetId", tweetID); err != nil {
		return nil, err
	}
	return doWrite[TweetPinResult](ctx, s.http, "DELETE", "/tweets/"+tweetID+"/pin", nil)
}

// Mute mutes a user (username, or "id:<digits>"). Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *UsersService) Mute(ctx context.Context, username string) (*UserMuteResult, error) {
	if err := requireID("username", username); err != nil {
		return nil, err
	}
	return doWrite[UserMuteResult](ctx, s.http, "POST", "/users/"+username+"/mute", nil)
}

// Unmute unmutes a user. Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *UsersService) Unmute(ctx context.Context, username string) (*UserMuteResult, error) {
	if err := requireID("username", username); err != nil {
		return nil, err
	}
	return doWrite[UserMuteResult](ctx, s.http, "DELETE", "/users/"+username+"/mute", nil)
}

// Block blocks a user (username, or "id:<digits>"). Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *UsersService) Block(ctx context.Context, username string) (*UserBlockResult, error) {
	if err := requireID("username", username); err != nil {
		return nil, err
	}
	return doWrite[UserBlockResult](ctx, s.http, "POST", "/users/"+username+"/block", nil)
}

// Unblock unblocks a user. Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *UsersService) Unblock(ctx context.Context, username string) (*UserBlockResult, error) {
	if err := requireID("username", username); err != nil {
		return nil, err
	}
	return doWrite[UserBlockResult](ctx, s.http, "DELETE", "/users/"+username+"/block", nil)
}

// UpdateProfile edits the connected account's name, description, location or URL. Only the
// non-nil fields of params change. Requires a connected X account.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *AccountService) UpdateProfile(ctx context.Context, params *UpdateProfileParams) (*UpdateProfileResult, error) {
	if params == nil || (params.Name == nil && params.Description == nil && params.Location == nil && params.URL == nil) {
		return nil, fmt.Errorf("xcrop: UpdateProfileParams needs at least one of Name, Description, Location, URL")
	}
	return doWrite[UpdateProfileResult](ctx, s.http, "POST", "/account/profile", params)
}

// DMService handles direct messages.
type DMService struct {
	http *httpClient
}

func newDMService(h *httpClient) *DMService {
	return &DMService{http: h}
}

// Send sends a 1:1 direct message from the connected X account. A recipient whose DM settings
// refuse the account answers 403 with code DM_NOT_ALLOWED (ErrCodeDMNotAllowed).
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *DMService) Send(ctx context.Context, params *SendDMParams) (*SendDMResult, error) {
	if params == nil {
		return nil, fmt.Errorf("xcrop: SendDMParams must not be nil")
	}
	if params.Username == "" && params.UserID == "" {
		return nil, fmt.Errorf("xcrop: SendDMParams needs Username or UserID")
	}
	if params.Text == "" {
		return nil, fmt.Errorf("xcrop: DM text must not be empty")
	}
	return doWrite[SendDMResult](ctx, s.http, "POST", "/dm/send", params)
}

// MediaService handles media uploads.
type MediaService struct {
	http *httpClient
}

func newMediaService(h *httpClient) *MediaService {
	return &MediaService{http: h}
}

// Upload uploads an image, GIF or short video (max 5 MB decoded) and returns a media id to
// pass in CreateTweetParams.MediaIDs.
//
// Deprecated: The XCROP Write API is currently unavailable; the server answers 404.
func (s *MediaService) Upload(ctx context.Context, params *UploadMediaParams) (*UploadMediaResult, error) {
	if params == nil || params.Base64 == "" {
		return nil, fmt.Errorf("xcrop: UploadMediaParams.Base64 must not be empty")
	}
	return doWrite[UploadMediaResult](ctx, s.http, "POST", "/media/upload", params)
}
