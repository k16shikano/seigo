package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

// GitHubConfig holds OAuth configuration
type GitHubConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	oauth2Config *oauth2.Config
}

// GitHubUser represents user info from GitHub API
type GitHubUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

// NewGitHubConfig creates a new GitHub OAuth config
func NewGitHubConfig(clientID, clientSecret, redirectURL string) *GitHubConfig {
	return &GitHubConfig{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		oauth2Config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{"read:user"},
			Endpoint:     github.Endpoint,
		},
	}
}

// GetAuthURL returns the OAuth authorization URL
func (c *GitHubConfig) GetAuthURL(state string) string {
	return c.oauth2Config.AuthCodeURL(state)
}

// ExchangeCode exchanges the authorization code for a token
func (c *GitHubConfig) ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error) {
	// Create a custom HTTP client that sets Accept: application/json header
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{
		Transport: &headerTransport{
			base: http.DefaultTransport,
		},
	})

	token, err := c.oauth2Config.Exchange(ctx, code)
	if err != nil {
		// Log detailed error for debugging
		fmt.Printf("OAuth exchange error: %v\n", err)
		fmt.Printf("Client ID: %s\n", c.ClientID[:4]+"...")
		fmt.Printf("Redirect URL: %s\n", c.RedirectURL)
		return nil, err
	}
	return token, nil
}

// headerTransport adds Accept: application/json header to all requests
type headerTransport struct {
	base http.RoundTripper
}

func (t *headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Accept", "application/json")
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return resp, err
	}

	// Log response details for debugging
	if req.URL.Path == "/login/oauth/access_token" {
		fmt.Printf("OAuth token response status: %d\n", resp.StatusCode)
		fmt.Printf("OAuth token response headers: %v\n", resp.Header)

		// Read and log response body
		body, _ := ioutil.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("OAuth token response body: %s\n", string(body))

		// Restore body for oauth2 library to read
		resp.Body = io.NopCloser(strings.NewReader(string(body)))
	}

	return resp, nil
}

// GetUser fetches user info from GitHub API
func (c *GitHubConfig) GetUser(ctx context.Context, token *oauth2.Token) (*GitHubUser, error) {
	client := c.oauth2Config.Client(ctx, token)
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API returned status %d: %s", resp.StatusCode, string(body))
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	return &user, nil
}

// GetUserByUsername fetches user info by username (public API, no auth required)
func GetUserByUsername(ctx context.Context, username string) (*GitHubUser, error) {
	client := &http.Client{}
	url := fmt.Sprintf("https://api.github.com/users/%s", username)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API returned status %d: %s", resp.StatusCode, string(body))
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	return &user, nil
}
