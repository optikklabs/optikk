package apiclient

import (
	"context"
	"errors"
	"fmt"
	"io"

	"google.golang.org/grpc"

	accountv1 "github.com/optikklabs/proto/gen/go/optikk/query/account/v1"
	authv1 "github.com/optikklabs/proto/gen/go/optikk/query/auth/v1"
	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	usersv1 "github.com/optikklabs/proto/gen/go/optikk/query/users/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/grpcx"
)

var ErrAccessDenied = errors.New("sign-in was denied")

type Client struct {
	target   string
	token    string
	conn     *grpc.ClientConn
	ownsConn bool
}

func New(target string) *Client {
	return &Client{target: target}
}

func (c *Client) SetToken(token string) {
	if c.token != token {
		c.token = token
		if c.ownsConn && c.conn != nil {
			_ = c.conn.Close()
			c.conn = nil
			c.ownsConn = false
		}
	}
}

func (c *Client) Close() error {
	if c.ownsConn && c.conn != nil {
		err := c.conn.Close()
		c.conn = nil
		c.ownsConn = false
		return err
	}
	return nil
}

func (c *Client) ensureConn() (*grpc.ClientConn, error) {
	if c.conn != nil {
		return c.conn, nil
	}
	conn, err := grpcx.Dial(c.target, c.token, 0, false)
	if err != nil {
		return nil, clierr.Unreachable(c.target, err)
	}
	c.conn = conn
	c.ownsConn = true
	return conn, nil
}

func (c *Client) callCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, grpcx.DefaultTimeout)
}

type SignupRequest struct {
	Email         string `json:"email"`
	Password      string `json:"password"`
	Name          string `json:"name"`
	TenantName    string `json:"tenantName"`
	AcceptedTerms bool   `json:"acceptedTerms"`
}

type SignupResult struct {
	AccessToken string `json:"accessToken"`
	APIKey      string `json:"apiKey"`
	Message     string `json:"message"`
	Tenant      struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"tenant"`
}

func (c *Client) Signup(ctx context.Context, req SignupRequest) (SignupResult, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return SignupResult{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := authv1.NewAuthServiceClient(conn).Signup(rctx, &authv1.SignupRequest{
		Email:         req.Email,
		Password:      req.Password,
		Name:          req.Name,
		TenantName:    req.TenantName,
		AcceptedTerms: req.AcceptedTerms,
	})
	if err != nil {
		return SignupResult{}, clierr.FromGRPC(c.target, "AuthService.Signup", err)
	}
	res := SignupResult{
		AccessToken: resp.AccessToken,
		APIKey:      resp.ApiKey,
		Message:     resp.Message,
	}
	if resp.Tenant != nil {
		res.Tenant.ID = resp.Tenant.Id
		res.Tenant.Name = resp.Tenant.Name
	}
	if res.AccessToken != "" {
		c.SetToken(res.AccessToken)
	}
	return res, nil
}

type Tenant struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	APIKey string `json:"apiKey"`
}

func (c *Client) RotateAPIKey(ctx context.Context) (Tenant, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return Tenant{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := accountv1.NewAccountServiceClient(conn).RotateAPIKey(rctx, &commonv1.Empty{})
	if err != nil {
		return Tenant{}, clierr.FromGRPC(c.target, "AccountService.RotateAPIKey", err)
	}
	return Tenant{ID: resp.Id, Name: resp.Name, APIKey: resp.ApiKey}, nil
}

func (c *Client) RevokeAPIKey(ctx context.Context) (Tenant, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return Tenant{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := accountv1.NewAccountServiceClient(conn).RevokeAPIKey(rctx, &commonv1.Empty{})
	if err != nil {
		return Tenant{}, clierr.FromGRPC(c.target, "AccountService.RevokeAPIKey", err)
	}
	return Tenant{ID: resp.Id, Name: resp.Name, APIKey: resp.ApiKey}, nil
}

type CLISession struct {
	AccessToken      string `json:"accessToken"`
	ExpiresIn        int    `json:"expiresIn"`
	RefreshToken     string `json:"refreshToken,omitempty"`
	RefreshExpiresIn int    `json:"refreshExpiresIn,omitempty"`
	User             struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	} `json:"user"`
	Tenant struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"tenant"`
}

func (s CLISession) ToUpdate() SessionUpdate {
	return SessionUpdate{
		AccessToken:      s.AccessToken,
		RefreshToken:     s.RefreshToken,
		RefreshExpiresIn: s.RefreshExpiresIn,
		Email:            s.User.Email,
		TenantID:         s.Tenant.ID,
	}
}

