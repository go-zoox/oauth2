package doreamon

import (
	"strings"
	"testing"
)

func TestNormalizeBaseURL(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		want    string
		wantErr string
	}{
		{name: "empty means default", raw: "", want: DefaultBaseURL},
		{name: "blank means default", raw: "  ", want: DefaultBaseURL},
		{name: "default with trailing slash", raw: "https://login.zcorky.com/", want: "https://login.zcorky.com"},
		{name: "custom", raw: "https://login.yss.example.com", want: "https://login.yss.example.com"},
		{name: "custom with trailing slash and spaces", raw: " https://login.yss.example.com/ ", want: "https://login.yss.example.com"},
		{name: "http", raw: "http://127.0.0.1:8080", want: "http://127.0.0.1:8080"},
		{name: "sub path", raw: "https://login.example.com/sso/", want: "https://login.example.com/sso"},
		{name: "no scheme", raw: "login.example.com", wantErr: "scheme must be http or https"},
		{name: "wrong scheme", raw: "ftp://login.example.com", wantErr: "scheme must be http or https"},
		{name: "no host", raw: "https://", wantErr: "host is required"},
		{name: "query", raw: "https://login.example.com?tenant=1", wantErr: "query and fragment are not allowed"},
		{name: "fragment", raw: "https://login.example.com#top", wantErr: "query and fragment are not allowed"},
		{name: "user info", raw: "https://bot:secret@login.example.com", wantErr: "user info is not allowed"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := NormalizeBaseURL(c.raw)
			if c.wantErr != "" {
				if err == nil {
					t.Fatalf("NormalizeBaseURL(%q) expected error containing %q, got nil", c.raw, c.wantErr)
				}
				if !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("NormalizeBaseURL(%q) error = %q, want contains %q", c.raw, err.Error(), c.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("NormalizeBaseURL(%q) unexpected error: %s", c.raw, err)
			}
			if got != c.want {
				t.Fatalf("NormalizeBaseURL(%q) = %q, want %q", c.raw, got, c.want)
			}
		})
	}
}

func TestNewConfig_DefaultBaseURL(t *testing.T) {
	config, err := NewConfig(&DoreamonConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "https://app.example.com/login/doreamon/callback",
		Version:      "v2",
	})
	if err != nil {
		t.Fatalf("NewConfig() unexpected error: %s", err)
	}

	if config.Name != "哆啦A梦" {
		t.Fatalf("Name = %q", config.Name)
	}

	wantURLs := map[string]string{
		"AuthURL":     "https://login.zcorky.com/v2/authorize",
		"TokenURL":    "https://login.zcorky.com/token",
		"UserInfoURL": "https://login.zcorky.com/user",
		"LogoutURL":   "https://login.zcorky.com/v2/logout",
		"RegisterURL": "https://login.zcorky.com/register",
	}
	gotURLs := map[string]string{
		"AuthURL":     config.AuthURL,
		"TokenURL":    config.TokenURL,
		"UserInfoURL": config.UserInfoURL,
		"LogoutURL":   config.LogoutURL,
		"RegisterURL": config.RegisterURL,
	}
	for key, want := range wantURLs {
		if gotURLs[key] != want {
			t.Fatalf("%s = %q, want %q", key, gotURLs[key], want)
		}
	}

	if config.Scope != "openid email profile" {
		t.Fatalf("Scope = %q", config.Scope)
	}
	if config.IDAttributeName != "email" {
		t.Fatalf("IDAttributeName = %q", config.IDAttributeName)
	}
	if config.PermissionsAttributeName != "permissions" {
		t.Fatalf("PermissionsAttributeName = %q", config.PermissionsAttributeName)
	}
}

func TestNewConfig_CustomBaseURL(t *testing.T) {
	config, err := NewConfig(&DoreamonConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "https://app.example.com/login/doreamon/callback",
		Version:      "v2",
		BaseURL:      "https://login.yss.example.com/",
		Scope:        "openid email profile permissions",
	})
	if err != nil {
		t.Fatalf("NewConfig() unexpected error: %s", err)
	}

	if config.AuthURL != "https://login.yss.example.com/v2/authorize" {
		t.Fatalf("AuthURL = %q", config.AuthURL)
	}
	if config.TokenURL != "https://login.yss.example.com/token" {
		t.Fatalf("TokenURL = %q", config.TokenURL)
	}
	if config.UserInfoURL != "https://login.yss.example.com/user" {
		t.Fatalf("UserInfoURL = %q", config.UserInfoURL)
	}
	if config.LogoutURL != "https://login.yss.example.com/v2/logout" {
		t.Fatalf("LogoutURL = %q", config.LogoutURL)
	}
	if config.RegisterURL != "https://login.yss.example.com/register" {
		t.Fatalf("RegisterURL = %q", config.RegisterURL)
	}
	if config.Scope != "openid email profile permissions" {
		t.Fatalf("Scope = %q", config.Scope)
	}
}

func TestNewConfig_LegacyVersion(t *testing.T) {
	config, err := NewConfig(&DoreamonConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "https://app.example.com/login/doreamon/callback",
		BaseURL:      "https://login.yss.example.com",
	})
	if err != nil {
		t.Fatalf("NewConfig() unexpected error: %s", err)
	}

	if config.AuthURL != "https://login.yss.example.com/authorize" {
		t.Fatalf("AuthURL = %q", config.AuthURL)
	}
	if config.LogoutURL != "https://login.yss.example.com/logout" {
		t.Fatalf("LogoutURL = %q", config.LogoutURL)
	}
}

func TestNew_InvalidBaseURL(t *testing.T) {
	_, err := New(&DoreamonConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "https://app.example.com/login/doreamon/callback",
		BaseURL:      "login.yss.example.com",
	})
	if err == nil {
		t.Fatal("New() expected error for invalid base url, got nil")
	}
	if !strings.Contains(err.Error(), "scheme must be http or https") {
		t.Fatalf("New() error = %q, want contains scheme error", err.Error())
	}
}

func TestAuthorizeURL(t *testing.T) {
	client, err := New(&DoreamonConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "https://app.example.com/login/doreamon/callback",
		Version:      "v2",
		BaseURL:      "https://login.yss.example.com",
	})
	if err != nil {
		t.Fatalf("New() unexpected error: %s", err)
	}

	var loginURL string
	client.Authorize("state-1", func(url string) {
		loginURL = url
	})

	prefix := "https://login.yss.example.com/v2/authorize?client_id=client-id&redirect_uri=https%3A%2F%2Fapp.example.com%2Flogin%2Fdoreamon%2Fcallback&response_type=code&scope=openid+email+profile&state=state-1"
	if loginURL != prefix {
		t.Fatalf("login url = %q, want %q", loginURL, prefix)
	}

	var logoutURL string
	client.Logout("state-1", func(url string) {
		logoutURL = url
	})

	if !strings.HasPrefix(logoutURL, "https://login.yss.example.com/v2/logout?client_id=client-id") {
		t.Fatalf("logout url = %q", logoutURL)
	}

	var registerURL string
	client.Register(func(url string) {
		registerURL = url
	})

	if registerURL != "https://login.yss.example.com/register?client_id=client-id" {
		t.Fatalf("register url = %q", registerURL)
	}
}
