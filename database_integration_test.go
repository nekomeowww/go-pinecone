//go:build integration

package pinecone

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/samber/mo"
	"github.com/stretchr/testify/require"
)

func TestIntegrationIndexOperations(t *testing.T) {
	key := os.Getenv("TEST_PINECONE_API_KEY")
	if key == "" {
		key = os.Getenv("PINECONE_API_KEY")
	}
	if key == "" {
		t.Skip("set PINECONE_API_KEY or TEST_PINECONE_API_KEY for a sandbox project")
	}

	c, err := New(WithAPIKey(key), WithEnvironment("us-central1-gcp"))
	require.NoError(t, err)

	name := fmt.Sprintf("go-pinecone-%d", time.Now().UnixNano())
	t.Logf("creating sandbox index %s", name)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	require.NoError(t, c.CreateIndex(ctx, CreateIndexParams{Name: name, Dimension: 10}))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		require.NoError(t, c.DeleteIndex(ctx, name), "deleting sandbox index %s", name)
	})

	for {
		desc, err := c.DescribeIndex(ctx, name)
		if err == nil && desc.Status.Ready {
			require.Equal(t, name, desc.Database.Name)
			break
		}
		if !errors.Is(err, ErrIndexNotFound) {
			require.NoError(t, err)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for index %s: %v", name, ctx.Err())
		case <-time.After(5 * time.Second):
		}
	}

	indexes, err := c.ListIndexes()
	require.NoError(t, err)
	require.Contains(t, indexes, name)

	require.NoError(t, c.ConfigureIndex(ctx, ConfigureIndexParams{
		IndexName: name,
		Replicas:  mo.Some(2),
	}))
}
