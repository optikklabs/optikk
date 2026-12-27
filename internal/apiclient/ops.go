package apiclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/optikklabs/optikk/internal/clierr"
)

// SignupRequest is the body for POST /v1/auth/signup.
type SignupRequest struct {
	Email         string `json:"email"`
	Password      string `json:"password"`
	Name          string `json:"name"`
	TenantName    string `json:"tenant_name"`
	AcceptedTerms bool   `json:"accepted_terms"`
}

// SignupResult is the signup response (subset we surface).
type SignupResult struct {
	AccessToken string `json:"accessToken"`
	APIKey      string `json:"api_key"`
	Message     string `json:"message"`
	Tenant      struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"tenant"`
}

// Signup self-serves an account + tenant and stores the returned JWT.
func (c *Client) Signup(ctx context.Context, req SignupRequest) (SignupResult, error) {
	var res SignupResult
	if err := c.do(ctx, "POST", "/v1/auth/signup", req, &res); err != nil {
		return SignupResult{}, err
	}
	c.token = res.AccessToken
	return res, nil
}

// RotateAPIKey issues a fresh key for the caller's tenant (tenant-admin only).
func (c *Client) RotateAPIKey(ctx context.Context) (Tenant, error) {
	var t Tenant
	err := c.do(ctx, "POST", "/v1/settings/api-key/rotate", nil, &t)
	return t, err
}

// RevokeAPIKey disables ingest for the caller's tenant (tenant-admin only).
func (c *Client) RevokeAPIKey(ctx context.Context) (Tenant, error) {
	var t Tenant
	err := c.do(ctx, "POST", "/v1/settings/api-key/revoke", nil, &t)
	return t, err
}

// CLISession is the JSON session returned by /v1/auth/cli/* and /v1/auth/device/token.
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

// ExchangeCLICode trades an OAuth PKCE authorization code for a CLI session.
func (c *Client) ExchangeCLICode(ctx context.Context, code, codeVerifier, redirectURI string) (CLISession, error) {
	var res CLISession
	err := c.do(ctx, "POST", "/v1/auth/cli/token", map[string]string{
		"code":         code,
		"codeVerifier": codeVerifier,
		"redirectUri":  redirectURI,
	}, &res)
	if err != nil {
		return CLISession{}, err
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		return CLISession{}, fmt.Errorf("token exchange response is missing session tokens")
	}
	return res, nil
}

// RefreshCLIToken rotates a CLI refresh token and returns a fresh session.
func (c *Client) RefreshCLIToken(ctx context.Context, refreshToken string) (CLISession, error) {
	var res CLISession
	err := c.do(ctx, "POST", "/v1/auth/cli/refresh", map[string]string{
		"refreshToken": refreshToken,
	}, &res)
	if err != nil {
		return CLISession{}, err
	}
	if res.AccessToken == "" {
		return CLISession{}, fmt.Errorf("refresh response is missing accessToken")
	}
	return res, nil
}

// RevokeCLIToken revokes a CLI refresh token family server-side.
func (c *Client) RevokeCLIToken(ctx context.Context, refreshToken string) error {
	return c.do(ctx, "POST", "/v1/auth/cli/revoke", map[string]string{
		"refreshToken": refreshToken,
	}, nil)
}

// DeviceCodeResult is the response of POST /v1/auth/device/code (RFC 8628).
type DeviceCodeResult struct {
	DeviceCode              string `json:"deviceCode"`
	UserCode                string `json:"userCode"`
	VerificationURI         string `json:"verificationUri"`
	VerificationURIComplete string `json:"verificationUriComplete"`
	Interval                int    `json:"interval"`
	ExpiresIn               int    `json:"expiresIn"`
}

// StartDeviceAuth begins the browser-handoff login and returns the code pair.
func (c *Client) StartDeviceAuth(ctx context.Context, deviceName string) (DeviceCodeResult, error) {
	var res DeviceCodeResult
	if err := c.do(ctx, "POST", "/v1/auth/device/code", map[string]string{"deviceName": deviceName}, &res); err != nil {
		return DeviceCodeResult{}, err
	}
	if res.DeviceCode == "" || res.UserCode == "" || res.VerificationURIComplete == "" || res.ExpiresIn <= 0 {
		return DeviceCodeResult{}, fmt.Errorf("device authorization response is missing required fields")
	}
	return res, nil
}

// DeviceTokenResult is the poll response; Status drives the CLI loop and
// Session is populated only once Status == "complete".
type DeviceTokenResult struct {
	Status  string      `json:"status"`
	Session *CLISession `json:"session"`
}

// PollDeviceToken checks whether the user has approved the device code yet.
// Per RFC 8628, pending/slow_down/access_denied/expired_token arrive as HTTP 400
// with the OAuth error token in error.message.
func (c *Client) PollDeviceToken(ctx context.Context, deviceCode string) (DeviceTokenResult, error) {
	var res DeviceTokenResult
	err := c.do(ctx, "POST", "/v1/auth/device/token",
		map[string]string{"deviceCode": deviceCode}, &res)
	if err != nil {
		var apiErr *clierr.Error
		if errors.As(err, &apiErr) && apiErr.Status == http.StatusBadRequest {
			switch apiErr.APIMsg {
			case "authorization_pending", "slow_down", "access_denied", "expired_token":
				return DeviceTokenResult{Status: apiErr.APIMsg}, nil
			}
		}
		return DeviceTokenResult{}, err
	}
	return res, nil
}

// Tenant is the tenant result surfaced by settings endpoints (subset we surface).
type Tenant struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	APIKey string `json:"api_key"`
}

// CreateUserRequest is the body for POST /v1/users. The tenant is the
// caller's own (from the session); it cannot be chosen. An empty Password
// makes the server email the user a set-password link instead.
type CreateUserRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password,omitempty"`
	Role     string `json:"role,omitempty"`
}

