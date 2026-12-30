package queryclient

import (
	"context"

	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/structpb"

	dashboardsv1 "github.com/optikklabs/proto/gen/go/optikk/query/dashboards/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
)

type DashboardOwner struct {
	Name     string `json:"name"`
	Initials string `json:"initials"`
}

type DashboardPage struct {
	Owner       *DashboardOwner `json:"owner"`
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

type DashboardWidget struct {
	CreatedAtMs int64          `json:"createdAtMs"`
	UpdatedAtMs *int64         `json:"updatedAtMs"`
	ID          int64          `json:"id"`
	PageID      int64          `json:"pageId"`
	Spec        map[string]any `json:"spec"`
	Position    int            `json:"position"`
}

type CreateWidgetRequest struct {
	Spec     map[string]any `json:"spec"`
	Position int            `json:"position"`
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

func fromProtoPage(p *dashboardsv1.DashboardPage) DashboardPage {
	if p == nil {
		return DashboardPage{}
	}
	var owner *DashboardOwner
	if p.Owner != nil {
		owner = &DashboardOwner{Name: p.Owner.Name, Initials: p.Owner.Initials}
	}
	return DashboardPage{
		Owner:       owner,
		WidgetCount: int(p.WidgetCount),
		ID:          p.Id,
		Name:        p.Name,
		Description: p.Description,
		Icon:        p.Icon,
		IconColor:   p.IconColor,
		Tags:        p.Tags,
		IsFavorite:  p.IsFavorite,
		CreatedAtMs: p.CreatedAtMs,
		UpdatedAtMs: p.UpdatedAtMs,
	}
}

func fromProtoWidget(w *dashboardsv1.DashboardWidget) DashboardWidget {
	if w == nil {
		return DashboardWidget{}
	}
	var spec map[string]any
	if w.Spec != nil {
		spec = w.Spec.AsMap()
	}
	return DashboardWidget{
		ID:          w.Id,
		PageID:      w.PageId,
		Spec:        spec,
		Position:    int(w.Position),
		CreatedAtMs: w.CreatedAtMs,
		UpdatedAtMs: w.UpdatedAtMs,
	}
}

func specToStruct(spec map[string]any) (*structpb.Struct, error) {
	if spec == nil {
		return nil, nil
	}
	return structpb.NewStruct(spec)
}

func (c *Client) ListDashboards(ctx context.Context, search, tag string, favorite bool, limit int, cursor string) (*Page[DashboardPage], error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := dashboardsv1.NewDashboardsServiceClient(conn).ListPages(rctx, &dashboardsv1.ListPagesRequest{
		Search: search, Tag: tag, Favorite: favorite, Limit: int32(limit), Cursor: cursor,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "DashboardsService.ListPages", err)
	}
	items := make([]DashboardPage, len(resp.Results))
	for i, p := range resp.Results {
		items[i] = fromProtoPage(p)
	}
	total := int(resp.Total)
	return &Page[DashboardPage]{Total: &total, Results: items, PageInfo: fromProtoPageInfo(resp.PageInfo)}, nil
}

func (c *Client) GetDashboard(ctx context.Context, id int64) (*DashboardDetail, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := dashboardsv1.NewDashboardsServiceClient(conn).GetPage(rctx, &dashboardsv1.GetPageRequest{Id: id})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "DashboardsService.GetPage", err)
	}
	widgets := make([]DashboardWidget, len(resp.Widgets))
	for i, w := range resp.Widgets {
		widgets[i] = fromProtoWidget(w)
	}
	return &DashboardDetail{DashboardPage: fromProtoPage(resp.Page), Widgets: widgets}, nil
}

