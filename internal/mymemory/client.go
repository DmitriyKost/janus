package mymemory

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"janus/internal/config"
)

type Client struct {
	httpClient *http.Client
	baseURL    *url.URL
	apiKey     string
}

func New(httpClient *http.Client, conf config.MyMemory) (*Client, error) {
	baseURL, err := url.Parse(conf.BaseURL)
	if err != nil {
		return nil, err
	}

	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
		apiKey:     conf.APIKey,
	}, nil
}

func (c *Client) Translate(ctx context.Context, text, src, dst string) (string, error) {
	u := *c.baseURL // copy so we don't mutate shared baseURL
	q := u.Query()
	q.Set("q", text)
	q.Set("langpair", src+"|"+dst)
	if c.apiKey != "" {
		q.Set("key", c.apiKey)
	}
	u.RawQuery = q.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("failed to perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var data response
	if err = json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("failed to unmarshal response body: %w", err)
	}

	return data.Translation.TranslatedText, nil
}
