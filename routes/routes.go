// Package routes mendaftarkan semua endpoint dan menyusun middleware global.
package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/Aisyah988/elms_backend/app/auth/handlers"
	Repo "github.com/Aisyah988/elms_backend/app/auth/repositories"
	"github.com/Aisyah988/elms_backend/app/auth/services"
	"github.com/Aisyah988/elms_backend/config"
	"github.com/Aisyah988/elms_backend/middlewares"
	"github.com/Aisyah988/elms_backend/utils"
	"github.com/Aisyah988/elms_backend/utils/response"
	"github.com/gin-gonic/gin"
)

// Setup membangun engine Gin. Endpoint domain ditambahkan per modul.
func Setup(cfg config.Config, db *config.Database) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.HandleMethodNotAllowed = true
	// Tanpa proxy tepercaya: ClientIP() memakai alamat koneksi langsung.
	// Isi daftar ini bila aplikasi berada di belakang reverse proxy.
	if err := r.SetTrustedProxies(nil); err != nil {
		utils.Log("error", "SetTrustedProxies", err.Error())
	}
	r.Use(middlewares.RequestID(), middlewares.AccessLog(), middlewares.Recovery(), middlewares.SecurityHeaders(), middlewares.Formatter())

	r.GET("/healthz", func(ctx *gin.Context) {
		response.OK(ctx, "ok", nil)
	})
	r.GET("/readyz", func(ctx *gin.Context) {
		c, cancel := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(c); err != nil {
			utils.Log("error", "Readyz", err.Error())
			response.Fail(ctx, utils.NewAppError(http.StatusServiceUnavailable, utils.CodeServiceUnavailable, "database tidak dapat dihubungi"))
			return
		}
		response.OK(ctx, "ready", nil)
	})

	// ---- wiring modul auth: repo -> service -> handler ----
	authRepo := Repo.InitAuthRepo(db)
	authService := services.InitAuthService(authRepo, utils.NewArgon2idHasher())
	authHandler := handlers.InitAuthHandler(authService, cfg.CookieSecure)

	api := r.Group("/api/v1")
	api.POST("/auth/login", authHandler.Login) // publik

	secured := api.Group("", middlewares.Authenticate(authService))
	secured.POST("/auth/logout", authHandler.Logout)
	secured.GET("/auth/me", authHandler.Me)
	return r
}
