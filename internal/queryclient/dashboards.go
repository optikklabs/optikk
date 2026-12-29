package queryclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// DashboardPage mirrors query/internal/modules/dashboards.DashboardPage.
type DashboardPage struct {
	Owner       json.RawMessage `json:"owner"`
	WidgetCount int             `json:"widgetCount"`
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Icon        string          `json:"icon"`
	IconColor   string          `json:"iconColor"`
	Tags        []string        `json:"tags"`
	IsFavorite  bool            `json:"isFavorite"`
	CreatedAtMs int64           `json:"createdAtMs"`
	UpdatedAtMs *int64          `json:"updatedAtMs"`
}

// DashboardWidget mirrors a dashboard widget.
type DashboardWidget struct {
	CreatedAtMs int64           `json:"createdAtMs"`
	UpdatedAtMs *int64          `json:"updatedAtMs"`
	ID          int64           `json:"id"`
	PageID      int64           `json:"pageId"`
	Spec        json.RawMessage `json:"spec"`
	Position    int             `json:"position"`
}

// Only the spec and position are portable between dashboards.
type CreateWidgetRequest struct {
	Spec     json.RawMessage `json:"spec"`
	Position int             `json:"position"`
}

type CreatePageRequest struct {
	Widgets     []CreateWidgetRequest `json:"widgets,omitempty"`
	Name        string                `json:"name"`
	Description string                `json:"description,omitempty"`
	Icon        string                `json:"icon,omitempty"`
	IconColor   string                `json:"iconColor,omitempty"`
	Tags        []string              `json:"tags,omitempty"`
	IsFavorite  bool                  `json:"isFavorite"`
}

type UpdatePageRequest struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	Icon        *string   `json:"icon,omitempty"`
	IconColor   *string   `json:"iconColor,omitempty"`
	Tags        *[]string `json:"tags,omitempty"`
	IsFavorite  *bool     `json:"isFavorite,omitempty"`
}

type DashboardDetail struct {
	DashboardPage
	Widgets []DashboardWidget `json:"widgets"`
}

type DashboardExport struct {
	Page    DashboardPage     `json:"page"`
	Widgets []DashboardWidget `json:"widgets"`
}

// ListDashboards returns one page and its continuation cursor.
func (c *Client) ListDashboards(ctx context.Context, search, tag string, favorite bool, limit int, cursor string) (*Page[DashboardPage], error) {
	params := url.Values{"limit": {strconv.Itoa(limit)}}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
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
	var response Page[DashboardPage]
	if err := c.do(ctx, "GET", path, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

// GetDashboard returns a single dashboard page.
func (c *Client) GetDashboard(ctx context.Context, id int64) (*DashboardDetail, error) {
	var page DashboardDetail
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
func (c *Client) UpdateDashboard(ctx context.Context, id int64, req UpdatePageRequest) (*DashboardPage, error) {
	var page DashboardPage
	if err := c.do(ctx, "PATCH", fmt.Sprintf("/v1/dashboard-pages/%d", id), req, &page); err != nil {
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
	detail, err := c.GetDashboard(ctx, pageID)
	if err != nil {
		return nil, err
	}
	return detail.Widgets, nil
}

// ExportDashboard returns the full export shape (page + widgets).
func (c *Client) ExportDashboard(ctx context.Context, id int64) (*DashboardExport, error) {
	detail, err := c.GetDashboard(ctx, id)
	if err != nil {
		return nil, err
	}
	return &DashboardExport{Page: detail.DashboardPage, Widgets: detail.Widgets}, nil
}

func (export DashboardExport) ImportRequest(nameOverride string) CreatePageRequest {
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
	for _, w := range export.Widgets {
		req.Widgets = append(req.Widgets, CreateWidgetRequest{Spec: w.Spec, Position: w.Position})
	}
	return req
}
