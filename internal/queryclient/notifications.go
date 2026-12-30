package queryclient

import (
	"context"

	"google.golang.org/protobuf/types/known/structpb"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	notificationsv1 "github.com/optikklabs/proto/gen/go/optikk/query/notifications/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
)

type ChannelInput struct {
	Type   string         `json:"type"`
	Name   string         `json:"name"`
	Config map[string]any `json:"config"`
}

type PolicyInput struct {
	Name     string `json:"name"`
	MatchDSL string `json:"matchDsl"`
	Actions  []any  `json:"actions"`
	Enabled  *bool  `json:"enabled,omitempty"`
	Position *int32 `json:"position,omitempty"`
}

type TemplateInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Body        string `json:"body"`
}

func (c *Client) ListChannels(ctx context.Context) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).ListChannels(rctx, &commonv1.Empty{})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.ListChannels", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func (c *Client) CreateChannel(ctx context.Context, body ChannelInput) (any, error) {
	cfg, err := specToStruct(body.Config)
	if err != nil {
		return nil, err
	}
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).CreateChannel(rctx, &notificationsv1.CreateChannelRequest{
		Type: body.Type, Name: body.Name, Config: cfg,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.CreateChannel", err)
	}
	return resp, nil
}

func (c *Client) UpdateChannel(ctx context.Context, id int64, body ChannelInput) (any, error) {
	cfg, err := specToStruct(body.Config)
	if err != nil {
		return nil, err
	}
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).UpdateChannel(rctx, &notificationsv1.UpdateChannelRequest{
		Id: id, Type: body.Type, Name: body.Name, Config: cfg,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.UpdateChannel", err)
	}
	return resp, nil
}

func (c *Client) DeleteChannel(ctx context.Context, id int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = notificationsv1.NewNotificationsServiceClient(conn).DeleteChannel(rctx, &notificationsv1.ResourceIDRequest{Id: id})
	if err != nil {
		return clierr.FromGRPC(c.target, "NotificationsService.DeleteChannel", err)
	}
	return nil
}

func (c *Client) TestChannel(ctx context.Context, id int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).TestChannel(rctx, &notificationsv1.ResourceIDRequest{Id: id})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.TestChannel", err)
	}
	return map[string]any{"ok": resp.Ok, "errorText": resp.ErrorText}, nil
}

func (c *Client) ListPolicies(ctx context.Context) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).ListPolicies(rctx, &commonv1.Empty{})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.ListPolicies", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func actionsToList(actions []any) (*structpb.ListValue, error) {
	if actions == nil {
		return nil, nil
	}
	return structpb.NewList(actions)
}

func (c *Client) CreatePolicy(ctx context.Context, body PolicyInput) (any, error) {
	actions, err := actionsToList(body.Actions)
	if err != nil {
		return nil, err
	}
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).CreatePolicy(rctx, &notificationsv1.CreatePolicyRequest{
		Name: body.Name, MatchDsl: body.MatchDSL, Actions: actions, Enabled: body.Enabled, Position: body.Position,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.CreatePolicy", err)
	}
	return resp, nil
}

func (c *Client) UpdatePolicy(ctx context.Context, id int64, body PolicyInput) (any, error) {
	actions, err := actionsToList(body.Actions)
	if err != nil {
		return nil, err
	}
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).UpdatePolicy(rctx, &notificationsv1.UpdatePolicyRequest{
		Id: id, Name: body.Name, MatchDsl: body.MatchDSL, Actions: actions, Enabled: body.Enabled, Position: body.Position,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.UpdatePolicy", err)
	}
	return resp, nil
}

func (c *Client) DeletePolicy(ctx context.Context, id int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = notificationsv1.NewNotificationsServiceClient(conn).DeletePolicy(rctx, &notificationsv1.ResourceIDRequest{Id: id})
	if err != nil {
		return clierr.FromGRPC(c.target, "NotificationsService.DeletePolicy", err)
	}
	return nil
}

func (c *Client) ListTemplates(ctx context.Context) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).ListTemplates(rctx, &commonv1.Empty{})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.ListTemplates", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func (c *Client) CreateTemplate(ctx context.Context, body TemplateInput) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).CreateTemplate(rctx, &notificationsv1.CreateTemplateRequest{
		Name: body.Name, Description: body.Description, Body: body.Body,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.CreateTemplate", err)
	}
	return resp, nil
}

func (c *Client) UpdateTemplate(ctx context.Context, id int64, body TemplateInput) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).UpdateTemplate(rctx, &notificationsv1.UpdateTemplateRequest{
		Id: id, Name: body.Name, Description: body.Description, Body: body.Body,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.UpdateTemplate", err)
	}
	return resp, nil
}

func (c *Client) DeleteTemplate(ctx context.Context, id int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = notificationsv1.NewNotificationsServiceClient(conn).DeleteTemplate(rctx, &notificationsv1.ResourceIDRequest{Id: id})
	if err != nil {
		return clierr.FromGRPC(c.target, "NotificationsService.DeleteTemplate", err)
	}
	return nil
}
