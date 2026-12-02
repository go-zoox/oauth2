package doreamon

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/go-zoox/oauth2"
)

// DefaultBaseURL is the default base url of the doreamon login site.
const DefaultBaseURL = "https://login.zcorky.com"

type DoreamonConfig struct {
	// config.Config
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RedirectURI  string `json:"redirect_uri"`
	Scope        string `json:"scope"`
	Version      string `json:"version"`
	// BaseURL is the base url of the doreamon login site,
	// default: https://login.zcorky.com
	//
	// It is useful for private deployments, for example:
	//	https://login.yss.example.com
	BaseURL string `json:"base_url"`
}

// NormalizeBaseURL validates and normalizes the login site base url.
//
// An empty base url means the default one. Otherwise it must be an absolute
// http(s) url, and query, fragment and user info are not allowed.
func NormalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultBaseURL, nil
	}

	baseURL, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("doreamon: invalid base url(%s): %s", raw, err)
	}

	if baseURL.Scheme != "http" && baseURL.Scheme != "https" {
		return "", fmt.Errorf("doreamon: invalid base url(%s): scheme must be http or https", raw)
	}

	if baseURL.Host == "" {
		return "", fmt.Errorf("doreamon: invalid base url(%s): host is required", raw)
	}

	if baseURL.RawQuery != "" || baseURL.Fragment != "" {
		return "", fmt.Errorf("doreamon: invalid base url(%s): query and fragment are not allowed", raw)
	}

	if baseURL.User != nil {
		return "", fmt.Errorf("doreamon: invalid base url(%s): user info is not allowed", raw)
	}

	return strings.TrimRight(baseURL.String(), "/"), nil
}

// NewConfig builds the oauth2 config of the doreamon login site.
//
// Every endpoint is derived from BaseURL, so a private deployment only needs
// to set BaseURL and the whole login flow (authorize / token / userinfo /
// logout / register) follows it.
func NewConfig(cfg *DoreamonConfig) (*oauth2.Config, error) {
	baseURL, err := NormalizeBaseURL(cfg.BaseURL)
	if err != nil {
		return nil, err
	}

	authPath := "/authorize"
	logoutPath := "/logout"
	if cfg.Version != "" {
		authPath = "/v2/authorize"
		logoutPath = "/v2/logout"
	}

	scope := cfg.Scope
	if scope == "" {
		scope = "openid email profile"
	}

	return &oauth2.Config{
		Name:         "哆啦A梦",
		AuthURL:      baseURL + authPath,
		TokenURL:     baseURL + "/token",
		UserInfoURL:  baseURL + "/user",
		LogoutURL:    baseURL + logoutPath,
		RegisterURL:  baseURL + "/register",
		Scope:        scope,
		RedirectURI:  cfg.RedirectURI,
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		//
		AccessTokenAttributeName:  "access_token",
		RefreshTokenAttributeName: "refresh_token",
		ExpiresInAttributeName:    "expires_in",
		TokenTypeAttributeName:    "token_type",
		EmailAttributeName:        "email",
		IDAttributeName:           "email",
		NicknameAttributeName:     "nickname",
		AvatarAttributeName:       "avatar",
		PermissionsAttributeName:  "permissions",
		GroupsAttributeName:       "groups",
	}, nil
}

// New creates a doreamon oauth2 client.
func New(cfg *DoreamonConfig) (oauth2.Client, error) {
	config, err := NewConfig(cfg)
	if err != nil {
		return nil, err
	}

	return oauth2.New(*config)
}
