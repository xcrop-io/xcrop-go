package xcrop

import (
	"context"
)

// TrendingService handles the trending topics endpoint.
type TrendingService struct {
	http *httpClient
}

func newTrendingService(h *httpClient) *TrendingService {
	return &TrendingService{http: h}
}

// TrendingResponse wraps trending topics with metadata.
type TrendingResponse struct {
	Data []TrendingTopic `json:"data"`
	Meta Meta            `json:"meta"`
}

// GetWithMeta is Get that also returns the response Meta (Meta.AsOf, when present).
func (s *TrendingService) GetWithMeta(ctx context.Context) ([]TrendingTopic, Meta, error) {
	var resp TrendingResponse
	err := s.http.do(ctx, requestOptions{method: "GET", path: "/trending"}, &resp)
	if err != nil {
		return nil, Meta{}, err
	}
	return resp.Data, resp.Meta, nil
}

// Get retrieves the current trending topics.
func (s *TrendingService) Get(ctx context.Context) ([]TrendingTopic, error) {
	var resp TrendingResponse
	err := s.http.do(ctx, requestOptions{
		method: "GET",
		path:   "/trending",
	}, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}
