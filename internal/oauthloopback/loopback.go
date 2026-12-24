// Package oauthloopback implements RFC 8252 loopback OAuth 2.0 + PKCE (S256)
// for interactive browser login.
package oauthloopback

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
)

const (
	CallbackPath = "/callback"
	randomBytes  = 32
)

var ErrAccessDenied = errors.New("sign-in was denied")

type PKCE struct {
	Verifier  string
	Challenge string
}

func GeneratePKCE() PKCE {
	verifier := randomBase64URL()
	sum := sha256.Sum256([]byte(verifier))
	return PKCE{
		Verifier:  verifier,
		Challenge: base64.RawURLEncoding.EncodeToString(sum[:]),
	}
}

func GenerateState() string {
	return randomBase64URL()
}

func randomBase64URL() string {
	b := make([]byte, randomBytes)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func AuthorizeURL(appBaseURL, redirectURI, state, codeChallenge, deviceName string) string {
	base := strings.TrimRight(strings.TrimSpace(appBaseURL), "/")
	q := url.Values{}
	q.Set("redirect_uri", redirectURI)
	q.Set("state", state)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")
	if strings.TrimSpace(deviceName) != "" {
		q.Set("device_name", strings.TrimSpace(deviceName))
	}
	return fmt.Sprintf("%s/cli-auth?%s", base, q.Encode())
}

type result struct {
	code string
	err  error
}

type Server struct {
	RedirectURI string
	listener    net.Listener
	httpServer  *http.Server
	resultCh    chan result
}

// Start binds an ephemeral listener strictly on 127.0.0.1 and awaits one
// callback matching expectedState.
func Start(expectedState string) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("failed to bind loopback callback listener: %w", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	resCh := make(chan result, 1)

	mux := http.NewServeMux()
	mux.HandleFunc(CallbackPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		q := r.URL.Query()
		state := q.Get("state")
		if subtle.ConstantTimeCompare([]byte(state), []byte(expectedState)) != 1 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprint(w, page("Invalid sign-in response. Return to your terminal and try again."))
			return
		}
		if q.Get("error") == "access_denied" {
			sendOnce(resCh, result{err: ErrAccessDenied})
			_, _ = fmt.Fprint(w, page("Sign-in cancelled. You can close this tab."))
			return
		}
		code := q.Get("code")
		if code == "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprint(w, page("Missing authorization code. Return to your terminal and try again."))
			return
		}
		sendOnce(resCh, result{code: code})
		_, _ = fmt.Fprint(w, page("Signed in to Optikk CLI. You can close this tab."))
	})

	srv := &http.Server{Handler: mux}
	s := &Server{
		RedirectURI: fmt.Sprintf("http://127.0.0.1:%d%s", port, CallbackPath),
		listener:    ln,
		httpServer:  srv,
		resultCh:    resCh,
	}
	go func() {
		_ = srv.Serve(ln)
	}()
	return s, nil
}

func (s *Server) Wait(ctx context.Context) (string, error) {
	defer func() {
		_ = s.httpServer.Close()
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-s.resultCh:
		return res.code, res.err
	}
}

func sendOnce(ch chan result, r result) {
	select {
	case ch <- r:
	default:
	}
}

func page(message string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Optikk CLI</title>` +
		`<style>body{font-family:system-ui,-apple-system,sans-serif;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0;background:#fbfbf7;color:#07111f}</style>` +
		`</head><body><p>` + message + `</p></body></html>`
}
