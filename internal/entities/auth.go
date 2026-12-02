package entities

import "time"

// AuthLogin is the Login input.
type AuthLogin struct {
	Username string `normalize:"trim"`
	Password string
}

// AuthSession is an issued bearer token.
type AuthSession struct {
	Token     string
	ExpiresAt time.Time
}

// AdminCredentials is the stored admin login: the bcrypt hash of the
// password from app.admin.password, synced on every boot.
type AdminCredentials struct {
	Username     string
	PasswordHash string
	UpdatedAt    time.Time
}
