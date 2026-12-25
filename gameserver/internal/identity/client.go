package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Profile is the IHope public grant: display name and avatar only.
type Profile struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

type Client struct {
	base  string
	token string
	http  *http.Client
}

func New(baseURL, ssoSecret string) *Client {
	return &Client{
		base:  strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		token: strings.TrimSpace(ssoSecret),
		http:  &http.Client{Timeout: 5 * time.Second},
	}
}

// ExchangeTicket redeems an IHope ticket for a profile grant.
func (c *Client) ExchangeTicket(ctx context.Context, ticket string) (Profile, error) {
	body, _ := json.Marshal(map[string]string{"ticket": strings.TrimSpace(ticket)})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/internal/oauth/token", bytes.NewReader(body))
	if err != nil {
		return Profile{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return Profile{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Profile{}, fmt.Errorf("oauth token status %d", res.StatusCode)
	}
	var payload struct {
		User Profile `json:"user"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return Profile{}, err
	}
	if strings.TrimSpace(payload.User.ID) == "" {
		return Profile{}, fmt.Errorf("empty profile grant")
	}
	return payload.User, nil
}
