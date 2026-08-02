package queryclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// DashboardPage mirrors query/internal/modules/dashboards.DashboardPage.
type DashboardPage struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Icon        string    `json:"icon,omitempty"`
	IconColor   string    `json:"iconColor,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	IsFavorite  bool      `json:"isFavorite"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// DashboardWidget mirrors a dashboard widget.
type DashboardWidget struct {
	ID       int64           `json:"id"`
	PageID   int64           `json:"pageId"`
	Spec     json.RawMessage `json:"spec"`
	Position int             `json:"position"`
}

// CreatePageRequest mirrors the backend DTO.
type CreatePageRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	IconColor   string   `json:"iconColor,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	IsFavorite  bool     `json:"isFavorite"`
}

// DashboardExport is the full export shape (page + widgets).
type DashboardExport struct {
	Page    DashboardPage     `json:"page"`
	Widgets []DashboardWidget `json:"widgets"`
}

// ListDashboards returns all dashboard pages.
func (c *Client) ListDashboards(ctx context.Context, search, tag string, favorite bool, limit, offset int) ([]DashboardPage, error) {
	params := url.Values{"limit": {strconv.Itoa(limit)}, "offset": {strconv.Itoa(offset)}}
	if search != "" {
		params.Set("q", search)
	}
	if tag != "" {
		params.Set("tag", tag)
	}
	if favorite {
		params.Set("favorite", "true")
	}
	path := "/v1/dashboard-pages?" + params.Encode()
	var response struct {
		Items []DashboardPage `json:"items"`
	}
	if err := c.do(ctx, "GET", path, nil, &response); err != nil {
		return nil, err
	}
	return response.Items, nil
}

// GetDashboard returns a single dashboard page.
func (c *Client) GetDashboard(ctx context.Context, id int64) (*DashboardPage, error) {
	var page DashboardPage
	if err := c.do(ctx, "GET", fmt.Sprintf("/v1/dashboard-pages/%d", id), nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// CreateDashboard creates a new dashboard page.
func (c *Client) CreateDashboard(ctx context.Context, req CreatePageRequest) (*DashboardPage, error) {
	var page DashboardPage
	if err := c.do(ctx, "POST", "/v1/dashboard-pages", req, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// UpdateDashboard updates an existing dashboard page.
func (c *Client) UpdateDashboard(ctx context.Context, id int64, req CreatePageRequest) (*DashboardPage, error) {
	var page DashboardPage
	if err := c.do(ctx, "PUT", fmt.Sprintf("/v1/dashboard-pages/%d", id), req, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// DeleteDashboard deletes a dashboard page.
func (c *Client) DeleteDashboard(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", fmt.Sprintf("/v1/dashboard-pages/%d", id), nil, nil)
}

// ListWidgets returns widgets for a dashboard page.
func (c *Client) ListWidgets(ctx context.Context, pageID int64) ([]DashboardWidget, error) {
	var resp struct {
		Items []DashboardWidget `json:"items"`
	}
	if err := c.do(ctx, "GET", fmt.Sprintf("/v1/dashboard-pages/%d/dashboards", pageID), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// ExportDashboard returns the full export shape (page + widgets).
func (c *Client) ExportDashboard(ctx context.Context, id int64) (*DashboardExport, error) {
	page, err := c.GetDashboard(ctx, id)
	if err != nil {
		return nil, err
	}
	widgets, err := c.ListWidgets(ctx, id)
	if err != nil {
		return nil, err
	}
	return &DashboardExport{Page: *page, Widgets: widgets}, nil
}

// ImportDashboard creates a dashboard from an export, optionally overriding the name.
func (c *Client) ImportDashboard(ctx context.Context, export DashboardExport, nameOverride string) (*DashboardPage, error) {
	req := CreatePageRequest{
		Name:        export.Page.Name,
		Description: export.Page.Description,
		Icon:        export.Page.Icon,
		IconColor:   export.Page.IconColor,
		Tags:        export.Page.Tags,
		IsFavorite:  export.Page.IsFavorite,
	}
	if nameOverride != "" {
		req.Name = nameOverride
	}
	page, err := c.CreateDashboard(ctx, req)
	if err != nil {
		return nil, err
	}
	// Re-create widgets on the new page.
	for _, w := range export.Widgets {
		body := map[string]any{
			"spec":     w.Spec,
			"position": w.Position,
		}
		if err := c.do(ctx, "POST", fmt.Sprintf("/v1/dashboard-pages/%d/dashboards", page.ID), body, nil); err != nil {
			return page, fmt.Errorf("created page %d but failed to import widget %d: %w", page.ID, w.ID, err)
		}
	}
	return page, nil
}
