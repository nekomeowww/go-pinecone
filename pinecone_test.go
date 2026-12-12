package pinecone

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Serve one expected Pinecone request locally, including its authentication header.
func testEndpoint(t *testing.T, method, uri, body string, status int, response string) string {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		assert.Equal(t, method, r.Method)
		assert.Equal(t, uri, r.URL.RequestURI())
		assert.Equal(t, "test-key", r.Header.Get("Api-Key"))
		if body != "" {
			assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
			data, err := io.ReadAll(r.Body)
			assert.NoError(t, err)
			assert.JSONEq(t, body, string(data))
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(func() {
		server.Close()
		assert.Equal(t, int32(1), requests.Load(), "%s %s", method, uri)
	})
	return server.URL
}
