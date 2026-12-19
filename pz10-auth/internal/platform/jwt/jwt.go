package jwt

import (
	"errors"
	"strconv"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int64  `json:"sub"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Type   string `json:"type"`
	jwtlib.RegisteredClaims
}

type HS256 struct {
	secret []byte
	ttl    time.Duration
}

func NewHS256(secret []byte, ttl time.Duration) *HS256 {
	return &HS256{secret: secret, ttl: ttl}
}

func (h *HS256) Sign(userID int64, email, role, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		Type:   tokenType,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)),
			Issuer:    "pz10-auth",
			Audience:  jwtlib.ClaimStrings{"pz10-clients"},
		},
	}
	t := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	return t.SignedString(h.secret)
}

func (h *HS256) Parse(tokenStr string) (*Claims, error) {
	var claims Claims
	_, err := jwtlib.ParseWithClaims(tokenStr, &claims, func(t *jwtlib.Token) (any, error) {
		return h.secret, nil
	}, jwtlib.WithValidMethods([]string{"HS256"}),
		jwtlib.WithAudience("pz10-clients"),
		jwtlib.WithIssuer("pz10-auth"),
	)
	if err != nil {
		return nil, err
	}
	if claims.Type == "" {
		return nil, errors.New("missing token type")
	}
	return &claims, nil
}

func (h *HS256) SignAccess(userID int64, email, role string) (string, error) {
	return h.Sign(userID, email, role, "access", h.ttl)
}

func (h *HS256) SignRefresh(userID int64, email, role string, ttl time.Duration) (string, error) {
	return h.Sign(userID, email, role, "refresh", ttl)
}

func (h *HS256) ParseAccess(tokenStr string) (*Claims, error) {
	c, err := h.Parse(tokenStr)
	if err != nil {
		return nil, err
	}
	if c.Type != "access" {
		return nil, errors.New("not an access token")
	}
	return c, nil
}

func (h *HS256) ParseRefresh(tokenStr string) (*Claims, error) {
	c, err := h.Parse(tokenStr)
	if err != nil {
		return nil, err
	}
	if c.Type != "refresh" {
		return nil, errors.New("not a refresh token")
	}
	return c, nil
}
