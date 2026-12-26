package platform

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"golang.org/x/crypto/bcrypt"
)

func TestBcryptSlots(t *testing.T) {
	hash, err := HashPassword(t.Context(), "secret123", bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := ComparePassword(t.Context(), hash, []byte("secret123")); err != nil {
		t.Fatal(err)
	}
	if err := ComparePassword(t.Context(), hash, []byte("wrong")); !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	if len(bcryptGate) != 0 {
		t.Fatalf("%d slots still taken", len(bcryptGate))
	}

	old := bcryptGate
	defer func() { bcryptGate = old }()
	synctest.Test(t, func(t *testing.T) {
		bcryptGate = make(chan struct{}, bcryptSlots)
		for range bcryptSlots {
			if _, err := waitBcrypt(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		done := make(chan error, 1)
		go func() { done <- ComparePassword(t.Context(), hash, []byte("secret123")) }()
		synctest.Wait()
		if len(done) != 0 {
			t.Fatal("one more operation didn't wait for a slot")
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancelled := make(chan error, 1)
		go func() { _, err := HashPassword(ctx, "secret123", bcrypt.MinCost); cancelled <- err }()
		synctest.Wait()
		cancel()
		if err := <-cancelled; !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled while waiting: %v", err)
		}

		<-bcryptGate // one finishes
		if err := <-done; err != nil {
			t.Fatalf("after a slot was free: %v", err)
		}
	})
}
