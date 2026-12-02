// Package auth implements the auth.Service interface. The admin password
// comes from config in plain text; SyncPassword stores only its bcrypt hash
// in the admins storage, and Login checks against that stored hash. Session
// tokens are stateless, HMAC-SHA256-signed: a token carries the username and
// expiry and is verified by recomputing its signature.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/altessa-s/go-atlas/domain/normalizer"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/services/svclog"
	"github.com/kitdoo/tomlights/internal/storages/admins"

	"golang.org/x/crypto/bcrypt"

	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	slogx "github.com/altessa-s/go-atlas/observability/slog"
	authsvc "github.com/kitdoo/tomlights/internal/services/auth"
)

// DefaultSessionTTL is used when the configured TTL is unset.
const DefaultSessionTTL = 12 * time.Hour

// MinSecretLen is the minimum signing-secret length in bytes.
const MinSecretLen = 32

// BcryptCost is the work factor for stored password hashes.
const BcryptCost = 12

// dummyHash is compared against when no hash is stored, so a missing admin
// costs as much as a wrong password. Its input is random and discarded.
var dummyHash = func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), BcryptCost)
	if err != nil {
		panic(err)
	}
	return h
}()

var _ authsvc.Service = (*Service)(nil)

// Service is the auth.Service implementation.
type Service struct {
	storage  admins.Storage
	username string
	secret   []byte
	ttl      time.Duration
	cost     int
	now      func() time.Time
	logger   *slog.Logger
}

// New builds a Service. It fails when the username or the secret is
// missing, so the app never boots with an unusable or guessable login.
func New(storage admins.Storage, username, secret string, ttl time.Duration) (*Service, error) {
	if username == "" {
		return nil, errors.New("admin username is required")
	}
	if len(secret) < MinSecretLen {
		return nil, fmt.Errorf("admin session secret must be at least %d bytes", MinSecretLen)
	}
	if ttl <= 0 {
		ttl = DefaultSessionTTL
	}
	return &Service{
		storage:  storage,
		username: username,
		secret:   []byte(secret),
		ttl:      ttl,
		cost:     BcryptCost,
		now:      time.Now,
		logger:   slog.Default().With(slogx.Module("service:auth")),
	}, nil
}

// SyncPassword makes the stored hash match password: it keeps a hash that
// already matches and otherwise stores a fresh bcrypt hash. Called at boot
// with the configured password, so changing it in config takes effect on
// restart. The plain password is never stored.
func (s *Service) SyncPassword(ctx context.Context, password string) (err error) {
	defer svclog.OnError(ctx, s.logger, "sync admin password", &err)
	if password == "" {
		return errors.New("admin password is required")
	}
	stored, err := s.storage.Get(ctx, s.username)
	switch {
	case err == nil:
		if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(password)) == nil {
			return nil
		}
	case !errors.Is(err, errs.ErrAdminNotFound):
		return coreerrs.WrapOperation(err, "load admin credentials")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return coreerrs.WrapOperation(err, "hash admin password")
	}
	if err := s.storage.Upsert(ctx, &entities.AdminCredentials{
		Username:     s.username,
		PasswordHash: string(hash),
		UpdatedAt:    s.now().UTC(),
	}); err != nil {
		return coreerrs.WrapOperation(err, "store admin credentials")
	}
	s.logger.InfoContext(ctx, "admin password hash updated")
	return nil
}

func (s *Service) Login(ctx context.Context, in *entities.AuthLogin) (_ *entities.AuthSession, err error) {
	defer svclog.OnError(ctx, s.logger, "admin login", &err)
	_ = normalizer.Normalize(in) //nolint:errcheck

	hash := dummyHash
	stored, err := s.storage.Get(ctx, s.username)
	switch {
	case err == nil:
		hash = []byte(stored.PasswordHash)
	case !errors.Is(err, errs.ErrAdminNotFound):
		return nil, coreerrs.WrapOperation(err, "load admin credentials")
	}

	userOK := subtle.ConstantTimeCompare([]byte(in.Username), []byte(s.username)) == 1
	// Always run bcrypt so a wrong username costs as much as a wrong password.
	passOK := bcrypt.CompareHashAndPassword(hash, []byte(in.Password)) == nil
	if !userOK || !passOK || stored == nil {
		return nil, errs.ErrInvalidCredentials
	}

	expiresAt := s.now().Add(s.ttl).UTC().Truncate(time.Second)
	payload := s.username + "|" + strconv.FormatInt(expiresAt.Unix(), 10)
	token := encode([]byte(payload)) + "." + encode(s.sign([]byte(payload)))
	return &entities.AuthSession{Token: token, ExpiresAt: expiresAt}, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (err error) {
	defer svclog.OnError(ctx, s.logger, "authenticate admin token", &err)
	payloadSeg, macSeg, ok := strings.Cut(token, ".")
	if !ok {
		return errs.ErrUnauthenticated
	}
	payload, err := decode(payloadSeg)
	if err != nil {
		return errs.ErrUnauthenticated
	}
	mac, err := decode(macSeg)
	if err != nil || !hmac.Equal(mac, s.sign(payload)) {
		return errs.ErrUnauthenticated
	}
	user, expStr, ok := strings.Cut(string(payload), "|")
	if !ok || user != s.username {
		return errs.ErrUnauthenticated
	}
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || s.now().Unix() >= exp {
		return errs.ErrUnauthenticated
	}
	return nil
}

func (s *Service) sign(payload []byte) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write(payload)
	return mac.Sum(nil)
}

func encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func decode(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }
