package create

import (
	"strings"
	"testing"

	"github.com/go-zoox/oauth2"
)

func TestCreateDoreamonDefaultBaseURL(t *testing.T) {
	client, err := Create("doreamon", &oauth2.Config{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "https://app.example.com/login/doreamon/callback",
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %s", err)
	}

	var loginURL string
	client.Authorize("state-1", func(url string) {
		loginURL = url
	})

	if !strings.HasPrefix(loginURL, "https://login.zcorky.com/v2/authorize?client_id=client-id") {
		t.Fatalf("login url = %q, want legacy doreamon login site", loginURL)
	}
}

func TestCreateDoreamonCustomBaseURL(t *testing.T) {
	client, err := Create("doreamon", &oauth2.Config{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "https://app.example.com/login/doreamon/callback",
		BaseURL:      "https://login.yss.example.com/",
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %s", err)
	}

	var loginURL string
	client.Authorize("state-1", func(url string) {
		loginURL = url
	})

	if !strings.HasPrefix(loginURL, "https://login.yss.example.com/v2/authorize?client_id=client-id") {
		t.Fatalf("login url = %q, want custom base url", loginURL)
	}

	var logoutURL string
	client.Logout("state-1", func(url string) {
		logoutURL = url
	})
	if !strings.HasPrefix(logoutURL, "https://login.yss.example.com/v2/logout?client_id=client-id") {
		t.Fatalf("logout url = %q, want custom base url", logoutURL)
	}

	var registerURL string
	client.Register(func(url string) {
		registerURL = url
	})
	if registerURL != "https://login.yss.example.com/register?client_id=client-id" {
		t.Fatalf("register url = %q, want custom base url", registerURL)
	}
}

func TestCreateDoreamonInvalidBaseURL(t *testing.T) {
	_, err := Create("doreamon", &oauth2.Config{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "https://app.example.com/login/doreamon/callback",
		BaseURL:      "login.yss.example.com",
	})
	if err == nil {
		t.Fatal("Create() expected error for invalid base url, got nil")
	}
	if !strings.Contains(err.Error(), "scheme must be http or https") {
		t.Fatalf("Create() error = %q, want contains scheme error", err.Error())
	}
}

func TestCreateUnsupportedProvider(t *testing.T) {
	_, err := Create("unknown", &oauth2.Config{})
	if err == nil {
		t.Fatal("Create() expected error for unsupported provider, got nil")
	}
	if !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("Create() error = %q", err.Error())
	}
}
