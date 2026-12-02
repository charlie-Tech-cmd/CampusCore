package auth

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestMemorySessionRevocationStoreHonorsExpiry(t *testing.T) {
	store := NewMemorySessionRevocationStore()
	ctx := context.Background()

	if err := store.RevokeSession(ctx, "session-1", time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	revoked, err := store.IsSessionRevoked(ctx, "session-1")
	if err != nil || !revoked {
		t.Fatalf("expected unexpired revocation; revoked=%v err=%v", revoked, err)
	}

	if err := store.RevokeSession(ctx, "session-2", time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	revoked, err = store.IsSessionRevoked(ctx, "session-2")
	if err != nil || revoked {
		t.Fatalf("expected expired revocation to be ignored; revoked=%v err=%v", revoked, err)
	}
}

func TestMemorySessionRevocationStoreConcurrentAccess(t *testing.T) {
	store := NewMemorySessionRevocationStore()
	ctx := context.Background()
	expiresAt := time.Now().Add(time.Minute)

	var workers sync.WaitGroup
	for range 20 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if err := store.RevokeSession(ctx, "session-1", expiresAt); err != nil {
				t.Error(err)
				return
			}
			if _, err := store.IsSessionRevoked(ctx, "session-1"); err != nil {
				t.Error(err)
			}
		}()
	}
	workers.Wait()
}
