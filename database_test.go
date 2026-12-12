package pinecone

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/mo"
	"github.com/stretchr/testify/require"
)

func testClient(t *testing.T, endpoint string) *Client {
	t.Helper()
	c, err := New(WithAPIKey("test-key"), WithEnvironment("test-region"))
	require.NoError(t, err)
	require.Equal(t, "https://controller.test-region.pinecone.io", c.reqClient.BaseURL)
	c.reqClient.SetBaseURL(endpoint)
	return c
}

func TestIndexOperations(t *testing.T) {
	ctx := context.Background()

	t.Run("CreateIndex", func(t *testing.T) {
		c := testClient(t, testEndpoint(t, "POST", "/databases",
			`{"name":"books","dimension":10,"metric":"cosine","pod_type":"p1.2"}`, http.StatusCreated, ""))
		err := c.CreateIndex(ctx, CreateIndexParams{
			Name:      "books",
			Dimension: 10,
			Metric:    mo.Some(CreateIndexMetricCosine),
			PodType:   mo.Some(CreateIndexPodTypeP1),
			PodSize:   mo.Some(CreateIndexPodSize2),
		})
		require.NoError(t, err)
	})

	t.Run("ListIndexes", func(t *testing.T) {
		c := testClient(t, testEndpoint(t, "GET", "/databases", "", http.StatusOK, `["books","music"]`))
		indexes, err := c.ListIndexes()
		require.NoError(t, err)
		require.Equal(t, []string{"books", "music"}, indexes)
	})

	t.Run("DescribeIndex", func(t *testing.T) {
		c := testClient(t, testEndpoint(t, "GET", "/databases/books", "", http.StatusOK,
			`{"database":{"name":"books","dimension":10},"status":{"ready":true,"host":"books.example"}}`))
		desc, err := c.DescribeIndex(ctx, "books")
		require.NoError(t, err)
		require.Equal(t, "books", desc.Database.Name)
		require.Equal(t, 10, desc.Database.Dimension)
		require.True(t, desc.Status.Ready)
		require.Equal(t, "books.example", desc.Status.Host)
	})

	t.Run("ConfigureIndex", func(t *testing.T) {
		c := testClient(t, testEndpoint(t, "PATCH", "/databases/books",
			`{"replicas":2}`, http.StatusAccepted, ""))
		err := c.ConfigureIndex(ctx, ConfigureIndexParams{
			IndexName: "books",
			Replicas:  mo.Some(2),
		})
		require.NoError(t, err)
	})

	t.Run("ConfigureIndexPodType", func(t *testing.T) {
		c := testClient(t, testEndpoint(t, "PATCH", "/databases/books",
			`{"pod_type":"p2.1"}`, http.StatusAccepted, ""))
		err := c.ConfigureIndex(ctx, ConfigureIndexParams{
			IndexName: "books",
			PodType:   mo.Some(CreateIndexPodTypeP2),
			PodSize:   mo.Some(CreateIndexPodSize1),
		})
		require.NoError(t, err)
	})

	t.Run("DeleteIndex", func(t *testing.T) {
		c := testClient(t, testEndpoint(t, "DELETE", "/databases/books", "", http.StatusAccepted, ""))
		require.NoError(t, c.DeleteIndex(ctx, "books"))
	})
}

func TestDescribeIndexExpiredDeadline(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	c := testClient(t, server.URL)
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()

	desc, err := c.DescribeIndex(ctx, "books")
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Nil(t, desc)
}

func TestIndexErrors(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, method, path string
		call               func(*Client) error
	}{
		{"CreateIndex", "POST", "/databases", func(c *Client) error {
			return c.CreateIndex(ctx, CreateIndexParams{Name: "books", Dimension: 10})
		}},
		{"ListIndexes", "GET", "/databases", func(c *Client) error {
			_, err := c.ListIndexes()
			return err
		}},
		{"DescribeIndex", "GET", "/databases/books", func(c *Client) error {
			_, err := c.DescribeIndex(ctx, "books")
			return err
		}},
		{"ConfigureIndex", "PATCH", "/databases/books", func(c *Client) error {
			return c.ConfigureIndex(ctx, ConfigureIndexParams{IndexName: "books", Replicas: mo.Some(2)})
		}},
		{"DeleteIndex", "DELETE", "/databases/books", func(c *Client) error {
			return c.DeleteIndex(ctx, "books")
		}},
	} {
		t.Run(tc.name+"/Unauthorized", func(t *testing.T) {
			c := testClient(t, testEndpoint(t, tc.method, tc.path, "", http.StatusUnauthorized, "invalid key"))
			err := tc.call(c)
			require.ErrorIs(t, err, ErrRequestFailed)
			require.EqualError(t, err, "request failed: invalid key, status code: 401")
		})
		if tc.path != "/databases" {
			t.Run(tc.name+"/NotFound", func(t *testing.T) {
				c := testClient(t, testEndpoint(t, tc.method, tc.path, "", http.StatusNotFound, "missing"))
				require.ErrorIs(t, tc.call(c), ErrIndexNotFound)
			})
		}
	}
}
