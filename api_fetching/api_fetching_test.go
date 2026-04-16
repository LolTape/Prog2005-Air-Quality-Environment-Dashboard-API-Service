package api_fetching

import (
	"cloud.google.com/go/firestore"
	"context"
	"encoding/json"
	"google.golang.org/api/option"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func newFirestoreClient(t *testing.T) *firestore.Client {
	ctx := context.Background()
	projectID := os.Getenv("PROJECT_ID") // <-- changed from FIRESTORE_PROJECT_ID
	if projectID == "" {
		t.Fatal("PROJECT_ID environment variable not set")
	}
	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		t.Fatalf("failed to create Firestore client: %v", err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}
