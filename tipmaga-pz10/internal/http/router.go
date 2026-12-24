package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"tipmaga-pz10/internal/core"
	"tipmaga-pz10/internal/http/middleware"
	"tipmaga-pz10/internal/platform/config"
	"tipmaga-pz10/internal/platform/jwt"
	"tipmaga-pz10/internal/repo"
)

func Build(cfg config.Config) http.Handler {
	r := chi.NewRouter()

	// DI
	userRepo := repo.NewUserMem()
	jwtv := jwt.NewHS256(cfg.JWTSecret, cfg.JWTTTL)
	svc := core.NewService(userRepo, jwtv)

	// Публичные маршруты
	r.Post("/api/v1/login", svc.LoginHandler)

	// Защищённые: AuthN + базовая RBAC
	r.Group(func(priv chi.Router) {
		priv.Use(middleware.AuthN(jwtv))
		priv.Use(middleware.AuthZRoles("admin", "user"))
		priv.Get("/api/v1/me", svc.MeHandler)
		priv.Get("/api/v1/users/{id}", svc.UserByID) // ABAC внутри хендлера
	})

	// Только для админов
	r.Group(func(admin chi.Router) {
		admin.Use(middleware.AuthN(jwtv))
		admin.Use(middleware.AuthZRoles("admin"))
		admin.Get("/api/v1/admin/stats", svc.AdminStats)
	})

	return r
}
