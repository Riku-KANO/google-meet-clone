package db

import (
	"testing"

	_ "github.com/lib/pq"
)

// To run this test: go test -tags=integration ./...
func TestPostgresMeetingRepository(t *testing.T) {
	t.Skip("Skipping unit test since it requires database connection")
}
