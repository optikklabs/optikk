package clierr

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Kind int

const (
	Internal Kind = iota
	Usage
	Auth
	Network
	API
)

func (k Kind) exitCode() int {
	switch k {
	case Usage:
		return 2
	case Auth:
		return 3
	case Network:
		return 4
	case API:
		return 5
	default:
		return 1
	}
}

func (k Kind) code() string {
	switch k {
	case Usage:
		return "usage"
	case Auth:
		return "auth"
	case Network:
		return "network"
	case API:
		return "api"
	default:
		return "internal"
	}
}

type Error struct {
	Kind    Kind
	Msg     string
	Hint    string
	APICode string
	APIMsg  string
}

func (e *Error) Error() string { return e.Msg }

func New(kind Kind, msg, hint string) *Error {
	return &Error{Kind: kind, Msg: msg, Hint: hint}
}

func ExitCode(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind.exitCode()
	}
	return 1
}

func Hint(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Hint
	}
	return ""
}

type envelope struct {
	Error    string `json:"error"`
	Code     string `json:"code"`
	APICode  string `json:"api_code,omitempty"`
	ExitCode int    `json:"exit_code"`
	Hint     string `json:"hint,omitempty"`
}

func RenderJSON(w io.Writer, err error) {
	env := envelope{Error: err.Error(), Code: Internal.code(), ExitCode: 1}
	var e *Error
	if errors.As(err, &e) {
		env.Code = e.Kind.code()
		env.APICode = e.APICode
		env.ExitCode = e.Kind.exitCode()
		env.Hint = e.Hint
	}
	_ = json.NewEncoder(w).Encode(env)
}

func Unreachable(target string, err error) *Error {
	return &Error{
		Kind: Network,
		Msg:  fmt.Sprintf("cannot reach %s: %v", target, err),
		Hint: "check your network connection (gRPC requires HTTP/2 over TLS 1.3); confirm target with: optikk config show",
	}
}

func FromGRPC(target, method string, err error) *Error {
	if err == nil {
		return nil
	}
	var existing *Error
	if errors.As(err, &existing) {
		return existing
	}
	st, ok := status.FromError(err)
	if !ok {
		return Unreachable(target, err)
	}
	var apiCode string
	for _, d := range st.Details() {
		if info, ok := d.(*errdetails.ErrorInfo); ok && info.Reason != "" {
			apiCode = info.Reason
			break
		}
	}
	code := st.Code()
	msg := st.Message()
	if msg == "" {
		msg = code.String()
	}
	if apiCode == "" && (code == codes.Unavailable || code == codes.DeadlineExceeded) {
		return Unreachable(target, err)
	}
	e := &Error{
		Kind:    API,
		Msg:     fmt.Sprintf("%s: %s", method, msg),
		APICode: apiCode,
		APIMsg:  msg,
	}
	if code == codes.Unauthenticated || code == codes.PermissionDenied ||
		apiCode == "UNAUTHORIZED" || apiCode == "FORBIDDEN" || apiCode == "FORBIDDEN_TENANT" {
		e.Kind = Auth
		e.Hint = "run: optikk auth login (or set OPTIKK_TOKEN)"
	}
	return e
}
