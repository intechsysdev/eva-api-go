package source

import (
	"context"
	"net/http"

	"github.com/intechsysdev/eva-api-go/internal/client"
	"github.com/intechsysdev/eva-api-go/internal/config"
	"github.com/intechsysdev/eva-api-go/internal/domain"
)

// Client communicates with the Source API (API A).
type Client struct {
	http *client.HTTPClient
}

// NewClient initializes a Source API client from configuration.
func NewClient(cfg config.APIConfig) *Client {
	return &Client{
		http: client.NewHTTPClient(cfg.BaseURL, cfg.APIKey, cfg.Timeout),
	}
}

// FetchResource retrieves a resource by ID from the Source API.
func (c *Client) FetchResource(ctx context.Context, id string) (*domain.SourceResource, error) {
	var res domain.SourceResource
	if err := c.http.DoJSON(ctx, http.MethodGet, "/resources/"+id, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
