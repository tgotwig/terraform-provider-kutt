package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrNotFound = errors.New("Kutt resource not found")

type Client struct {
	endpoint string
	apiKey   string
	http     *http.Client
}

type Link struct {
	ID          string `json:"id"`
	Address     string `json:"address"`
	Link        string `json:"link"`
	Target      string `json:"target"`
	Description string `json:"description"`
	Domain      string `json:"domain"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	VisitCount  int64  `json:"visit_count"`
	Password    bool   `json:"password"`
}

type Domain struct {
	ID        string `json:"id"`
	Address   string `json:"address"`
	Homepage  string `json:"homepage"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type User struct {
	Email   string   `json:"email"`
	Domains []Domain `json:"domains"`
}

type linkPage struct {
	Total int    `json:"total"`
	Data  []Link `json:"data"`
}

func NewClient(endpoint, apiKey string) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("API key must not be empty")
	}
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("endpoint must be an absolute HTTP or HTTPS URL without credentials, query, or fragment")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	if !strings.HasSuffix(parsed.Path, "/api/v2") {
		parsed.Path += "/api/v2"
	}
	return &Client{
		endpoint: strings.TrimRight(parsed.String(), "/"),
		apiKey:   apiKey,
		http: &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (c *Client) request(ctx context.Context, method, route string, input, output any) error {
	var body io.Reader
	if input != nil {
		encoded := new(bytes.Buffer)
		if err := json.NewEncoder(encoded).Encode(input); err != nil {
			return fmt.Errorf("encode Kutt request: %w", err)
		}
		body = encoded
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint+route, body)
	if err != nil {
		return fmt.Errorf("create Kutt request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-API-KEY", c.apiKey)
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send Kutt request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var apiError struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&apiError)
		if apiError.Error == "" {
			apiError.Error = http.StatusText(res.StatusCode)
		}
		return fmt.Errorf("Kutt API %s %s returned %d: %s", method, route, res.StatusCode, apiError.Error)
	}
	if output == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(output); err != nil {
		return fmt.Errorf("decode Kutt response: %w", err)
	}
	return nil
}

func (c *Client) CreateLink(ctx context.Context, input map[string]any) (Link, error) {
	var link Link
	err := c.request(ctx, http.MethodPost, "/links", input, &link)
	return link, err
}

func (c *Client) UpdateLink(ctx context.Context, id string, input map[string]any) (Link, error) {
	var link Link
	err := c.request(ctx, http.MethodPatch, "/links/"+url.PathEscape(id), input, &link)
	return link, err
}

func (c *Client) DeleteLink(ctx context.Context, id string) error {
	return c.request(ctx, http.MethodDelete, "/links/"+url.PathEscape(id), nil, nil)
}

func (c *Client) GetLink(ctx context.Context, id string) (Link, error) {
	for skip := 0; ; skip += 50 {
		var page linkPage
		if err := c.request(ctx, http.MethodGet, fmt.Sprintf("/links?limit=50&skip=%d", skip), nil, &page); err != nil {
			return Link{}, err
		}
		for _, link := range page.Data {
			if link.ID == id {
				return link, nil
			}
		}
		if len(page.Data) == 0 || skip+len(page.Data) >= page.Total {
			return Link{}, ErrNotFound
		}
	}
}

func (c *Client) CreateDomain(ctx context.Context, input map[string]any) (Domain, error) {
	var domain Domain
	err := c.request(ctx, http.MethodPost, "/domains", input, &domain)
	return domain, err
}

func (c *Client) DeleteDomain(ctx context.Context, id string) error {
	return c.request(ctx, http.MethodDelete, "/domains/"+url.PathEscape(id), nil, nil)
}

func (c *Client) GetUser(ctx context.Context) (User, error) {
	var user User
	err := c.request(ctx, http.MethodGet, "/users", nil, &user)
	return user, err
}

func (c *Client) GetStats(ctx context.Context, id string) (Link, json.RawMessage, error) {
	var raw json.RawMessage
	if err := c.request(ctx, http.MethodGet, "/links/"+url.PathEscape(id)+"/stats", nil, &raw); err != nil {
		return Link{}, nil, err
	}
	var link Link
	if err := json.Unmarshal(raw, &link); err != nil {
		return Link{}, nil, fmt.Errorf("decode Kutt link statistics: %w", err)
	}
	return link, raw, nil
}