func fromProtoSession(s *authv1.CLISession) CLISession {
	if s == nil {
		return CLISession{}
	}
	out := CLISession{
		AccessToken:      s.AccessToken,
		ExpiresIn:        int(s.ExpiresIn),
		RefreshToken:     s.RefreshToken,
		RefreshExpiresIn: int(s.RefreshExpiresIn),
	}
	if s.User != nil {
		out.User.ID = s.User.Id
		out.User.Email = s.User.Email
		out.User.Name = s.User.Name
	}
	if s.Tenant != nil {
		out.Tenant.ID = s.Tenant.Id
		out.Tenant.Name = s.Tenant.Name
	}
	return out
}

func (c *Client) RefreshCLIToken(ctx context.Context, refreshToken string) (CLISession, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return CLISession{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := authv1.NewAuthServiceClient(conn).RefreshCLIToken(rctx, &authv1.RefreshCLITokenRequest{RefreshToken: refreshToken})
	if err != nil {
		return CLISession{}, clierr.FromGRPC(c.target, "AuthService.RefreshCLIToken", err)
	}
	if resp.AccessToken == "" {
		return CLISession{}, fmt.Errorf("refresh response is missing accessToken")
	}
	return fromProtoSession(resp), nil
}

func (c *Client) RevokeCLIToken(ctx context.Context, refreshToken string) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = authv1.NewAuthServiceClient(conn).RevokeCLIToken(rctx, &authv1.RevokeCLITokenRequest{RefreshToken: refreshToken})
	if err != nil {
		return clierr.FromGRPC(c.target, "AuthService.RevokeCLIToken", err)
	}
	return nil
}

type DeviceCodeResult struct {
	DeviceCode              string `json:"deviceCode"`
	UserCode                string `json:"userCode"`
	VerificationURI         string `json:"verificationUri"`
	VerificationURIComplete string `json:"verificationUriComplete"`
	Interval                int    `json:"interval"`
	ExpiresIn               int    `json:"expiresIn"`
}

func (c *Client) StartDeviceAuth(ctx context.Context, deviceName string) (DeviceCodeResult, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return DeviceCodeResult{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := authv1.NewAuthServiceClient(conn).StartDeviceAuth(rctx, &authv1.StartDeviceAuthRequest{DeviceName: deviceName})
	if err != nil {
		return DeviceCodeResult{}, clierr.FromGRPC(c.target, "AuthService.StartDeviceAuth", err)
	}
	res := DeviceCodeResult{
		DeviceCode:              resp.DeviceCode,
		UserCode:                resp.UserCode,
		VerificationURI:         resp.VerificationUri,
		VerificationURIComplete: resp.VerificationUriComplete,
		Interval:                int(resp.Interval),
		ExpiresIn:               int(resp.ExpiresIn),
	}
	if res.DeviceCode == "" || res.UserCode == "" || res.VerificationURIComplete == "" || res.ExpiresIn <= 0 {
		return DeviceCodeResult{}, fmt.Errorf("device authorization response is missing required fields")
	}
	return res, nil
}

func (c *Client) WatchDeviceAuth(ctx context.Context, deviceCode string) (CLISession, error) {
	var (
		conn    *grpc.ClientConn
		err     error
		ownTemp bool
	)
	if c.conn != nil {
		conn = c.conn
	} else {
		conn, err = grpcx.Dial(c.target, c.token, 0, true)
		if err != nil {
			return CLISession{}, clierr.Unreachable(c.target, err)
		}
		ownTemp = true
	}
	if ownTemp {
		defer func() { _ = conn.Close() }()
	}
	stream, err := authv1.NewAuthServiceClient(conn).WatchDeviceAuth(ctx, &authv1.WatchDeviceAuthRequest{DeviceCode: deviceCode})
	if err != nil {
		return CLISession{}, clierr.FromGRPC(c.target, "AuthService.WatchDeviceAuth", err)
	}
	for {
		ev, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return CLISession{}, fmt.Errorf("login stream ended before approval; run `optikk auth login` again")
		}
		if err != nil {
			return CLISession{}, clierr.FromGRPC(c.target, "AuthService.WatchDeviceAuth", err)
		}
		switch ev.Status {
		case authv1.DeviceAuthStatus_DEVICE_AUTH_STATUS_COMPLETE:
			sess := fromProtoSession(ev.Session)
			if sess.AccessToken == "" || sess.RefreshToken == "" {
				return CLISession{}, fmt.Errorf("login completed without session tokens")
			}
			return sess, nil
		case authv1.DeviceAuthStatus_DEVICE_AUTH_STATUS_ACCESS_DENIED:
			return CLISession{}, ErrAccessDenied
		case authv1.DeviceAuthStatus_DEVICE_AUTH_STATUS_EXPIRED:
			return CLISession{}, fmt.Errorf("login code expired; run `optikk auth login` again")
		}
	}
}

type CreateUserRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password,omitempty"`
	Role     string `json:"role,omitempty"`
}

type User struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Active   bool   `json:"active"`
	TenantID int64  `json:"tenantId"`
}

func fromProtoUser(u *usersv1.UserResponse) User {
	return User{
		ID:       u.Id,
		Email:    u.Email,
		Name:     u.Name,
		Role:     u.Role,
		Active:   u.Active,
		TenantID: u.TenantId,
	}
}

func (c *Client) CreateUser(ctx context.Context, req CreateUserRequest) (User, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return User{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := usersv1.NewUsersServiceClient(conn).CreateUser(rctx, &usersv1.CreateUserRequest{
		Email:    req.Email,
		Name:     req.Name,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		return User{}, clierr.FromGRPC(c.target, "UsersService.CreateUser", err)
	}
	return fromProtoUser(resp), nil
}

func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := usersv1.NewUsersServiceClient(conn).ListUsers(rctx, &commonv1.Empty{})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "UsersService.ListUsers", err)
	}
	out := make([]User, len(resp.Items))
	for i, u := range resp.Items {
		out[i] = fromProtoUser(u)
	}
	return out, nil
}

func (c *Client) UpdateUserRole(ctx context.Context, userID int64, role string) (User, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return User{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := usersv1.NewUsersServiceClient(conn).UpdateUserRole(rctx, &usersv1.UpdateUserRoleRequest{Id: userID, Role: role})
	if err != nil {
		return User{}, clierr.FromGRPC(c.target, "UsersService.UpdateUserRole", err)
	}
	return fromProtoUser(resp), nil
}

func (c *Client) RemoveUser(ctx context.Context, userID int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = usersv1.NewUsersServiceClient(conn).RemoveUser(rctx, &usersv1.RemoveUserRequest{Id: userID})
	if err != nil {
		return clierr.FromGRPC(c.target, "UsersService.RemoveUser", err)
	}
	return nil
}

func (c *Client) ForgotPassword(ctx context.Context, email string) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = authv1.NewAuthServiceClient(conn).ForgotPassword(rctx, &authv1.ForgotPasswordRequest{Email: email})
	if err != nil {
		return clierr.FromGRPC(c.target, "AuthService.ForgotPassword", err)
	}
	return nil
}

func (c *Client) ResetPassword(ctx context.Context, token, password string) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = authv1.NewAuthServiceClient(conn).ResetPassword(rctx, &authv1.ResetPasswordRequest{Token: token, Password: password})
	if err != nil {
		return clierr.FromGRPC(c.target, "AuthService.ResetPassword", err)
	}
	return nil
}

func (c *Client) ChangePassword(ctx context.Context, currentPassword, newPassword string) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = authv1.NewAuthServiceClient(conn).ChangePassword(rctx, &authv1.ChangePasswordRequest{
		CurrentPassword: currentPassword,
		NewPassword:     newPassword,
	})
	if err != nil {
		return clierr.FromGRPC(c.target, "AuthService.ChangePassword", err)
	}
	return nil
}

type VerifyEmailResult struct {
	AccessToken string `json:"accessToken"`
	APIKey      string `json:"apiKey"`
}

func (c *Client) VerifyEmail(ctx context.Context, token string) (VerifyEmailResult, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return VerifyEmailResult{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := authv1.NewAuthServiceClient(conn).VerifyEmail(rctx, &authv1.VerifyEmailRequest{Token: token})
	if err != nil {
		return VerifyEmailResult{}, clierr.FromGRPC(c.target, "AuthService.VerifyEmail", err)
	}
	return VerifyEmailResult{AccessToken: resp.AccessToken, APIKey: resp.ApiKey}, nil
}

func (c *Client) ApproveDevice(ctx context.Context, userCode string) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = authv1.NewAuthServiceClient(conn).ApproveDevice(rctx, &authv1.ApproveDeviceRequest{UserCode: userCode})
	if err != nil {
		return clierr.FromGRPC(c.target, "AuthService.ApproveDevice", err)
	}
	return nil
}

type IngestionEndpoints struct {
	GRPC       string `json:"grpc"`
	HTTP       string `json:"http"`
	HeaderName string `json:"headerName"`
}

func (c *Client) GetIngestionEndpoints(ctx context.Context) (IngestionEndpoints, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return IngestionEndpoints{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := accountv1.NewAccountServiceClient(conn).GetIngestionEndpoints(rctx, &commonv1.Empty{})
	if err != nil {
		return IngestionEndpoints{}, clierr.FromGRPC(c.target, "AccountService.GetIngestionEndpoints", err)
	}
	return IngestionEndpoints{GRPC: resp.Grpc, HTTP: resp.Http, HeaderName: resp.HeaderName}, nil
}
