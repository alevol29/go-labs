package core

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	mw "example.com/pz10-auth/internal/http/middleware"
	"example.com/pz10-auth/internal/platform/jwt"
	"example.com/pz10-auth/internal/repo"
)

func contextClaims(ctx context.Context) *jwt.Claims {
	return mw.ClaimsFromContext(ctx)
}

type Service struct {
	repo       *repo.UserMem
	jwt        *jwt.HS256
	refreshTTL time.Duration

	mu        sync.Mutex
	blacklist map[string]time.Time
}

func NewService(r *repo.UserMem, j *jwt.HS256, refreshTTL time.Duration) *Service {
	return &Service{repo: r, jwt: j, refreshTTL: refreshTTL, blacklist: map[string]time.Time{}}
}

func (s *Service) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" || in.Password == "" {
		httpError(w, http.StatusBadRequest, "email_and_password_required")
		return
	}
	u, err := s.repo.CheckPassword(strings.ToLower(strings.TrimSpace(in.Email)), in.Password)
	if err != nil {
		httpError(w, http.StatusUnauthorized, "invalid_credentials")
		return
	}
	access, refresh, err := s.issueTokens(u)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "token_error")
		return
	}
	jsonOK(w, map[string]any{"token": access, "access_token": access, "refresh_token": refresh})
}

func (s *Service) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.RefreshToken == "" {
		httpError(w, http.StatusBadRequest, "refresh_token_required")
		return
	}
	claims, err := s.jwt.ParseRefresh(in.RefreshToken)
	if err != nil {
		httpError(w, http.StatusUnauthorized, "invalid_refresh_token")
		return
	}
	if s.isBlacklisted(in.RefreshToken) {
		httpError(w, http.StatusUnauthorized, "refresh_token_revoked")
		return
	}
	u, err := s.repo.ByID(claims.UserID)
	if err != nil {
		httpError(w, http.StatusUnauthorized, "invalid_refresh_token")
		return
	}

	s.revoke(in.RefreshToken, claims.ExpiresAt.Time)
	access, refresh, err := s.issueTokens(u)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "token_error")
		return
	}
	jsonOK(w, map[string]any{"token": access, "access_token": access, "refresh_token": refresh})
}

func (s *Service) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.RefreshToken == "" {
		httpError(w, http.StatusBadRequest, "refresh_token_required")
		return
	}
	if claims, err := s.jwt.ParseRefresh(in.RefreshToken); err == nil {
		s.revoke(in.RefreshToken, claims.ExpiresAt.Time)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) MeHandler(w http.ResponseWriter, r *http.Request) {
	claims := contextClaims(r.Context())
	jsonOK(w, map[string]any{
		"id":    claims.UserID,
		"email": claims.Email,
		"role":  claims.Role,
	})
}

func (s *Service) AdminStats(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]any{"users": 2, "version": "1.0"})
}

func (s *Service) GetUser(w http.ResponseWriter, r *http.Request) {
	claims := contextClaims(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpError(w, http.StatusBadRequest, "invalid_id")
		return
	}
	if claims.Role != "admin" && claims.UserID != id {
		httpError(w, http.StatusForbidden, "forbidden")
		return
	}
	u, err := s.repo.ByID(id)
	if err != nil {
		httpError(w, http.StatusNotFound, "not_found")
		return
	}
	jsonOK(w, map[string]any{"id": u.ID, "email": u.Email, "role": u.Role})
}

func (s *Service) issueTokens(u repo.UserRecord) (string, string, error) {
	access, err := s.jwt.SignAccess(u.ID, u.Email, u.Role)
	if err != nil {
		return "", "", err
	}
	refresh, err := s.jwt.SignRefresh(u.ID, u.Email, u.Role, s.refreshTTL)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (s *Service) revoke(token string, exp time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanup()
	s.blacklist[token] = exp
}

func (s *Service) isBlacklisted(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanup()
	_, ok := s.blacklist[token]
	return ok
}

func (s *Service) cleanup() {
	now := time.Now()
	for tok, exp := range s.blacklist {
		if exp.Before(now) {
			delete(s.blacklist, tok)
		}
	}
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

var _ = errors.Is
