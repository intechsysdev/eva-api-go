package target

import (
	"context"
	"net/http"

	"github.com/intechsysdev/eva-api-go/internal/client"
	"github.com/intechsysdev/eva-api-go/internal/config"
	"github.com/intechsysdev/eva-api-go/internal/domain"
)

// Client communicates with the Target API (API B).
type Client struct {
	http *client.HTTPClient
}

// NewClient initializes a Target API client from configuration.
func NewClient(cfg config.APIConfig) *Client {
	return &Client{
		http: client.NewHTTPClient(cfg.BaseURL, cfg.APIKey, cfg.Timeout),
	}
}

// PushResource sends a transformed resource to the Target API.
func (c *Client) PushResource(ctx context.Context, payload domain.TargetResource) error {
	return c.http.DoJSON(ctx, http.MethodPost, "/resources", payload, nil)
}
