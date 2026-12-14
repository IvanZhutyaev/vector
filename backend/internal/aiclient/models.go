package aiclient

import (
	"context"
	"errors"
	"net/http"
	"slices"
)

type Catalog struct {
	Automatic string   `json:"automatic,omitempty"`
	Mode      string   `json:"mode"`
	Selection string   `json:"selection"`
	Active    string   `json:"active"`
	Reader    string   `json:"reader,omitempty"`
	Models    []string `json:"models"`
}

var ErrInvalidModel = errors.New("model unavailable")

// Only backend state is forwarded. Browser headers cannot override the admin's choice.
func (c *Client) applyModel(req *http.Request) {
	if selected := c.selection.Load(); selected != nil {
		req.Header.Set("X-Vector-Model", *selected)
	}
}

func (c *Client) Models(ctx context.Context) (Catalog, error) {
	return postJSON[Catalog](ctx, c, "/internal/models", struct{}{})
}

// Selection is process-local and resets to automatic on API restart.
func (c *Client) Select(ctx context.Context, model string) (Catalog, error) {
	catalog, err := c.Models(ctx)
	if err != nil {
		return Catalog{}, err
	}
	if catalog.Mode != "local" || (model != "auto" && !slices.Contains(catalog.Models, model)) {
		return Catalog{}, ErrInvalidModel
	}
	catalog.Selection = model
	catalog.Active = model
	if model == "auto" {
		catalog.Active = catalog.Automatic
	}
	c.selection.Store(&model)
	return catalog, nil
}
