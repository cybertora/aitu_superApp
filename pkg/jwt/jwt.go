// Package jwt issues and verifies HS256 access / refresh JWT pairs used by
// the AITU SuperApp Gateway and Admin service.
package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims is what we sign into every token. We keep it minimal to fit in
// HTTP/2 HPACK without compression issues.
type Claims struct {
	UserID string `json:"sub"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	JTI    string `json:"jti"`
	Kind   string `json:"kind"` // "access" | "refresh"
	jwt.RegisteredClaims
}

// Issuer issues and verifies access + refresh pairs.
type Issuer struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
	issuer        string
}

// New constructs an Issuer. Empty secrets are forbidden.
func New(accessSecret, refreshSecret string, accessTTL, refreshTTL time.Duration) (*Issuer, error) {
	if len(accessSecret) < 16 || len(refreshSecret) < 16 {
		return nil, errors.New("jwt: secrets must be at least 16 bytes")
	}
	return &Issuer{
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
		issuer:        "aitu-superapp",
	}, nil
}

// Pair is the token bundle returned to clients.
type Pair struct {
	AccessToken  string
	RefreshToken string
	AccessJTI    string
	RefreshJTI   string
	ExpiresAt    time.Time
}

// IssuePair signs both tokens for a user.
func (i *Issuer) IssuePair(userID, email, role string) (Pair, error) {
	now := time.Now()
	access := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		JTI:    uuid.NewString(),
		Kind:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    i.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.accessTTL)),
			ID:        uuid.NewString(),
		},
	}
	refresh := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		JTI:    uuid.NewString(),
		Kind:   "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    i.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.refreshTTL)),
			ID:        uuid.NewString(),
		},
	}

	at, err := jwt.NewWithClaims(jwt.SigningMethodHS256, access).SignedString(i.accessSecret)
	if err != nil {
		return Pair{}, err
	}
	rt, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refresh).SignedString(i.refreshSecret)
	if err != nil {
		return Pair{}, err
	}
	return Pair{
		AccessToken:  at,
		RefreshToken: rt,
		AccessJTI:    access.JTI,
		RefreshJTI:   refresh.JTI,
		ExpiresAt:    now.Add(i.accessTTL),
	}, nil
}

// VerifyAccess parses & validates an access token.
func (i *Issuer) VerifyAccess(raw string) (*Claims, error) {
	return i.verify(raw, i.accessSecret, "access")
}

// VerifyRefresh parses & validates a refresh token.
func (i *Issuer) VerifyRefresh(raw string) (*Claims, error) {
	return i.verify(raw, i.refreshSecret, "refresh")
}

func (i *Issuer) verify(raw string, secret []byte, kind string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(raw, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("jwt: unexpected signing method")
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	c, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.New("jwt: invalid token")
	}
	if c.Kind != kind {
		return nil, errors.New("jwt: wrong token kind")
	}
	return c, nil
}
