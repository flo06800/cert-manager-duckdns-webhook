package duckdns

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type ConnectorInterface interface {
	SetTXTRecord(ctx context.Context, domain string, txt string) (*http.Response, error)
	CleanTXTRecord(ctx context.Context, domain string) (*http.Response, error)
}

const updateURL = "https://www.duckdns.org/update"

type Connector struct {
	httpClient *http.Client
	token      string
	updateURL  string
}

func NewConnector(token string) *Connector {
	return &Connector{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		token:      token,
		updateURL:  updateURL,
	}
}

// SetTXTRecord sets the TXT record of the domain to txt.
func (c *Connector) SetTXTRecord(ctx context.Context, domain, txt string) (*http.Response, error) {
	return c.updateTXTRecord(ctx, domain, txt, false)
}

// CleanTXTRecord clears the TXT record of the domain, and only the TXT record.
//
// DuckDNS treats a request without the txt parameter as an IP update: sending clear=true alone
// wipes the domain's A and AAAA records. The txt parameter must be present (empty) so that
// clear=true applies to the TXT record.
func (c *Connector) CleanTXTRecord(ctx context.Context, domain string) (*http.Response, error) {
	return c.updateTXTRecord(ctx, domain, "", true)
}

func (c *Connector) updateTXTRecord(ctx context.Context, domain, txt string, clear bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.updateURL, nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("domains", domain)
	q.Add("token", c.token)
	q.Add("txt", txt)
	q.Add("verbose", "true")
	if clear {
		q.Add("clear", "true")
	}
	req.URL.RawQuery = q.Encode()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// url.Error carries the full URL, token included: keep only the underlying cause.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("failed to update TXT record for domain %s: %w", domain, err)
	}

	return resp, nil
}
