package repository

import (
	"context"
	"testing"
	"time"

	r "github.com/redis/go-redis/v9"
)

// MockStore implements the pkg/redis.RedisStore interface for unit tests.
type MockStore struct {
	data map[string]string
}

func NewMockStore() *MockStore {
	return &MockStore{data: make(map[string]string)}
}

func (m *MockStore) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	if s, ok := value.(string); ok {
		m.data[key] = s
		return nil
	}
	m.data[key] = ""
	return nil
}

func (m *MockStore) Get(ctx context.Context, key string) (string, error) {
	v, ok := m.data[key]
	if !ok {
		return "", r.Nil
	}
	return v, nil
}

func (m *MockStore) Del(ctx context.Context, keys ...string) (int64, error) {
	var count int64
	for _, k := range keys {
		if _, ok := m.data[k]; ok {
			delete(m.data, k)
			count++
		}
	}
	return count, nil
}

func (m *MockStore) Exists(ctx context.Context, keys ...string) (int64, error) {
	var count int64
	for _, k := range keys {
		if _, ok := m.data[k]; ok {
			count++
		}
	}
	return count, nil
}

func TestRepository_AddGetDelete_Update_CheckCollision(t *testing.T) {
	ctx := context.Background()
	store := NewMockStore()
	repo := NewShortenerRepository(store)

	original := "https://example.com"
	short := "abc123"

	// Add
	if err := repo.Add(ctx, original, short); err != nil {
		t.Fatalf("Add returned error: %v", err)
	}

	// Get original -> short
	got, err := repo.Get(ctx, original)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if got != short {
		t.Fatalf("Get(original) = %s, want %s", got, short)
	}

	// Get short -> original
	gotOrig, err := repo.Get(ctx, short)
	if err != nil {
		t.Fatalf("Get(short) returned error: %v", err)
	}
	if gotOrig != original {
		t.Fatalf("Get(short) = %s, want %s", gotOrig, original)
	}

	// CheckCollision should return 1 for existing short
	exists, err := repo.CheckCollision(ctx, short)
	if err != nil {
		t.Fatalf("CheckCollision returned error: %v", err)
	}
	if exists != 1 {
		t.Fatalf("CheckCollision = %d, want 1", exists)
	}

	// Update short to point to new original
	newOriginal := "https://new.example.com"
	if err := repo.Update(ctx, short, newOriginal); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}

	gotAfterUpdate, err := repo.Get(ctx, short)
	if err != nil {
		t.Fatalf("Get after Update returned error: %v", err)
	}
	if gotAfterUpdate != newOriginal {
		t.Fatalf("Get after Update = %s, want %s", gotAfterUpdate, newOriginal)
	}

	// Delete short
	if err := repo.Delete(ctx, short, original); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	// Ensure short no longer exists
	gotAfterDelete, err := repo.Get(ctx, short)
	if err != nil {
		t.Fatalf("Get after Delete returned error: %v", err)
	}
	if gotAfterDelete != "" {
		t.Fatalf("Get after Delete = %s, want empty", gotAfterDelete)
	}

	// Deleting non-existent key should return an error
	if err := repo.Delete(ctx, "non-existent", "non-existent"); err == nil {
		t.Fatalf("Delete(non-existent) expected error, got nil")
	}
}