// User is the user result surfaced by /v1/users (subset we surface).
type User struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Active   bool   `json:"active"`
	TenantID int64  `json:"tenantId"`
}

// CreateUser adds a user to the caller's tenant (admin-gated).
func (c *Client) CreateUser(ctx context.Context, req CreateUserRequest) (User, error) {
	var u User
	err := c.do(ctx, "POST", "/v1/users", req, &u)
	return u, err
}

// ListUsers returns the caller's tenant members (admin-gated).
func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	var resp struct {
		Items []User `json:"items"`
	}
	err := c.do(ctx, "GET", "/v1/users", nil, &resp)
	return resp.Items, err
}

// UpdateUserRole changes a tenant member's role (admin-gated).
func (c *Client) UpdateUserRole(ctx context.Context, userID int64, role string) (User, error) {
	var user User
	err := c.do(ctx, "PATCH", fmt.Sprintf("/v1/users/%d/role", userID), map[string]string{"role": role}, &user)
	return user, err
}

// RemoveUser deactivates a tenant member (admin-gated).
func (c *Client) RemoveUser(ctx context.Context, userID int64) error {
	return c.do(ctx, "DELETE", fmt.Sprintf("/v1/users/%d", userID), nil, nil)
}

// ForgotPassword requests a reset email. The endpoint intentionally returns
// no account-existence signal.
func (c *Client) ForgotPassword(ctx context.Context, email string) error {
	return c.do(ctx, "POST", "/v1/auth/forgot-password", map[string]string{"email": email}, nil)
}

// ResetPassword consumes a reset token and sets the new password.
func (c *Client) ResetPassword(ctx context.Context, token, password string) error {
	return c.do(ctx, "POST", "/v1/auth/reset-password", map[string]string{"token": token, "password": password}, nil)
}

// ChangePassword changes the authenticated user's password.
func (c *Client) ChangePassword(ctx context.Context, currentPassword, newPassword string) error {
	body := map[string]string{"currentPassword": currentPassword, "newPassword": newPassword}
	return c.do(ctx, "POST", "/v1/auth/change-password", body, nil)
}

// VerifyEmailResult is returned after successful email verification.
type VerifyEmailResult struct {
	AccessToken string `json:"accessToken"`
	APIKey      string `json:"apiKey"`
}

// VerifyEmail consumes a signup verification token.
func (c *Client) VerifyEmail(ctx context.Context, token string) (VerifyEmailResult, error) {
	var result VerifyEmailResult
	err := c.do(ctx, "POST", "/v1/auth/verify-email", map[string]string{"token": token}, &result)
	return result, err
}

// ApproveDevice authorizes a pending CLI device-login code.
func (c *Client) ApproveDevice(ctx context.Context, userCode string) error {
	return c.do(ctx, "POST", "/v1/auth/device/approve", map[string]string{"userCode": userCode}, nil)
}
