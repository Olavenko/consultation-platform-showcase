package platform

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

// bcryptSlots is how many bcrypt operations run at the same time in the whole app. Each one
// keeps a CPU core busy: on a small server a burst of logins must wait in line and not slow
// the pages down.
const bcryptSlots = 2

var bcryptGate = make(chan struct{}, bcryptSlots)

// waitBcrypt waits for a free slot. The caller must call release when err is nil.
func waitBcrypt(ctx context.Context) (release func(), err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case bcryptGate <- struct{}{}:
		return func() { <-bcryptGate }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// HashPassword is bcrypt.GenerateFromPassword with a slot. It returns ctx's error when the
// request is cancelled while it waits.
func HashPassword(ctx context.Context, password string, cost int) ([]byte, error) {
	release, err := waitBcrypt(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	return bcrypt.GenerateFromPassword([]byte(password), cost)
}

// ComparePassword is bcrypt.CompareHashAndPassword with a slot, like HashPassword. A wrong
// password is bcrypt.ErrMismatchedHashAndPassword.
func ComparePassword(ctx context.Context, hash, password []byte) error {
	release, err := waitBcrypt(ctx)
	if err != nil {
		return err
	}
	defer release()
	return bcrypt.CompareHashAndPassword(hash, password)
}
