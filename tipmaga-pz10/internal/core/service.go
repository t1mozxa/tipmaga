package core

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"tipmaga-pz10/internal/http/middleware"
	"tipmaga-pz10/internal/repo"
)

type userRepo interface {
	CheckPassword(email, pass string) (repo.UserRecord, error)
}

type jwtSigner interface {
	Sign(userID int64, email, role string) (string, error)
}

type Service struct {
	repo userRepo
	jwt  jwtSigner
}

func NewService(r userRepo, j jwtSigner) *Service {
	return &Service{repo: r, jwt: j}
}

// POST /api/v1/login
func (s *Service) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"Email"`
		Password string `json:"Password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" || in.Password == "" {
		httpError(w, 400, "invalid_credentials")
		return
	}
	u, err := s.repo.CheckPassword(in.Email, in.Password)
	if err != nil {
		httpError(w, 401, "unauthorized")
		return
	}
	tok, err := s.jwt.Sign(u.ID, u.Email, u.Role)
	if err != nil {
		httpError(w, 500, "token_error")
		return
	}
	jsonOK(w, map[string]any{"token": tok})
}

// GET /api/v1/me
func (s *Service) MeHandler(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFrom(r)
	jsonOK(w, map[string]any{
		"id":    claims["sub"],
		"email": claims["email"],
		"role":  claims["role"],
	})
}

// GET /api/v1/admin/stats
func (s *Service) AdminStats(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]any{"users": 2, "version": "1.0"})
}

// GET /api/v1/users/{id} — ABAC
func (s *Service) UserByID(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFrom(r)
	role, _ := claims["role"].(string)
	sub, _ := claims["sub"].(float64)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httpError(w, 400, "bad id")
		return
	}

	if role != "admin" && id != int64(sub) {
		httpError(w, 403, "forbidden")
		return
	}
	jsonOK(w, map[string]any{"id": id, "note": "данные пользователя (мок)"})
}

// утилиты
func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
