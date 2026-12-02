package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"

	"golang.org/x/crypto/bcrypt"
)

const secret = "0123456789abcdef0123456789abcdef"

// memStorage is an in-memory admins.Storage.
type memStorage struct {
	rows    map[string]entities.AdminCredentials
	upserts int
}

func (m *memStorage) Get(_ context.Context, username string) (*entities.AdminCredentials, error) {
	c, ok := m.rows[username]
	if !ok {
		return nil, errs.ErrAdminNotFound
	}
	return &c, nil
}

func (m *memStorage) Upsert(_ context.Context, c *entities.AdminCredentials) error {
	m.rows[c.Username] = *c
	m.upserts++
	return nil
}

func newService(t *testing.T, password string) (*Service, *memStorage) {
	t.Helper()
	storage := &memStorage{rows: map[string]entities.AdminCredentials{}}
	s, err := New(storage, "admin", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	s.cost = bcrypt.MinCost
	if err := s.SyncPassword(context.Background(), password); err != nil {
		t.Fatal(err)
	}
	return s, storage
}

func TestLoginAndAuthenticate(t *testing.T) {
	s, _ := newService(t, "s3cret")
	ctx := context.Background()

	if _, err := s.Login(ctx, &entities.AuthLogin{Username: "admin", Password: "nope"}); !errors.Is(err, errs.ErrInvalidCredentials) {
		t.Fatalf("wrong password: %v", err)
	}
	if _, err := s.Login(ctx, &entities.AuthLogin{Username: "root", Password: "s3cret"}); !errors.Is(err, errs.ErrInvalidCredentials) {
		t.Fatalf("wrong username: %v", err)
	}

	sess, err := s.Login(ctx, &entities.AuthLogin{Username: " admin ", Password: "s3cret"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Authenticate(ctx, sess.Token); err != nil {
		t.Fatalf("fresh token rejected: %v", err)
	}

	tampered := strings.Replace(sess.Token, sess.Token[:3], "AAA", 1)
	if err := s.Authenticate(ctx, tampered); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("tampered token accepted: %v", err)
	}

	s.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if err := s.Authenticate(ctx, sess.Token); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("expired token accepted: %v", err)
	}
}

func TestSyncPasswordStoresHashOnly(t *testing.T) {
	s, storage := newService(t, "s3cret")
	ctx := context.Background()

	stored := storage.rows["admin"]
	if stored.PasswordHash == "s3cret" || bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("s3cret")) != nil {
		t.Fatalf("stored value is not a bcrypt hash of the password: %q", stored.PasswordHash)
	}

	// Same password again: the matching hash is kept, not rewritten.
	if err := s.SyncPassword(ctx, "s3cret"); err != nil {
		t.Fatal(err)
	}
	if storage.upserts != 1 {
		t.Fatalf("unchanged password rewrote the hash: %d upserts", storage.upserts)
	}

	// Changed password: the new one works, the old one stops working.
	if err := s.SyncPassword(ctx, "n3w"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Login(ctx, &entities.AuthLogin{Username: "admin", Password: "s3cret"}); !errors.Is(err, errs.ErrInvalidCredentials) {
		t.Fatalf("old password still accepted: %v", err)
	}
	if _, err := s.Login(ctx, &entities.AuthLogin{Username: "admin", Password: "n3w"}); err != nil {
		t.Fatalf("new password rejected: %v", err)
	}
}

func TestLoginWithoutStoredAdmin(t *testing.T) {
	s, err := New(&memStorage{rows: map[string]entities.AdminCredentials{}}, "admin", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Login(context.Background(), &entities.AuthLogin{Username: "admin", Password: "x"}); !errors.Is(err, errs.ErrInvalidCredentials) {
		t.Fatalf("login without stored admin: %v", err)
	}
}

func TestNewRejectsWeakConfig(t *testing.T) {
	storage := &memStorage{rows: map[string]entities.AdminCredentials{}}
	if _, err := New(storage, "", secret, 0); err == nil {
		t.Fatal("expected error for empty username")
	}
	if _, err := New(storage, "admin", "short", 0); err == nil {
		t.Fatal("expected error for short secret")
	}
	s, err := New(storage, "admin", secret, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SyncPassword(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty password")
	}
}