func (c *Client) CreateDashboard(ctx context.Context, req CreatePageRequest) (*DashboardPage, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	widgets := make([]*dashboardsv1.CreateWidgetInput, len(req.Widgets))
	for i, w := range req.Widgets {
		spec, err := specToStruct(w.Spec)
		if err != nil {
			return nil, err
		}
		widgets[i] = &dashboardsv1.CreateWidgetInput{Spec: spec, Position: int32(w.Position)}
	}
	resp, err := dashboardsv1.NewDashboardsServiceClient(conn).CreatePage(rctx, &dashboardsv1.CreatePageRequest{
		Name: req.Name, Description: req.Description, Icon: req.Icon, IconColor: req.IconColor,
		Tags: req.Tags, IsFavorite: req.IsFavorite, Widgets: widgets,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "DashboardsService.CreatePage", err)
	}
	page := fromProtoPage(resp)
	return &page, nil
}

func (c *Client) UpdateDashboard(ctx context.Context, id int64, req UpdatePageRequest) (*DashboardPage, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	pb := &dashboardsv1.UpdatePageRequest{Id: id}
	var paths []string
	if req.Name != nil {
		pb.Name = req.Name
		paths = append(paths, "name")
	}
	if req.Description != nil {
		pb.Description = req.Description
		paths = append(paths, "description")
	}
	if req.Icon != nil {
		pb.Icon = req.Icon
		paths = append(paths, "icon")
	}
	if req.IconColor != nil {
		pb.IconColor = req.IconColor
		paths = append(paths, "icon_color")
	}
	if req.Tags != nil {
		pb.Tags = *req.Tags
		paths = append(paths, "tags")
	}
	if req.IsFavorite != nil {
		pb.IsFavorite = req.IsFavorite
		paths = append(paths, "is_favorite")
	}
	if len(paths) > 0 {
		pb.UpdateMask = &fieldmaskpb.FieldMask{Paths: paths}
	}
	resp, err := dashboardsv1.NewDashboardsServiceClient(conn).UpdatePage(rctx, pb)
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "DashboardsService.UpdatePage", err)
	}
	page := fromProtoPage(resp)
	return &page, nil
}

func (c *Client) DeleteDashboard(ctx context.Context, id int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = dashboardsv1.NewDashboardsServiceClient(conn).DeletePage(rctx, &dashboardsv1.DeletePageRequest{Id: id})
	if err != nil {
		return clierr.FromGRPC(c.target, "DashboardsService.DeletePage", err)
	}
	return nil
}

func (c *Client) CreateWidget(ctx context.Context, pageID int64, body CreateWidgetRequest) (*DashboardWidget, error) {
	spec, err := specToStruct(body.Spec)
	if err != nil {
		return nil, err
	}
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := dashboardsv1.NewDashboardsServiceClient(conn).CreateWidget(rctx, &dashboardsv1.CreateWidgetRequest{
		PageId: pageID, Spec: spec, Position: int32(body.Position),
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "DashboardsService.CreateWidget", err)
	}
	w := fromProtoWidget(resp)
	return &w, nil
}

func (c *Client) UpdateWidget(ctx context.Context, pageID, widgetID int64, body CreateWidgetRequest) (*DashboardWidget, error) {
	spec, err := specToStruct(body.Spec)
	if err != nil {
		return nil, err
	}
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := dashboardsv1.NewDashboardsServiceClient(conn).UpdateWidget(rctx, &dashboardsv1.UpdateWidgetRequest{
		PageId: pageID, WidgetId: widgetID, Spec: spec, Position: int32(body.Position),
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "DashboardsService.UpdateWidget", err)
	}
	w := fromProtoWidget(resp)
	return &w, nil
}

func (c *Client) DeleteWidget(ctx context.Context, pageID, widgetID int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = dashboardsv1.NewDashboardsServiceClient(conn).DeleteWidget(rctx, &dashboardsv1.DeleteWidgetRequest{
		PageId: pageID, WidgetId: widgetID,
	})
	if err != nil {
		return clierr.FromGRPC(c.target, "DashboardsService.DeleteWidget", err)
	}
	return nil
}

func (c *Client) ListWidgets(ctx context.Context, pageID int64) ([]DashboardWidget, error) {
	detail, err := c.GetDashboard(ctx, pageID)
	if err != nil {
		return nil, err
	}
	return detail.Widgets, nil
}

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
