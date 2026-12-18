package duckdns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeDuckDNS records the query of each request it receives.
func fakeDuckDNS(t *testing.T) (*httptest.Server, *[]url.Values) {
	t.Helper()
	var queries []url.Values
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		queries = append(queries, r.URL.Query())
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}))
	t.Cleanup(ts.Close)
	return ts, &queries
}

func TestSetTXTRecord(t *testing.T) {
	ts, queries := fakeDuckDNS(t)
	connector := NewConnector("test_token")
	connector.updateURL = ts.URL

	res, err := connector.SetTXTRecord(context.Background(), "test.domain", "test_txt")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	require.Len(t, *queries, 1, "the fake DuckDNS server must be reached")
	q := (*queries)[0]
	assert.Equal(t, "test.domain", q.Get("domains"))
	assert.Equal(t, "test_token", q.Get("token"))
	assert.Equal(t, "test_txt", q.Get("txt"))
	assert.False(t, q.Has("clear"), "setting the TXT record must not clear anything")
	assert.False(t, q.Has("ip"))
}

// Without the txt parameter, DuckDNS takes clear=true for an IP update and wipes the A and AAAA
// records of the domain: the cleanup must send txt (empty) along with clear=true.
func TestCleanTXTRecordClearsOnlyTheTXTRecord(t *testing.T) {
	ts, queries := fakeDuckDNS(t)
	connector := NewConnector("test_token")
	connector.updateURL = ts.URL

	res, err := connector.CleanTXTRecord(context.Background(), "test.domain")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	require.Len(t, *queries, 1, "the fake DuckDNS server must be reached")
	q := (*queries)[0]
	assert.Equal(t, "test.domain", q.Get("domains"))
	assert.Equal(t, "test_token", q.Get("token"))
	assert.True(t, q.Has("txt"), "txt must be present, or DuckDNS clears the IP addresses")
	assert.Equal(t, "", q.Get("txt"))
	assert.Equal(t, "true", q.Get("clear"))
	assert.False(t, q.Has("ip"))
}

func TestConnectorErrorDoesNotLeakToken(t *testing.T) {
	connector := NewConnector("secret_token")
	connector.updateURL = "http://127.0.0.1:1/update" // nothing listens on port 1

	_, err := connector.CleanTXTRecord(context.Background(), "test.domain")
	require.Error(t, err)
	assert.False(t, strings.Contains(err.Error(), "secret_token"), "error leaks the token: %v", err)
}
